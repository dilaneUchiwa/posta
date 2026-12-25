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

package domain

import (
	"testing"

	"github.com/goposta/posta/internal/models"
)

func TestSESDKIMRecords(t *testing.T) {
	d := &models.Domain{Domain: "greeze.io", SESDKIMTokens: []string{"abc", "def", ""}}
	recs := SESDKIMRecords(d)
	if len(recs) != 2 {
		t.Fatalf("expected 2 records (empty token skipped), got %d", len(recs))
	}
	if recs[0].Type != "CNAME" {
		t.Fatalf("expected CNAME, got %q", recs[0].Type)
	}
	if recs[0].Host != "abc._domainkey.greeze.io" || recs[0].Value != "abc.dkim.amazonses.com" {
		t.Fatalf("unexpected record: %+v", recs[0])
	}
}

func TestSESDKIMRecordsEmpty(t *testing.T) {
	if got := SESDKIMRecords(&models.Domain{Domain: "greeze.io"}); len(got) != 0 {
		t.Fatalf("expected no records without tokens, got %d", len(got))
	}
}
