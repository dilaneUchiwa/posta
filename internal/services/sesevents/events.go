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

// Package sesevents parses the SNS envelope and the SES event notifications it carries,
// and classifies them into normalized events the ingest handler can act on. It has no AWS
// or database dependency, so the mapping is fully unit-testable.
package sesevents

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SNS message types (the "Type" field of an SNS HTTP delivery).
const (
	SNSSubscriptionConfirmation = "SubscriptionConfirmation"
	SNSNotification             = "Notification"
	SNSUnsubscribeConfirmation  = "UnsubscribeConfirmation"
)

// Kind is the normalized SES event class.
type Kind string

const (
	KindBounce     Kind = "bounce"    // permanent bounce only
	KindComplaint  Kind = "complaint" // spam/abuse complaint
	KindDelivery   Kind = "delivery"
	KindOpen       Kind = "open"
	KindClick      Kind = "click"
	KindReject     Kind = "reject"
	KindSoftBounce Kind = "soft_bounce" // transient bounce, not suppressed
	KindOther      Kind = "other"
)

// Envelope is the SNS HTTP POST body.
type Envelope struct {
	Type             string `json:"Type"`
	MessageID        string `json:"MessageId"`
	TopicArn         string `json:"TopicArn"`
	Message          string `json:"Message"`
	Subject          string `json:"Subject"`
	Timestamp        string `json:"Timestamp"`
	SubscribeURL     string `json:"SubscribeURL"`
	Token            string `json:"Token"`
	SignatureVersion string `json:"SignatureVersion"`
	Signature        string `json:"Signature"`
	SigningCertURL   string `json:"SigningCertURL"`
}

// Event is the normalized result the handler consumes.
type Event struct {
	Kind       Kind
	Recipients []string  // affected recipient addresses (bounce/complaint)
	Source     string    // the sender (mail.source), used to resolve the workspace
	MessageID  string    // SES mail.messageId
	ConfigSet  string    // configuration set name, if any
	Reason     string    // human-readable diagnostic
	Timestamp  time.Time // event time (best effort)
}

// Suppresses reports whether the event must add the recipients to the suppression list.
func (e Event) Suppresses() bool { return e.Kind == KindBounce || e.Kind == KindComplaint }

// ParseEnvelope decodes the outer SNS body.
func ParseEnvelope(body []byte) (*Envelope, error) {
	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("decode SNS envelope: %w", err)
	}
	if env.Type == "" {
		return nil, fmt.Errorf("missing SNS Type")
	}
	return &env, nil
}

// sesMessage mirrors the SES notification carried in Envelope.Message.
type sesMessage struct {
	NotificationType string `json:"notificationType"` // legacy: Bounce/Complaint/Delivery
	EventType        string `json:"eventType"`        // config-set events: Bounce/Complaint/Delivery/Open/Click/Reject/DeliveryDelay
	Mail             struct {
		MessageID   string              `json:"messageId"`
		Source      string              `json:"source"`
		Timestamp   string              `json:"timestamp"`
		Destination []string            `json:"destination"`
		Tags        map[string][]string `json:"tags"`
	} `json:"mail"`
	Bounce *struct {
		BounceType        string `json:"bounceType"` // Permanent / Transient / Undetermined
		BounceSubType     string `json:"bounceSubType"`
		Timestamp         string `json:"timestamp"`
		BouncedRecipients []struct {
			EmailAddress   string `json:"emailAddress"`
			DiagnosticCode string `json:"diagnosticCode"`
		} `json:"bouncedRecipients"`
	} `json:"bounce"`
	Complaint *struct {
		Timestamp             string `json:"timestamp"`
		ComplaintFeedbackType string `json:"complaintFeedbackType"`
		ComplainedRecipients  []struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"complainedRecipients"`
	} `json:"complaint"`
	Delivery *struct {
		Timestamp  string   `json:"timestamp"`
		Recipients []string `json:"recipients"`
	} `json:"delivery"`
}

func configSetFromTags(tags map[string][]string) string {
	if v, ok := tags["ses:configuration-set"]; ok && len(v) > 0 {
		return v[0]
	}
	return ""
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	return time.Time{}
}

// ParseNotification turns an SES notification (the decoded Envelope.Message) into a
// normalized Event. Transient bounces classify as KindSoftBounce and do not suppress.
func ParseNotification(message string) (*Event, error) {
	var m sesMessage
	if err := json.Unmarshal([]byte(message), &m); err != nil {
		return nil, fmt.Errorf("decode SES message: %w", err)
	}

	kind := strings.ToLower(firstNonEmpty(m.EventType, m.NotificationType))
	ev := &Event{
		Source:    m.Mail.Source,
		MessageID: m.Mail.MessageID,
		ConfigSet: configSetFromTags(m.Mail.Tags),
		Timestamp: parseTime(m.Mail.Timestamp),
	}

	switch kind {
	case "bounce":
		if m.Bounce == nil {
			return nil, fmt.Errorf("bounce event without bounce payload")
		}
		for _, r := range m.Bounce.BouncedRecipients {
			ev.Recipients = append(ev.Recipients, r.EmailAddress)
		}
		ev.Reason = strings.TrimSpace(m.Bounce.BounceType + " " + m.Bounce.BounceSubType)
		if strings.EqualFold(m.Bounce.BounceType, "Permanent") {
			ev.Kind = KindBounce
		} else {
			ev.Kind = KindSoftBounce
		}
	case "complaint":
		if m.Complaint == nil {
			return nil, fmt.Errorf("complaint event without complaint payload")
		}
		for _, r := range m.Complaint.ComplainedRecipients {
			ev.Recipients = append(ev.Recipients, r.EmailAddress)
		}
		ev.Kind = KindComplaint
		ev.Reason = m.Complaint.ComplaintFeedbackType
	case "delivery":
		ev.Kind = KindDelivery
		if m.Delivery != nil {
			ev.Recipients = m.Delivery.Recipients
		}
	case "open":
		ev.Kind = KindOpen
	case "click":
		ev.Kind = KindClick
	case "reject":
		ev.Kind = KindReject
	default:
		ev.Kind = KindOther
	}
	return ev, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
