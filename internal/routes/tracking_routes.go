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

package routes

import (
	"net/http"

	"github.com/goposta/posta/internal/dto"
	"github.com/goposta/posta/internal/handlers"
	"github.com/goposta/posta/internal/middlewares"
	"github.com/goposta/posta/internal/models"
	"github.com/jkaninda/okapi"
)

func (r *Router) trackingRoutes() []okapi.RouteDefinition {
	return []okapi.RouteDefinition{
		{
			Method:  http.MethodGet,
			Path:    "/t/o/{pixel}",
			Handler: okapi.H(r.h.tracking.OpenPixel),
			Tags:    []string{tagTracking},
			Summary: "Open tracking pixel",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
		{
			Method:  http.MethodGet,
			Path:    "/t/c/{message_id}/{hash}",
			Handler: okapi.H(r.h.tracking.ClickRedirect),
			Tags:    []string{tagTracking},
			Summary: "Click tracking redirect",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
		{
			Method:  http.MethodGet,
			Path:    "/t/u/{token}",
			Handler: okapi.H(r.h.tracking.UnsubscribePage),
			Tags:    []string{tagTracking},
			Summary: "Unsubscribe page",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
		{
			Method:  http.MethodPost,
			Path:    "/t/u/{token}",
			Handler: okapi.H(r.h.tracking.UnsubscribeConfirm),
			Tags:    []string{tagTracking},
			Summary: "Confirm unsubscribe",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
		{
			Method:  http.MethodGet,
			Path:    "/t/u/tx/{token}",
			Handler: okapi.H(r.h.tracking.TxUnsubscribePage),
			Tags:    []string{tagTracking},
			Summary: "Transactional unsubscribe page",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
		{
			Method:  http.MethodPost,
			Path:    "/t/u/tx/{token}",
			Handler: okapi.H(r.h.tracking.TxUnsubscribeConfirm),
			Tags:    []string{tagTracking},
			Summary: "Transactional one-click unsubscribe (RFC 8058)",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
		{
			Method:  http.MethodGet,
			Path:    "/t/v/{token}",
			Handler: okapi.H(r.h.tracking.WebView),
			Tags:    []string{tagTracking},
			Summary: "View email in browser",
			Options: []okapi.RouteOption{okapi.DocHide()},
		},
	}
}

func (r *Router) bounceWebhookRoutes() []okapi.RouteDefinition {
	bounceGroup := r.v1.Group("/webhooks/bounce", r.mw.apiKey).WithTagInfo(okapi.GroupTag{
		Name:        "Webhooks",
		Description: "Inbound webhook endpoints that receive bounce and complaint notifications from upstream mail providers. Authenticated with an API key.",
	}).WithSecurity([]map[string][]string{{"ApiKeyAuth": {}}})

	return []okapi.RouteDefinition{
		{
			Method:      http.MethodPost,
			Path:        "",
			Handler:     okapi.H(r.h.bounceWebhook.HandleBounce),
			Group:       bounceGroup,
			Middlewares: []okapi.Middleware{middlewares.RequireScope(models.ScopeWrite)},
			Summary:     "Bounce notification webhook",
			Description: "Record a bounce for an address in the API key's workspace. Requires a workspace-bound key with the `write` scope.",
			Request:     &handlers.BounceNotification{},
			Response:    &handlers.BounceResponse{},
			Options: []okapi.RouteOption{
				okapi.DocResponse(400, &dto.ErrorResponseBody{}),
				okapi.DocResponse(401, &dto.ErrorResponseBody{}),
				okapi.DocResponse(403, &dto.ErrorResponseBody{}),
			},
		},
	}
}

// snsIngestRoutes exposes the public AWS SNS endpoint for SES events. It carries no API
// key: trust comes from SNS signature verification inside the handler, so the group is
// deliberately unauthenticated.
func (r *Router) snsIngestRoutes() []okapi.RouteDefinition {
	snsGroup := r.v1.Group("/webhooks/ses").WithTagInfo(okapi.GroupTag{
		Name:        "Webhooks",
		Description: "AWS SNS endpoint receiving SES bounce, complaint and delivery notifications. Public; authenticated by SNS message signature.",
	})

	return []okapi.RouteDefinition{
		{
			Method:      http.MethodPost,
			Path:        "/sns",
			Handler:     r.h.snsIngest.HandleSNS,
			Group:       snsGroup,
			Summary:     "SES/SNS notification ingest",
			Description: "Receive SES event notifications via AWS SNS. Verifies the SNS signature, confirms subscriptions, and suppresses hard bounces and complaints automatically.",
			Options: []okapi.RouteOption{
				okapi.DocResponse(400, &dto.ErrorResponseBody{}),
				okapi.DocResponse(403, &dto.ErrorResponseBody{}),
			},
		},
	}
}

// sandboxRoutes exposes the testing inbox for the active workspace.
func (r *Router) sandboxRoutes() []okapi.RouteDefinition {
	grp := r.v1.Group("/workspaces/current/sandbox", r.mw.auth, r.mw.workspace).WithTagInfo(okapi.GroupTag{
		Name:        "Sandbox",
		Description: "Testing inbox — emails captured by a sandbox-typed server, never delivered.",
	})
	grp.WithBearerAuth()

	return []okapi.RouteDefinition{
		{
			Method:  http.MethodGet,
			Path:    "/messages",
			Handler: okapi.H(r.h.sandbox.List),
			Group:   grp,
			Summary: "List captured messages",
		},
		{
			Method:  http.MethodGet,
			Path:    "/messages/{id}",
			Handler: okapi.H(r.h.sandbox.Get),
			Group:   grp,
			Summary: "Get a captured message (preview, raw, headers, spam score)",
		},
		{
			Method:  http.MethodDelete,
			Path:    "/messages/{id}",
			Handler: okapi.H(r.h.sandbox.Delete),
			Group:   grp,
			Summary: "Delete a captured message",
		},
		{
			Method:  http.MethodDelete,
			Path:    "/messages",
			Handler: r.h.sandbox.Clear,
			Group:   grp,
			Summary: "Clear the testing inbox",
		},
	}
}

// billingRoutes exposes Stripe checkout (workspace-authenticated) and the public Stripe
// webhook. Registered only when billing is enabled.
func (r *Router) billingRoutes() []okapi.RouteDefinition {
	wsGroup := r.v1.Group("/workspaces/current/billing", r.mw.auth, r.mw.workspace).WithTagInfo(okapi.GroupTag{
		Name:        "Billing",
		Description: "Subscription checkout and invoices for the active workspace.",
	})
	wsGroup.WithBearerAuth()

	webhookGroup := r.v1.Group("/webhooks").WithTagInfo(okapi.GroupTag{
		Name:        "Webhooks",
		Description: "Stripe billing webhook. Public; authenticated by Stripe signature.",
	})

	return []okapi.RouteDefinition{
		{
			Method:  http.MethodGet,
			Path:    "/subscription",
			Handler: r.h.billing.Subscription,
			Group:   wsGroup,
			Summary: "Get active subscription",
		},
		{
			Method:  http.MethodGet,
			Path:    "/usage",
			Handler: r.h.billing.Usage,
			Group:   wsGroup,
			Summary: "Current month email usage vs plan limit",
		},
		{
			Method:  http.MethodPost,
			Path:    "/portal",
			Handler: r.h.billing.Portal,
			Group:   wsGroup,
			Summary: "Open Stripe Billing Portal",
		},
		{
			Method:  http.MethodGet,
			Path:    "/invoices",
			Handler: okapi.H(r.h.billing.Invoices),
			Group:   wsGroup,
			Summary: "List invoices",
			Request: &handlers.ListRequest{},
		},
		{
			Method:  http.MethodPost,
			Path:    "/checkout",
			Handler: okapi.H(r.h.billing.Checkout),
			Group:   wsGroup,
			Summary: "Start a subscription checkout",
			Request: &handlers.CheckoutRequest{},
		},
		{
			Method:  http.MethodPost,
			Path:    "/stripe",
			Handler: r.h.billing.Webhook,
			Group:   webhookGroup,
			Summary: "Stripe billing webhook",
		},
	}
}

// deliverabilityRoutes exposes reputation metrics and DMARC aggregate reports.
func (r *Router) deliverabilityRoutes() []okapi.RouteDefinition {
	grp := r.v1.Group("/workspaces/current/deliverability", r.mw.auth, r.mw.workspace).WithTagInfo(okapi.GroupTag{
		Name:        "Deliverability",
		Description: "Sending reputation (bounce/complaint rates) and DMARC aggregate reports.",
	})
	grp.WithBearerAuth()

	return []okapi.RouteDefinition{
		{
			Method:  http.MethodGet,
			Path:    "/reputation",
			Handler: r.h.deliverability.Reputation,
			Group:   grp,
			Summary: "Current reputation (bounce/complaint rates and status)",
		},
		{
			Method:  http.MethodPost,
			Path:    "/dmarc/reports",
			Handler: r.h.deliverability.IngestDMARC,
			Group:   grp,
			Summary: "Ingest a DMARC aggregate report (raw or gzipped XML)",
		},
		{
			Method:  http.MethodGet,
			Path:    "/dmarc/reports",
			Handler: okapi.H(r.h.deliverability.ListDMARC),
			Group:   grp,
			Summary: "List stored DMARC reports",
		},
	}
}

func (r *Router) trackingAnalyticsRoutes() []okapi.RouteDefinition {
	wsGroup := r.v1.Group("/workspaces/current", r.mw.auth, r.mw.workspace).WithTagInfo(okapi.GroupTag{
		Name:        tagCampaigns,
		Description: "Email campaign analytics — open, click, bounce, and engagement metrics for campaigns in the active workspace.",
	})
	wsGroup.WithBearerAuth()

	return []okapi.RouteDefinition{
		{
			Method:   http.MethodGet,
			Path:     "/campaigns/{id}/analytics",
			Handler:  okapi.H(r.h.tracking.CampaignAnalytics),
			Group:    wsGroup,
			Summary:  "Get campaign analytics",
			Response: &handlers.CampaignAnalyticsResponse{},
			Options:  []okapi.RouteOption{okapi.DocPathParam("id", "integer", "Campaign ID")},
		},
	}
}
