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

import (
	"time"

	"github.com/lib/pq"
)

// SandboxMessage is an email captured by a sandbox transport: persisted for inspection and
// never delivered. It mirrors the Mailtrap "testing inbox" model, scoped per workspace.
type SandboxMessage struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"index;not null"`
	WorkspaceID *uint          `json:"workspace_id,omitempty" gorm:"index"`
	FromAddr    string         `json:"from" gorm:"column:from_addr"`
	Recipients  pq.StringArray `json:"to" gorm:"type:text[]"`
	Subject     string         `json:"subject"`
	HTMLBody    string         `json:"html_body" gorm:"type:text"`
	TextBody    string         `json:"text_body" gorm:"type:text"`
	// Raw is the full MIME message exactly as it would have left the server.
	Raw string `json:"raw" gorm:"type:text"`
	// SpamScore is set when a spam scorer is configured; -1 means "not scored".
	SpamScore float64   `json:"spam_score" gorm:"default:-1"`
	CreatedAt time.Time `json:"created_at"`
}
