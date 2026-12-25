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
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/goposta/posta/internal/models"
)

// sesAPI is the slice of the SESv2 client we depend on, so the sender can be driven by a
// stub in tests without reaching AWS.
type sesAPI interface {
	SendEmail(ctx context.Context, in *sesv2.SendEmailInput, optFns ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error)
}

// SESSender delivers through AWS SES via SendEmail (raw content). It reuses buildMessage,
// so DKIM stamping, tracking headers, List-Unsubscribe and attachments are byte-identical
// to the SMTP path — only the final hop changes. Clients are cached per region.
type SESSender struct {
	mu        sync.Mutex
	clients   map[string]sesAPI
	newClient func(region string) (sesAPI, error)
	timeout   time.Duration
}

func NewSESSender() *SESSender {
	s := &SESSender{clients: make(map[string]sesAPI), timeout: 30 * time.Second}
	s.newClient = func(region string) (sesAPI, error) {
		cfg, err := config.LoadDefaultConfig(context.Background(), regionOptions(region)...)
		if err != nil {
			return nil, err
		}
		return sesv2.NewFromConfig(cfg), nil
	}
	return s
}

func regionOptions(region string) []func(*config.LoadOptions) error {
	if region == "" {
		return nil
	}
	return []func(*config.LoadOptions) error{config.WithRegion(region)}
}

func (s *SESSender) clientFor(region string) (sesAPI, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.clients[region]; ok {
		return c, nil
	}
	c, err := s.newClient(region)
	if err != nil {
		return nil, err
	}
	s.clients[region] = c
	return c, nil
}

func (s *SESSender) Send(server *models.SMTPServer, from string, to []string, subject, htmlBody, textBody string,
	attachments []models.Attachment, headers map[string]string,
	listUnsubscribeURL, listUnsubscribeMailto string, listUnsubscribePost bool) (string, error) {
	if server == nil {
		return "", errors.New("SES send: nil server")
	}
	client, err := s.clientFor(server.SESRegion)
	if err != nil {
		return "", fmt.Errorf("SES config for region %q: %w", server.SESRegion, err)
	}

	msg := buildMessage(from, to, subject, htmlBody, textBody, attachments, headers, listUnsubscribeURL, listUnsubscribeMailto, listUnsubscribePost)

	in := &sesv2.SendEmailInput{
		Content:          &types.EmailContent{Raw: &types.RawMessage{Data: msg}},
		Destination:      &types.Destination{ToAddresses: to},
		FromEmailAddress: aws.String(envelopeAddress(from)),
	}
	if server.SESConfigSet != "" {
		in.ConfigurationSetName = aws.String(server.SESConfigSet)
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	out, err := client.SendEmail(ctx, in)
	if err != nil {
		return "", mapSESError(err, to)
	}
	msgID := ""
	if out != nil && out.MessageId != nil {
		msgID = *out.MessageId
	}
	return msgID, nil
}

// mapSESError turns an SES failure into the shared *SendError so the worker's failover,
// circuit breaker and permanent-bounce handling react to SES exactly as to SMTP. A
// permanent rejection is marked with a 5xx code; everything else stays retryable.
func mapSESError(err error, to []string) error {
	recipient := ""
	if len(to) == 1 {
		recipient = to[0]
	}

	var (
		rejected  *types.MessageRejected
		badReq    *types.BadRequestException
		mailFrom  *types.MailFromDomainNotVerifiedException
		suspended *types.AccountSuspendedException
	)
	if errors.As(err, &rejected) || errors.As(err, &badReq) ||
		errors.As(err, &mailFrom) || errors.As(err, &suspended) {
		return &SendError{Stage: "SES", Recipient: recipient, Code: 550, Msg: err.Error(), Err: err}
	}
	// Throttling, sending pause and transient faults keep the retry budget.
	return &SendError{Stage: "SES", Recipient: recipient, Code: 0, Msg: err.Error(), Err: err}
}
