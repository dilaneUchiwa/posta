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
	"encoding/json"
	"io"
	"strconv"
	"time"

	"github.com/goposta/posta/internal/models"
	"github.com/goposta/posta/internal/services/billing"
	"github.com/goposta/posta/internal/storage/repositories"
	"github.com/jkaninda/logger"
	"github.com/jkaninda/okapi"
	"github.com/stripe/stripe-go/v82"
)

// BillingClient is the Stripe surface the handler needs; stubbed in tests.
type BillingClient interface {
	CreateCheckoutSession(p billing.CheckoutParams) (string, error)
	CreatePortalSession(customerID, returnURL string) (string, error)
	VerifyWebhook(payload []byte, sig string) (stripe.Event, error)
}

type BillingHandler struct {
	client    BillingClient
	subRepo   *repositories.SubscriptionRepository
	invRepo   *repositories.InvoiceRepository
	userRepo  *repositories.UserRepository
	planRepo  *repositories.PlanRepository
	usageRepo *repositories.UsageRepository
	appURL    string
}

func NewBillingHandler(
	client BillingClient,
	subRepo *repositories.SubscriptionRepository,
	invRepo *repositories.InvoiceRepository,
	userRepo *repositories.UserRepository,
	planRepo *repositories.PlanRepository,
	usageRepo *repositories.UsageRepository,
	appURL string,
) *BillingHandler {
	return &BillingHandler{
		client:    client,
		subRepo:   subRepo,
		invRepo:   invRepo,
		userRepo:  userRepo,
		planRepo:  planRepo,
		usageRepo: usageRepo,
		appURL:    appURL,
	}
}

type CheckoutRequest struct {
	Body struct {
		PriceID string `json:"price_id" required:"true"`
	} `json:"body"`
}

type CheckoutResponse struct {
	URL string `json:"url"`
}

// Checkout starts a Stripe subscription checkout for the active workspace.
func (h *BillingHandler) Checkout(c *okapi.Context, req *CheckoutRequest) error {
	if err := requireEdit(c); err != nil {
		return c.AbortForbidden("insufficient workspace permissions", err)
	}
	scope := getScope(c)

	user, err := h.userRepo.FindByID(scope.UserID)
	if err != nil {
		return c.AbortInternalServerError("cannot resolve billing contact")
	}

	wsID := ""
	if scope.WorkspaceID != nil {
		wsID = strconv.FormatUint(uint64(*scope.WorkspaceID), 10)
	}

	url, err := h.client.CreateCheckoutSession(billing.CheckoutParams{
		CustomerEmail: user.Email,
		PriceID:       req.Body.PriceID,
		SuccessURL:    h.appURL + "/billing?status=success",
		CancelURL:     h.appURL + "/billing?status=cancel",
		WorkspaceID:   wsID,
		UserID:        strconv.FormatUint(uint64(scope.UserID), 10),
	})
	if err != nil {
		logger.Error("stripe checkout failed", "err", err)
		return c.AbortInternalServerError("failed to start checkout")
	}
	return ok(c, CheckoutResponse{URL: url})
}

// Subscription returns the active subscription for the current workspace.
func (h *BillingHandler) Subscription(c *okapi.Context) error {
	scope := getScope(c)
	sub, err := h.subRepo.FindByWorkspace(scope.WorkspaceID)
	if err != nil {
		return ok(c, (*models.Subscription)(nil)) // no subscription yet — not an error
	}
	return ok(c, sub)
}

// Invoices returns billing history for the current workspace.
func (h *BillingHandler) Invoices(c *okapi.Context, req *ListRequest) error {
	scope := getScope(c)
	page, size, offset := normalizePageParams(req.Page, req.Size)
	invoices, total, err := h.invRepo.FindByScope(scope, size, offset)
	if err != nil {
		return c.AbortInternalServerError("failed to load invoices")
	}
	return paginated(c, invoices, total, page, size)
}

// Portal opens a Stripe Billing Portal session for the current workspace customer.
func (h *BillingHandler) Portal(c *okapi.Context) error {
	scope := getScope(c)
	sub, err := h.subRepo.FindByWorkspace(scope.WorkspaceID)
	if err != nil || sub.StripeCustomerID == "" {
		return c.AbortBadRequest("no active subscription found")
	}
	url, err := h.client.CreatePortalSession(sub.StripeCustomerID, h.appURL+"/billing")
	if err != nil {
		logger.Error("stripe portal failed", "err", err)
		return c.AbortInternalServerError("failed to open billing portal")
	}
	return ok(c, CheckoutResponse{URL: url})
}

