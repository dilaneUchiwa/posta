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
	"testing"

	"github.com/goposta/posta/internal/models"
)

type memStore struct{ saved []*models.SandboxMessage }

func (m *memStore) Save(msg *models.SandboxMessage) error {
	m.saved = append(m.saved, msg)
	return nil
}

func TestSandboxSenderCaptures(t *testing.T) {
	store := &memStore{}
	s := NewSandboxSender(store)
	ws := uint(42)
	server := &models.SMTPServer{Type: models.TransportSandbox, UserID: 7, WorkspaceID: &ws}

	_, err := s.Send(server, "from@greeze.io", []string{"to@example.com"}, "Subj", "<b>hi</b>", "hi", nil, nil, "", "", false)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if len(store.saved) != 1 {
		t.Fatalf("expected 1 captured message, got %d", len(store.saved))
	}
	got := store.saved[0]
	if got.WorkspaceID == nil || *got.WorkspaceID != 42 || got.UserID != 7 {
		t.Fatalf("captured message not scoped to server owner: %+v", got)
	}
	if got.Subject != "Subj" || got.Raw == "" || got.SpamScore != -1 {
		t.Fatalf("unexpected captured content: %+v", got)
	}
}

func TestDispatcherSandboxFailsClosedWhenUnconfigured(t *testing.T) {
	// No sandbox backend registered: a sandbox server must error, never fall back to SMTP.
	defaultSandbox = nil
	smtpStub := transportFunc(func(*models.SMTPServer, string, []string, string, string, string, []models.Attachment, map[string]string, string, string, bool) (string, error) {
		t.Fatal("SMTP must not be used for a sandbox server")
		return "", nil
	})
	d := NewDispatcher(smtpStub, nil, nil)
	_, err := d.Send(&models.SMTPServer{Type: models.TransportSandbox}, "f@g.io", []string{"t@e.com"}, "s", "h", "t", nil, nil, "", "", false)
	if err == nil {
		t.Fatal("expected error for unconfigured sandbox transport")
	}
}

func TestDispatcherUsesRegisteredSandbox(t *testing.T) {
	store := &memStore{}
	SetSandboxTransport(NewSandboxSender(store))
	defer SetSandboxTransport(nil)

	d := NewDispatcher(NewSMTPSender(), nil, nil)
	if _, err := d.Send(&models.SMTPServer{Type: models.TransportSandbox}, "f@g.io", []string{"t@e.com"}, "s", "h", "t", nil, nil, "", "", false); err != nil {
		t.Fatalf("send: %v", err)
	}
	if len(store.saved) != 1 {
		t.Fatalf("expected capture via registered sandbox, got %d", len(store.saved))
	}
}
