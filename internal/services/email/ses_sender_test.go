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
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/goposta/posta/internal/models"
)

type stubSES struct {
	in  *sesv2.SendEmailInput
	err error
}

func (s *stubSES) SendEmail(_ context.Context, in *sesv2.SendEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error) {
	s.in = in
	if s.err != nil {
		return nil, s.err
	}
	msgID := "stub-message-id"
	return &sesv2.SendEmailOutput{MessageId: &msgID}, nil
}

func newStubbedSES(stub *stubSES) *SESSender {
	s := NewSESSender()
	s.newClient = func(string) (sesAPI, error) { return stub, nil }
	return s
}

func TestSESSenderSendsRawWithConfigSet(t *testing.T) {
	stub := &stubSES{}
	sender := newStubbedSES(stub)
	server := &models.SMTPServer{Type: models.TransportSES, SESRegion: "eu-west-1", SESConfigSet: "greeze-set"}

	msgID, err := sender.Send(server, "from@greeze.io", []string{"to@example.com"}, "Hi", "<b>hi</b>", "hi", nil, nil, "", "", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msgID != "stub-message-id" {
		t.Fatalf("expected stub-message-id, got %q", msgID)
	}
	if stub.in == nil || stub.in.Content == nil || stub.in.Content.Raw == nil || len(stub.in.Content.Raw.Data) == 0 {
		t.Fatal("expected raw MIME content to be sent")
	}
	if stub.in.ConfigurationSetName == nil || *stub.in.ConfigurationSetName != "greeze-set" {
		t.Fatalf("expected configuration set greeze-set, got %v", stub.in.ConfigurationSetName)
	}
	if stub.in.FromEmailAddress == nil || *stub.in.FromEmailAddress != "from@greeze.io" {
		t.Fatalf("unexpected envelope from: %v", stub.in.FromEmailAddress)
	}
}

func TestSESSenderMapsPermanentRejection(t *testing.T) {
	stub := &stubSES{err: &types.MessageRejected{}}
	sender := newStubbedSES(stub)
	server := &models.SMTPServer{Type: models.TransportSES}

	_, err := sender.Send(server, "from@greeze.io", []string{"to@example.com"}, "s", "h", "t", nil, nil, "", "", false)
	var se *SendError
	if !errors.As(err, &se) {
		t.Fatalf("expected *SendError, got %T", err)
	}
	if !se.Permanent() {
		t.Fatalf("expected permanent rejection, got code %d", se.Code)
	}
}

func TestDispatcherRoutesByType(t *testing.T) {
	stub := &stubSES{}
	ses := newStubbedSES(stub)
	smtpCalled := false
	smtpStub := transportFunc(func(*models.SMTPServer, string, []string, string, string, string, []models.Attachment, map[string]string, string, string, bool) (string, error) {
		smtpCalled = true
		return "", nil
	})
	d := NewDispatcher(smtpStub, ses, nil)

	// SES-typed server routes to SES.
	_, _ = d.Send(&models.SMTPServer{Type: models.TransportSES}, "f@g.io", []string{"t@e.com"}, "s", "h", "t", nil, nil, "", "", false)
	if stub.in == nil {
		t.Fatal("expected SES backend to receive the send")
	}
	if smtpCalled {
		t.Fatal("SMTP backend should not have been called for an SES server")
	}

	// Default/empty type routes to SMTP.
	_, _ = d.Send(&models.SMTPServer{}, "f@g.io", []string{"t@e.com"}, "s", "h", "t", nil, nil, "", "", false)
	if !smtpCalled {
		t.Fatal("expected SMTP backend for a default server")
	}
}

// transportFunc adapts a function to the Transport interface for tests.
type transportFunc func(*models.SMTPServer, string, []string, string, string, string, []models.Attachment, map[string]string, string, string, bool) (string, error)

func (f transportFunc) Send(server *models.SMTPServer, from string, to []string, subject, htmlBody, textBody string,
	attachments []models.Attachment, headers map[string]string, listUnsubscribeURL, listUnsubscribeMailto string, listUnsubscribePost bool) (string, error) {
	return f(server, from, to, subject, htmlBody, textBody, attachments, headers, listUnsubscribeURL, listUnsubscribeMailto, listUnsubscribePost)
}
