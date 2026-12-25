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
	"time"

	"github.com/goposta/posta/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UsageRepository struct {
	db *gorm.DB
}

func NewUsageRepository(db *gorm.DB) *UsageRepository {
	return &UsageRepository{db: db}
}

// periodStart normalizes a time to the first instant of its month (UTC).
func periodStart(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// RecordSent increments the current month's counter for a workspace, inserting the row on
// first use. It is safe under concurrency via an atomic upsert.
func (r *UsageRepository) RecordSent(userID uint, workspaceID *uint, n int) error {
	if n <= 0 {
		return nil
	}
	now := time.Now().UTC()
	rec := models.UsageRecord{
		UserID:      userID,
		WorkspaceID: workspaceID,
		PeriodStart: periodStart(now),
		SentCount:   int64(n),
		UpdatedAt:   now,
	}
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "workspace_id"}, {Name: "period_start"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"sent_count": gorm.Expr("usage_records.sent_count + ?", n),
			"updated_at": now,
		}),
	}).Create(&rec).Error
}

// CurrentUsage returns the sent count for a workspace in the current month.
func (r *UsageRepository) CurrentUsage(workspaceID *uint) (int64, error) {
	var rec models.UsageRecord
	q := r.db.Where("period_start = ?", periodStart(time.Now()))
	if workspaceID != nil {
		q = q.Where("workspace_id = ?", *workspaceID)
	} else {
		q = q.Where("workspace_id IS NULL")
	}
	if err := q.First(&rec).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return rec.SentCount, nil
}
