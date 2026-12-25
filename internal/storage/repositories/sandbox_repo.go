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
)

type SandboxRepository struct {
	db *gorm.DB
}

func NewSandboxRepository(db *gorm.DB) *SandboxRepository {
	return &SandboxRepository{db: db}
}

func (r *SandboxRepository) Save(m *models.SandboxMessage) error {
	return r.db.Create(m).Error
}

func (r *SandboxRepository) FindByScope(scope ResourceScope, limit, offset int) ([]models.SandboxMessage, int64, error) {
	var msgs []models.SandboxMessage
	var total int64

	base := ApplyScope(r.db.Model(&models.SandboxMessage{}), scope)
	base.Count(&total)

	if err := ApplyScope(r.db, scope).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&msgs).Error; err != nil {
		return nil, 0, err
	}
	return msgs, total, nil
}

func (r *SandboxRepository) FindByID(id uint) (*models.SandboxMessage, error) {
	var m models.SandboxMessage
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *SandboxRepository) Delete(id uint) error {
	return r.db.Delete(&models.SandboxMessage{}, id).Error
}

// DeleteByScope clears a workspace's testing inbox.
func (r *SandboxRepository) DeleteByScope(scope ResourceScope) error {
	return ApplyScope(r.db, scope).Delete(&models.SandboxMessage{}).Error
}
