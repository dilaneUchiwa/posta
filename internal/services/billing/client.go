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

// Package billing wraps Stripe behind a small surface: creating checkout sessions and
// verifying webhook signatures. Keeping Stripe here means handlers stay provider-agnostic.
package billing

import (
	"github.com/stripe/stripe-go/v82"
	bpsession "github.com/stripe/stripe-go/v82/billingportal/session"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/webhook"
)

// Client is a thin Stripe adapter.
type Client struct {
	webhookSecret string
}

// New configures the Stripe SDK with the secret key and returns a client. The key is set
// process-wide, as the Stripe SDK expects.
func New(secretKey, webhookSecret string) *Client {
	stripe.Key = secretKey
	return &Client{webhookSecret: webhookSecret}
}

// CheckoutParams describes a subscription checkout for one workspace.
type CheckoutParams struct {
	CustomerEmail string
	PriceID       string
	SuccessURL    string
	CancelURL     string
	// WorkspaceID and UserID are echoed into metadata so the webhook can resolve the tenant.
	WorkspaceID string
	UserID      string
}

// CreateCheckoutSession starts a subscription checkout and returns the redirect URL.
func (c *Client) CreateCheckoutSession(p CheckoutParams) (string, error) {
	params := &stripe.CheckoutSessionParams{
		Mode:          stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		CustomerEmail: stripe.String(p.CustomerEmail),
		SuccessURL:    stripe.String(p.SuccessURL),
		CancelURL:     stripe.String(p.CancelURL),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{Price: stripe.String(p.PriceID), Quantity: stripe.Int64(1)},
		},
	}
	if p.WorkspaceID != "" || p.UserID != "" {
		meta := map[string]string{
			"workspace_id": p.WorkspaceID,
			"user_id":      p.UserID,
			"price_id":     p.PriceID,
		}
		params.Metadata = meta
		params.SubscriptionData = &stripe.CheckoutSessionSubscriptionDataParams{Metadata: meta}
	}
	s, err := session.New(params)
	if err != nil {
		return "", err
	}
	return s.URL, nil
}

// CreatePortalSession opens a Stripe Billing Portal for an existing customer and
// returns the redirect URL. The customer must have an active Stripe customer ID.
func (c *Client) CreatePortalSession(customerID, returnURL string) (string, error) {
	params := &stripe.BillingPortalSessionParams{
		Customer:  stripe.String(customerID),
		ReturnURL: stripe.String(returnURL),
	}
	s, err := bpsession.New(params)
	if err != nil {
		return "", err
	}
	return s.URL, nil
}

// PriceID extracts the first Price ID from a checkout session's line items.
// It returns an empty string when no line items are present.
func PriceID(s *stripe.CheckoutSession) string {
	if s.LineItems == nil {
		return ""
	}
	for _, li := range s.LineItems.Data {
		if li.Price != nil {
			return li.Price.ID
		}
	}
	return ""
}

// VerifyWebhook validates the Stripe signature and returns the decoded event.
func (c *Client) VerifyWebhook(payload []byte, sigHeader string) (stripe.Event, error) {
	return webhook.ConstructEvent(payload, sigHeader, c.webhookSecret)
}
