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

// DMARCReport is a stored summary of a DMARC aggregate (RUA) report, keyed by the
// reporter's report id to stay idempotent across re-deliveries.
type DMARCReport struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id" gorm:"index;not null"`
	WorkspaceID *uint     `json:"workspace_id,omitempty" gorm:"index"`
	Domain      string    `json:"domain" gorm:"index"`
	OrgName     string    `json:"org_name"`
	ReportID    string    `json:"report_id" gorm:"uniqueIndex"`
	RangeBegin  time.Time `json:"range_begin"`
	RangeEnd    time.Time `json:"range_end"`
	TotalCount  int64     `json:"total_count"`
	PassCount   int64     `json:"pass_count"`
	FailCount   int64     `json:"fail_count"`
	CreatedAt   time.Time `json:"created_at"`
}
