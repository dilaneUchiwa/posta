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

package sesidentity

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

type stubAPI struct {
	createOut *sesv2.CreateEmailIdentityOutput
	getOut    *sesv2.GetEmailIdentityOutput
	lastID    string
}

func (s *stubAPI) CreateEmailIdentity(_ context.Context, in *sesv2.CreateEmailIdentityInput, _ ...func(*sesv2.Options)) (*sesv2.CreateEmailIdentityOutput, error) {
	s.lastID = *in.EmailIdentity
	return s.createOut, nil
}

func (s *stubAPI) GetEmailIdentity(_ context.Context, in *sesv2.GetEmailIdentityInput, _ ...func(*sesv2.Options)) (*sesv2.GetEmailIdentityOutput, error) {
	s.lastID = *in.EmailIdentity
	return s.getOut, nil
}

func TestCreateIdentityReturnsTokens(t *testing.T) {
	stub := &stubAPI{createOut: &sesv2.CreateEmailIdentityOutput{
		DkimAttributes: &types.DkimAttributes{
			Status: types.DkimStatusPending,
			Tokens: []string{"tok1", "tok2", "tok3"},
		},
	}}
	svc := NewWithAPI(stub)

	id, err := svc.CreateIdentity(context.Background(), "greeze.io")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if stub.lastID != "greeze.io" {
		t.Fatalf("expected identity greeze.io, got %q", stub.lastID)
	}
	if len(id.DKIMTokens) != 3 || id.Status != StatusPending {
		t.Fatalf("unexpected identity: %+v", id)
	}
}

func TestStatusMapsSuccess(t *testing.T) {
	stub := &stubAPI{getOut: &sesv2.GetEmailIdentityOutput{
		DkimAttributes: &types.DkimAttributes{
			Status: types.DkimStatusSuccess,
			Tokens: []string{"tok1"},
		},
	}}
	svc := NewWithAPI(stub)

	id, err := svc.Status(context.Background(), "greeze.io")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if id.Status != StatusSuccess {
		t.Fatalf("expected Success, got %q", id.Status)
	}
}
