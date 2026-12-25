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

import "gorm.io/gorm"

// applySESMessageID adds the ses_message_id column to the emails table so SNS
// bounce/complaint events can be correlated back to the originating send.
func applySESMessageID(tx *gorm.DB) error {
	return tx.Exec(`
		ALTER TABLE emails
		ADD COLUMN IF NOT EXISTS ses_message_id VARCHAR(256) DEFAULT '' NOT NULL;
		CREATE INDEX IF NOT EXISTS idx_emails_ses_message_id ON emails(ses_message_id) WHERE ses_message_id <> '';
	`).Error
}
