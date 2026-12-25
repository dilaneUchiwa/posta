// Copyright (c) 2026 Jonas Kaninda.
//
// This file is part of Posta.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package handlers

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/goposta/posta/internal/models"
	"github.com/goposta/posta/internal/services/sesevents"
	"github.com/goposta/posta/internal/services/webhook"
	"github.com/goposta/posta/internal/storage/repositories"
	"github.com/jkaninda/logger"
	"github.com/jkaninda/okapi"
)

// snsVerifier is the signature-verification surface, stubbed in tests.
type snsVerifier interface {
	Verify(env *sesevents.Envelope) error
}

// SNSIngestHandler receives AWS SNS deliveries carrying SES bounce/complaint/delivery
// events. It is a public endpoint — trust comes from SNS signature verification, not an
// API key — and it feeds the existing suppression + subscriber pipeline.
type SNSIngestHandler struct {
	domainRepo      *repositories.DomainRepository
	suppressionRepo *repositories.SuppressionRepository
	subscriberRepo  *repositories.SubscriberRepository
	emailRepo       *repositories.EmailRepository
	dispatcher      *webhook.Dispatcher
	verifier        snsVerifier
	httpClient      *http.Client
	autoSuppress    bool
	verifySignature bool
	topicPrefix     string // optional: only accept TopicArns with this prefix
}

func NewSNSIngestHandler(
	domainRepo *repositories.DomainRepository,
	suppressionRepo *repositories.SuppressionRepository,
	subscriberRepo *repositories.SubscriberRepository,
	autoSuppress, verifySignature bool,
	topicPrefix string,
) *SNSIngestHandler {
	return &SNSIngestHandler{
		domainRepo:      domainRepo,
		suppressionRepo: suppressionRepo,
		subscriberRepo:  subscriberRepo,
		verifier:        sesevents.NewVerifier(),
		httpClient:      &http.Client{Timeout: 10 * time.Second},
		autoSuppress:    autoSuppress,
		verifySignature: verifySignature,
		topicPrefix:     topicPrefix,
	}
}

// SetEmailRepo enables SES message ID → email record correlation so bounce/complaint events
// can fire customer webhooks.
func (h *SNSIngestHandler) SetEmailRepo(r *repositories.EmailRepository) { h.emailRepo = r }

// SetDispatcher enables customer webhook dispatch on bounce/complaint events.
func (h *SNSIngestHandler) SetDispatcher(d *webhook.Dispatcher) { h.dispatcher = d }

type snsIngestResponse struct {
	Processed bool   `json:"processed"`
	Action    string `json:"action"`
}

// HandleSNS is the raw ingest entrypoint. It always answers 200 on well-formed, verified
// deliveries so SNS does not retry a message we have already consumed.
func (h *SNSIngestHandler) HandleSNS(c *okapi.Context) error {
	body, err := io.ReadAll(io.LimitReader(c.Request().Body, 1<<20))
	if err != nil {
		return c.AbortBadRequest("cannot read body")
	}

	env, err := sesevents.ParseEnvelope(body)
	if err != nil {
		return c.AbortBadRequest("invalid SNS envelope")
	}

	if h.topicPrefix != "" && !strings.HasPrefix(env.TopicArn, h.topicPrefix) {
		logger.Warn("sns ingest: rejected foreign topic", "topic", env.TopicArn)
		return c.AbortForbidden("unknown SNS topic")
	}

	if h.verifySignature {
		if err := h.verifier.Verify(env); err != nil {
			logger.Warn("sns ingest: signature verification failed", "err", err)
			return c.AbortForbidden("invalid SNS signature")
		}
	}

	switch env.Type {
	case sesevents.SNSSubscriptionConfirmation, sesevents.SNSUnsubscribeConfirmation:
		if env.SubscribeURL != "" {
			if err := h.confirmSubscription(env.SubscribeURL); err != nil {
				logger.Error("sns ingest: subscription confirm failed", "err", err)
				return c.AbortInternalServerError("subscription confirm failed", err)
			}
		}
		return ok(c, snsIngestResponse{Processed: true, Action: "subscription_confirmed"})

	case sesevents.SNSNotification:
		ev, err := sesevents.ParseNotification(env.Message)
		if err != nil {
			return c.AbortBadRequest("invalid SES notification")
		}
		action := h.applyEvent(ev)
		return ok(c, snsIngestResponse{Processed: true, Action: action})

	default:
		return ok(c, snsIngestResponse{Processed: false, Action: "ignored"})
	}
}

