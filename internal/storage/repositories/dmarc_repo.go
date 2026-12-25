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

type DMARCRepository struct {
	db *gorm.DB
}

func NewDMARCRepository(db *gorm.DB) *DMARCRepository {
	return &DMARCRepository{db: db}
}

// Upsert stores a report keyed by its reporter report id, idempotent across re-deliveries.
func (r *DMARCRepository) Upsert(rep *models.DMARCReport) error {
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(rep).Error
}

func (r *DMARCRepository) FindByScope(scope ResourceScope, limit, offset int) ([]models.DMARCReport, int64, error) {
	var reports []models.DMARCReport
	var total int64
	ApplyScope(r.db.Model(&models.DMARCReport{}), scope).Count(&total)
	if err := ApplyScope(r.db, scope).
		Order("range_end DESC").Limit(limit).Offset(offset).
		Find(&reports).Error; err != nil {
		return nil, 0, err
	}
	return reports, total, nil
}