// Usage returns the current month's send count and the plan limit for the workspace.
func (h *BillingHandler) Usage(c *okapi.Context) error {
	scope := getScope(c)
	sent, err := h.usageRepo.CurrentUsage(scope.WorkspaceID)
	if err != nil {
		return c.AbortInternalServerError("failed to read usage")
	}
	var limit int
	if h.planRepo != nil {
		if p, e := h.planRepo.FindByWorkspaceID(uintOrZero(scope.WorkspaceID)); e == nil {
			limit = p.MonthlyEmailLimit
		}
	}
	var pct float64
	if limit > 0 {
		pct = float64(sent) / float64(limit) * 100
	}
	return ok(c, map[string]interface{}{
		"sent":    sent,
		"limit":   limit,
		"percent": pct,
	})
}

func uintOrZero(p *uint) uint {
	if p == nil {
		return 0
	}
	return *p
}

// Webhook consumes Stripe events. It is public; trust comes from signature verification.
func (h *BillingHandler) Webhook(c *okapi.Context) error {
	payload, err := io.ReadAll(io.LimitReader(c.Request().Body, 1<<20))
	if err != nil {
		return c.AbortBadRequest("cannot read body")
	}
	event, err := h.client.VerifyWebhook(payload, c.Request().Header.Get("Stripe-Signature"))
	if err != nil {
		logger.Warn("stripe webhook signature invalid", "err", err)
		return c.AbortForbidden("invalid signature")
	}

	switch event.Type {
	case "checkout.session.completed":
		h.onCheckoutCompleted(event.Data.Raw)
	case "customer.subscription.updated", "customer.subscription.deleted":
		h.onSubscriptionChanged(event.Data.Raw, string(event.Type))
	case "invoice.paid", "invoice.payment_failed":
		h.onInvoice(event.Data.Raw)
	default:
		logger.Debug("stripe webhook: ignored event", "type", event.Type)
	}
	return ok(c, okapi.M{"received": true})
}

func (h *BillingHandler) onCheckoutCompleted(raw json.RawMessage) {
	var s stripe.CheckoutSession
	if err := json.Unmarshal(raw, &s); err != nil {
		logger.Error("stripe: decode checkout session", "err", err)
		return
	}
	userID, wsID := tenantFromMetadata(s.Metadata)
	sub := &models.Subscription{
		UserID:           userID,
		WorkspaceID:      wsID,
		StripeCustomerID: customerID(s.Customer),
		Status:           models.SubscriptionStatusActive,
		UpdatedAt:        time.Now(),
	}
	if s.Subscription != nil {
		sub.StripeSubscriptionID = s.Subscription.ID
	}
	// Auto-assign the DB plan if the price_id is in metadata and we can resolve it.
	if priceID := s.Metadata["price_id"]; priceID != "" && h.planRepo != nil {
		if plan, err := h.planRepo.FindByStripePriceID(priceID); err == nil {
			sub.PlanID = &plan.ID
			if wsID != nil {
				if err := h.planRepo.AssignToWorkspace(*wsID, plan.ID); err != nil {
					logger.Error("stripe: assign plan to workspace", "err", err)
				}
			}
		}
	}
	if err := h.subRepo.Upsert(sub); err != nil {
		logger.Error("stripe: upsert subscription", "err", err)
	}
}

func (h *BillingHandler) onSubscriptionChanged(raw json.RawMessage, eventType string) {
	var s stripe.Subscription
	if err := json.Unmarshal(raw, &s); err != nil {
		logger.Error("stripe: decode subscription", "err", err)
		return
	}
	status := string(s.Status)
	if eventType == "customer.subscription.deleted" {
		status = models.SubscriptionStatusCanceled
	}
	if err := h.subRepo.UpdateStatus(s.ID, status); err != nil {
		logger.Debug("stripe: subscription not tracked yet", "id", s.ID)
	}
}

func (h *BillingHandler) onInvoice(raw json.RawMessage) {
	var in stripe.Invoice
	if err := json.Unmarshal(raw, &in); err != nil {
		logger.Error("stripe: decode invoice", "err", err)
		return
	}
	userID, wsID := tenantFromMetadata(in.Metadata)
	inv := &models.Invoice{
		UserID:          userID,
		WorkspaceID:     wsID,
		StripeInvoiceID: in.ID,
		AmountDue:       in.AmountDue,
		Currency:        string(in.Currency),
		Status:          string(in.Status),
		HostedURL:       in.HostedInvoiceURL,
		CreatedAt:       time.Now(),
	}
	if err := h.invRepo.Upsert(inv); err != nil {
		logger.Error("stripe: upsert invoice", "err", err)
	}
}

func customerID(cust *stripe.Customer) string {
	if cust == nil {
		return ""
	}
	return cust.ID
}

func tenantFromMetadata(meta map[string]string) (uint, *uint) {
	var userID uint
	if v, ok := meta["user_id"]; ok {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			userID = uint(n)
		}
	}
	var wsID *uint
	if v, ok := meta["workspace_id"]; ok && v != "" {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			w := uint(n)
			wsID = &w
		}
	}
	return userID, wsID
}
