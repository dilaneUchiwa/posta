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

package models

import "time"

// Subscription status values mirror Stripe's subscription lifecycle.
const (
	SubscriptionStatusActive   = "active"
	SubscriptionStatusTrialing = "trialing"
	SubscriptionStatusPastDue  = "past_due"
	SubscriptionStatusCanceled = "canceled"
	SubscriptionStatusUnpaid   = "unpaid"
)

// Subscription links a workspace to its Stripe subscription and the plan it unlocks.
type Subscription struct {
	ID                   uint       `json:"id" gorm:"primaryKey"`
	UserID               uint       `json:"user_id" gorm:"index;not null"`
	WorkspaceID          *uint      `json:"workspace_id,omitempty" gorm:"uniqueIndex"`
	PlanID               *uint      `json:"plan_id,omitempty" gorm:"index"`
	StripeCustomerID     string     `json:"stripe_customer_id" gorm:"index"`
	StripeSubscriptionID string     `json:"stripe_subscription_id" gorm:"index"`
	Status               string     `json:"status" gorm:"type:varchar(20);default:active;not null"`
	CurrentPeriodEnd     *time.Time `json:"current_period_end,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// Invoice is a billing document mirrored from Stripe for display and history.
type Invoice struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          uint      `json:"user_id" gorm:"index;not null"`
	WorkspaceID     *uint     `json:"workspace_id,omitempty" gorm:"index"`
	StripeInvoiceID string    `json:"stripe_invoice_id" gorm:"uniqueIndex"`
	AmountDue       int64     `json:"amount_due"` // smallest currency unit (cents)
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	HostedURL       string    `json:"hosted_url"`
	CreatedAt       time.Time `json:"created_at"`
}

// UsageRecord counts sent emails per workspace per monthly period, the basis for metered
// billing and quota enforcement.
type UsageRecord struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id" gorm:"index;not null"`
	WorkspaceID *uint     `json:"workspace_id,omitempty" gorm:"index:idx_usage_ws_period,unique"`
	PeriodStart time.Time `json:"period_start" gorm:"index:idx_usage_ws_period,unique"`
	SentCount   int64     `json:"sent_count" gorm:"default:0;not null"`
	UpdatedAt   time.Time `json:"updated_at"`
}
