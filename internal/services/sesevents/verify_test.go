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

package sesevents

import (
	"strings"
	"testing"
)

func TestCanonicalStringNotificationOmitsEmptySubject(t *testing.T) {
	env := &Envelope{
		Type:      SNSNotification,
		MessageID: "mid",
		Message:   "hello",
		Timestamp: "2026-12-25T00:00:00Z",
		TopicArn:  "arn:topic",
	}
	got, err := CanonicalString(env)
	if err != nil {
		t.Fatalf("canonical: %v", err)
	}
	if strings.Contains(got, "Subject\n") {
		t.Fatalf("empty subject must be omitted, got:\n%s", got)
	}
	// Order and format: Message first, Type last, each key\nvalue\n.
	want := "Message\nhello\nMessageId\nmid\nTimestamp\n2026-12-25T00:00:00Z\nTopicArn\narn:topic\nType\nNotification\n"
	if got != want {
		t.Fatalf("canonical mismatch\n got: %q\nwant: %q", got, want)
	}
}

func TestCanonicalStringSubscriptionIncludesToken(t *testing.T) {
	env := &Envelope{
		Type:         SNSSubscriptionConfirmation,
		MessageID:    "mid",
		Message:      "m",
		SubscribeURL: "https://sns/confirm",
		Timestamp:    "t",
		Token:        "tok",
		TopicArn:     "arn:topic",
	}
	got, err := CanonicalString(env)
	if err != nil {
		t.Fatalf("canonical: %v", err)
	}
	if !strings.Contains(got, "SubscribeURL\nhttps://sns/confirm\n") || !strings.Contains(got, "Token\ntok\n") {
		t.Fatalf("subscription canonical missing fields:\n%s", got)
	}
}

func TestTrustedCertHost(t *testing.T) {
	ok := []string{
		"https://sns.eu-west-1.amazonaws.com/cert.pem",
		"https://amazonaws.com/cert.pem",
	}
	for _, u := range ok {
		if err := trustedCertHost(u); err != nil {
			t.Fatalf("expected %q trusted: %v", u, err)
		}
	}
	bad := []string{
		"http://sns.eu-west-1.amazonaws.com/cert.pem", // not https
		"https://evil.com/cert.pem",
		"https://amazonaws.com.evil.com/cert.pem",
	}
	for _, u := range bad {
		if err := trustedCertHost(u); err == nil {
			t.Fatalf("expected %q rejected", u)
		}
	}
}
