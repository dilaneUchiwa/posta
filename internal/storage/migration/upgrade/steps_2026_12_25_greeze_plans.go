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

package upgrade

import (
	"github.com/goposta/posta/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// greeZePlans are the four SaaS tiers shown in the Billing UI.
// monthly_email_limit=0 means unlimited (Business tier).
// All other limits are intentionally 0 (unlimited) to keep the seed minimal;
// the admin can tighten per-plan limits via the admin panel.
var greeZePlans = []models.Plan{
	{
		Name:              "Starter",
		Description:       "Up to 25,000 emails/month — for indie projects and early-stage startups.",
		IsActive:          true,
		MonthlyEmailLimit: 25_000,
		DailyRateLimit:    5_000,
	},
	{
		Name:              "Growth",
		Description:       "Up to 100,000 emails/month — for growing teams.",
		IsActive:          true,
		MonthlyEmailLimit: 100_000,
		DailyRateLimit:    10_000,
	},
	{
		Name:              "Pro",
		Description:       "Up to 500,000 emails/month — for established products.",
		IsActive:          true,
		MonthlyEmailLimit: 500_000,
		DailyRateLimit:    50_000,
	},
	{
		Name:              "Business",
		Description:       "Up to 2,000,000 emails/month — high-volume sending.",
		IsActive:          true,
		MonthlyEmailLimit: 2_000_000,
		DailyRateLimit:    200_000,
	},
}

// applyGreeZePlans inserts the four GreeZe billing tiers, skipping any that
// already exist by name so the step is idempotent on re-runs.
func applyGreeZePlans(tx *gorm.DB) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoNothing: true,
	}).Create(&greeZePlans).Error
}
