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

// Package sesidentity provisions SES email identities with Easy DKIM and reads their
// verification status. The AWS surface sits behind an interface so the onboarding logic
// is unit-testable without reaching AWS.
package sesidentity

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

// API is the subset of the SESv2 client this service uses.
type API interface {
	CreateEmailIdentity(ctx context.Context, in *sesv2.CreateEmailIdentityInput, optFns ...func(*sesv2.Options)) (*sesv2.CreateEmailIdentityOutput, error)
	GetEmailIdentity(ctx context.Context, in *sesv2.GetEmailIdentityInput, optFns ...func(*sesv2.Options)) (*sesv2.GetEmailIdentityOutput, error)
}

// Status is the normalized identity verification state.
type Status string

const (
	StatusPending          Status = "Pending"
	StatusSuccess          Status = "Success"
	StatusFailed           Status = "Failed"
	StatusTemporaryFailure Status = "TemporaryFailure"
	StatusNotStarted       Status = "NotStarted"
)

// Identity is the result of provisioning: the DKIM selector tokens (each becomes a CNAME)
// and the current status.
type Identity struct {
	Domain     string
	DKIMTokens []string
	Status     Status
}

type Service struct {
	api     API
	timeout time.Duration
}

// New builds a Service for a region. With no region it relies on the default AWS config
// chain (useful when a global region is set via the environment).
func New(region string) (*Service, error) {
	opts := []func(*config.LoadOptions) error{}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}
	cfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	return &Service{api: sesv2.NewFromConfig(cfg), timeout: 30 * time.Second}, nil
}

// NewWithAPI injects a client, used by tests.
func NewWithAPI(api API) *Service { return &Service{api: api, timeout: 30 * time.Second} }

// CreateIdentity registers the domain with Easy DKIM and returns its DKIM tokens. It is
// safe to call for an existing identity: SES returns AlreadyExists, which the caller may
// treat as non-fatal and follow with Status.
func (s *Service) CreateIdentity(ctx context.Context, domain string) (*Identity, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	out, err := s.api.CreateEmailIdentity(ctx, &sesv2.CreateEmailIdentityInput{
		EmailIdentity: aws.String(domain),
	})
	if err != nil {
		return nil, fmt.Errorf("create SES identity for %q: %w", domain, err)
	}
	id := &Identity{Domain: domain, Status: StatusPending}
	if out.DkimAttributes != nil {
		id.DKIMTokens = out.DkimAttributes.Tokens
		id.Status = mapDkimStatus(out.DkimAttributes.Status)
	}
	return id, nil
}

// Status reads the current DKIM verification status for a domain.
func (s *Service) Status(ctx context.Context, domain string) (*Identity, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	out, err := s.api.GetEmailIdentity(ctx, &sesv2.GetEmailIdentityInput{
		EmailIdentity: aws.String(domain),
	})
	if err != nil {
		return nil, fmt.Errorf("get SES identity for %q: %w", domain, err)
	}
	id := &Identity{Domain: domain, Status: StatusNotStarted}
	if out.DkimAttributes != nil {
		id.DKIMTokens = out.DkimAttributes.Tokens
		id.Status = mapDkimStatus(out.DkimAttributes.Status)
	}
	return id, nil
}

func mapDkimStatus(s types.DkimStatus) Status {
	switch s {
	case types.DkimStatusSuccess:
		return StatusSuccess
	case types.DkimStatusFailed:
		return StatusFailed
	case types.DkimStatusTemporaryFailure:
		return StatusTemporaryFailure
	case types.DkimStatusNotStarted:
		return StatusNotStarted
	default:
		return StatusPending
	}
}