func (h *SNSIngestHandler) confirmSubscription(url string) error {
	resp, err := h.httpClient.Get(url)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}

// applyEvent turns a normalized SES event into suppression + subscriber state. Non
// suppressing events (delivery/open/click) are acknowledged but, for now, only logged;
// per-email correlation of those lands with the tracking enrichment step.
func (h *SNSIngestHandler) applyEvent(ev *sesevents.Event) string {
	if !ev.Suppresses() {
		logger.Debug("sns ingest: non-suppressing event", "kind", ev.Kind, "message_id", ev.MessageID)
		return string(ev.Kind)
	}
	if !h.autoSuppress {
		return "suppression_disabled"
	}

	scope, ok := h.scopeForSource(ev.Source)
	if !ok {
		logger.Warn("sns ingest: no workspace for sender, cannot suppress", "source", ev.Source)
		return "unresolved_workspace"
	}

	kind := models.SuppressionKindBounce
	status := models.SubscriberStatusBounced
	webhookEvent := "email.bounced"
	if ev.Kind == sesevents.KindComplaint {
		kind = models.SuppressionKindComplaint
		webhookEvent = "email.complained"
	}

	for _, rcpt := range ev.Recipients {
		rcpt = strings.ToLower(strings.TrimSpace(rcpt))
		if rcpt == "" {
			continue
		}
		_ = h.suppressionRepo.Upsert(&models.Suppression{
			UserID:      scope.UserID,
			WorkspaceID: scope.WorkspaceID,
			Email:       rcpt,
			Kind:        kind,
			Reason:      ev.Reason,
		})
		h.markSubscriberBounced(scope, rcpt, status)
	}

	// If we can correlate the event to a specific sent email, fire the customer webhook.
	if ev.MessageID != "" && h.emailRepo != nil && h.dispatcher != nil {
		if em, err := h.emailRepo.FindBySESMessageID(ev.MessageID); err == nil {
			h.dispatcher.Dispatch(em.UserID, em.WorkspaceID, webhookEvent, em.UUID, em.Sender)
		}
	}

	logger.Info("sns ingest: suppressed recipients", "kind", ev.Kind, "count", len(ev.Recipients))
	return "suppressed"
}

func (h *SNSIngestHandler) markSubscriberBounced(scope repositories.ResourceScope, email string, status models.SubscriberStatus) {
	var subs []models.Subscriber
	if err := h.subscriberRepo.FindAllByEmail(scope, email, &subs); err != nil {
		return
	}
	now := time.Now()
	for i := range subs {
		if subs[i].Status != status {
			subs[i].Status = status
			subs[i].UpdatedAt = &now
			_ = h.subscriberRepo.Update(&subs[i])
		}
	}
}

// scopeForSource resolves the owning workspace from the sender address domain.
func (h *SNSIngestHandler) scopeForSource(source string) (repositories.ResourceScope, bool) {
	domain := domainOf(source)
	if domain == "" {
		return repositories.ResourceScope{}, false
	}
	d, err := h.domainRepo.FindByName(domain)
	if err != nil {
		return repositories.ResourceScope{}, false
	}
	return repositories.ResourceScope{UserID: d.UserID, WorkspaceID: d.WorkspaceID}, true
}

func domainOf(addr string) string {
	at := strings.LastIndex(addr, "@")
	if at < 0 || at == len(addr)-1 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(addr[at+1:]))
}
