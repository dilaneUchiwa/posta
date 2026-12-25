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

// Package rspamd provides a minimal client for rspamd's /checkv2 HTTP API.
// It satisfies the email.SpamScorer interface so sandbox messages can be scored.
package rspamd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultTimeout = 5 * time.Second
	checkPath      = "/checkv2"
	maxResponseBody = 64 * 1024
)

// Client calls rspamd's /checkv2 endpoint and returns the spam score.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// New creates a Client pointing at baseURL (e.g. "http://localhost:11333").
// Trailing slashes are stripped.
func New(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
}

// checkResponse mirrors the fields we need from rspamd's JSON response.
type checkResponse struct {
	Score  float64 `json:"score"`
	Action string  `json:"action"`
}

// Score POSTs the raw MIME message to rspamd and returns the spam score.
// It satisfies email.SpamScorer.
func (c *Client) Score(raw []byte) (float64, error) {
	req, err := http.NewRequest(http.MethodPost, c.baseURL+checkPath, bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("rspamd: build request: %w", err)
	}
	req.Header.Set("Content-Type", "message/rfc822")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("rspamd: http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("rspamd: unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if err != nil {
		return 0, fmt.Errorf("rspamd: read response: %w", err)
	}

	var cr checkResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return 0, fmt.Errorf("rspamd: decode response: %w", err)
	}
	return cr.Score, nil
}
