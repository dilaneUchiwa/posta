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

package rspamd_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goposta/posta/internal/services/rspamd"
)

func TestScoreReturnsRspamdScore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/checkv2" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"score":4.2,"action":"add header"}`))
	}))
	defer srv.Close()

	c := rspamd.New(srv.URL)
	score, err := c.Score([]byte("From: test@example.com\r\nSubject: hello\r\n\r\nbody"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != 4.2 {
		t.Errorf("want score 4.2, got %v", score)
	}
}

func TestScoreReturnsErrorOnNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := rspamd.New(srv.URL)
	_, err := c.Score([]byte("body"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestScoreReturnsErrorOnMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	c := rspamd.New(srv.URL)
	_, err := c.Score([]byte("body"))
	if err == nil {
		t.Fatal("expected error on bad JSON, got nil")
	}
}
