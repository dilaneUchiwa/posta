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

package repositories

import (
	"github.com/goposta/posta/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SubscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Upsert writes a subscription keyed by workspace, replacing status/plan on conflict.
func (r *SubscriptionRepository) Upsert(s *models.Subscription) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "workspace_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"plan_id", "stripe_customer_id", "stripe_subscription_id",
			"status", "current_period_end", "updated_at",
		}),
	}).Create(s).Error
}

func (r *SubscriptionRepository) FindByWorkspace(workspaceID *uint) (*models.Subscription, error) {
	var s models.Subscription
	q := r.db
	if workspaceID != nil {
		q = q.Where("workspace_id = ?", *workspaceID)
	} else {
		q = q.Where("workspace_id IS NULL")
	}
	if err := q.First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubscriptionRepository) FindByStripeSubscriptionID(id string) (*models.Subscription, error) {
	var s models.Subscription
	if err := r.db.Where("stripe_subscription_id = ?", id).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubscriptionRepository) UpdateStatus(id string, status string) error {
	return r.db.Model(&models.Subscription{}).
		Where("stripe_subscription_id = ?", id).
		Update("status", status).Error
}

type InvoiceRepository struct {
	db *gorm.DB
}

func NewInvoiceRepository(db *gorm.DB) *InvoiceRepository {
	return &InvoiceRepository{db: db}
}

// Upsert stores an invoice keyed by its Stripe id, idempotent across webhook retries.
func (r *InvoiceRepository) Upsert(i *models.Invoice) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "stripe_invoice_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"amount_due", "currency", "status", "hosted_url"}),
	}).Create(i).Error
}

func (r *InvoiceRepository) FindByScope(scope ResourceScope, limit, offset int) ([]models.Invoice, int64, error) {
	var invoices []models.Invoice
	var total int64
	ApplyScope(r.db.Model(&models.Invoice{}), scope).Count(&total)
	if err := ApplyScope(r.db, scope).
		Order("created_at DESC").Limit(limit).Offset(offset).
		Find(&invoices).Error; err != nil {
		return nil, 0, err
	}
	return invoices, total, nil
}
