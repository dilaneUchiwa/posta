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

package email

import (
	"github.com/goposta/posta/internal/models"
)

// SandboxStore persists a captured message. The repository implements it.
type SandboxStore interface {
	Save(m *models.SandboxMessage) error
}

// SpamScorer optionally scores a raw MIME message; higher means spammier. Implementations
// wrap an external engine (e.g. rspamd). Nil disables scoring.
type SpamScorer interface {
	Score(raw []byte) (float64, error)
}

// SandboxSender implements Transport by capturing the message instead of delivering it.
// It is the Mailtrap-style testing inbox backend.
type SandboxSender struct {
	store  SandboxStore
	scorer SpamScorer
}

func NewSandboxSender(store SandboxStore) *SandboxSender {
	return &SandboxSender{store: store}
}

// WithScorer attaches a spam scorer; returns the sender for chaining.
func (s *SandboxSender) WithScorer(scorer SpamScorer) *SandboxSender {
	s.scorer = scorer
	return s
}

func (s *SandboxSender) Send(server *models.SMTPServer, from string, to []string, subject, htmlBody, textBody string,
	attachments []models.Attachment, headers map[string]string,
	listUnsubscribeURL, listUnsubscribeMailto string, listUnsubscribePost bool) (string, error) {
	raw := buildMessage(from, to, subject, htmlBody, textBody, attachments, headers, listUnsubscribeURL, listUnsubscribeMailto, listUnsubscribePost)

	score := -1.0
	if s.scorer != nil {
		if v, err := s.scorer.Score(raw); err == nil {
			score = v
		}
	}

	msg := &models.SandboxMessage{
		FromAddr:   from,
		Recipients: to,
		Subject:    subject,
		HTMLBody:   htmlBody,
		TextBody:   textBody,
		Raw:        string(raw),
		SpamScore:  score,
	}
	if server != nil {
		msg.UserID = server.UserID
		msg.WorkspaceID = server.WorkspaceID
	}
	return "", s.store.Save(msg)
}
