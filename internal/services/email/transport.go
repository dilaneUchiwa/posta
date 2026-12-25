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
	"fmt"

	"github.com/goposta/posta/internal/models"
)

// defaultSandbox lets a single startup wiring point register the sandbox backend without
// threading it through every send-pipeline constructor. A Dispatcher with no explicit
// sandbox falls back to this.
var defaultSandbox Transport

// SetSandboxTransport registers the process-wide sandbox capture backend. Call once at
// startup.
func SetSandboxTransport(t Transport) { defaultSandbox = t }

// errTransport fails closed: it is returned for a sandbox-typed server when no sandbox
// backend is configured, so a test message is never delivered for real.
type errTransport struct{ msg string }

func (e errTransport) Send(*models.SMTPServer, string, []string, string, string, string,
	[]models.Attachment, map[string]string, string, string, bool) error {
	return fmt.Errorf("%s", e.msg)
}

// Transport is the single send contract shared by every delivery backend (SMTP, SES,
// sandbox). Its signature is identical to SMTPSender.Send so the existing sender already
// satisfies it, and every call site keeps the same call shape.
type Transport interface {
	Send(server *models.SMTPServer, from string, to []string, subject, htmlBody, textBody string,
		attachments []models.Attachment, headers map[string]string,
		listUnsubscribeURL, listUnsubscribeMailto string, listUnsubscribePost bool) error
}

// Compile-time guarantee that the classic sender honors the contract.
var _ Transport = (*SMTPSender)(nil)

// Dispatcher routes each send to the transport that matches server.Type, so failover,
// circuit breaker and bounce handling stay untouched upstream — only the leaf delivery
// changes. A nil backend falls back to SMTP, which keeps behavior identical until the
// SES and sandbox backends are wired in.
type Dispatcher struct {
	smtp    Transport
	ses     Transport
	sandbox Transport
}

// NewDispatcher builds a router. ses and sandbox may be nil while those backends are not
// yet available; routing then degrades to the SMTP transport.
func NewDispatcher(smtp, ses, sandbox Transport) *Dispatcher {
	return &Dispatcher{smtp: smtp, ses: ses, sandbox: sandbox}
}

func (d *Dispatcher) transportFor(server *models.SMTPServer) Transport {
	if server != nil {
		switch server.TransportKind() {
		case models.TransportSES:
			if d.ses != nil {
				return d.ses
			}
		case models.TransportSandbox:
			if d.sandbox != nil {
				return d.sandbox
			}
			if defaultSandbox != nil {
				return defaultSandbox
			}
			// Fail closed: never fall back to a real send for a sandbox server.
			return errTransport{msg: "sandbox transport not configured"}
		}
	}
	return d.smtp
}

func (d *Dispatcher) Send(server *models.SMTPServer, from string, to []string, subject, htmlBody, textBody string,
	attachments []models.Attachment, headers map[string]string,
	listUnsubscribeURL, listUnsubscribeMailto string, listUnsubscribePost bool) error {
	return d.transportFor(server).Send(server, from, to, subject, htmlBody, textBody,
		attachments, headers, listUnsubscribeURL, listUnsubscribeMailto, listUnsubscribePost)
}
