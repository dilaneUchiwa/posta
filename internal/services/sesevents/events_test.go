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

import "testing"

func TestParseEnvelopeSubscription(t *testing.T) {
	body := []byte(`{"Type":"SubscriptionConfirmation","TopicArn":"arn:aws:sns:eu-west-1:1:greeze","SubscribeURL":"https://sns/confirm","Token":"tok"}`)
	env, err := ParseEnvelope(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if env.Type != SNSSubscriptionConfirmation || env.SubscribeURL == "" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestParsePermanentBounceSuppresses(t *testing.T) {
	msg := `{
		"eventType":"Bounce",
		"mail":{"messageId":"0100-abc","source":"no-reply@greeze.io","timestamp":"2026-12-25T10:00:00.000Z","tags":{"ses:configuration-set":["greeze-tenant-7"]}},
		"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"dead@example.com"}]}
	}`
	ev, err := ParseNotification(msg)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ev.Kind != KindBounce || !ev.Suppresses() {
		t.Fatalf("expected suppressing permanent bounce, got %q", ev.Kind)
	}
	if len(ev.Recipients) != 1 || ev.Recipients[0] != "dead@example.com" {
		t.Fatalf("unexpected recipients: %v", ev.Recipients)
	}
	if ev.ConfigSet != "greeze-tenant-7" {
		t.Fatalf("unexpected config set: %q", ev.ConfigSet)
	}
	if ev.Source != "no-reply@greeze.io" || ev.MessageID != "0100-abc" {
		t.Fatalf("unexpected mail fields: %+v", ev)
	}
}

func TestTransientBounceDoesNotSuppress(t *testing.T) {
	msg := `{"notificationType":"Bounce","mail":{"source":"a@b.io"},"bounce":{"bounceType":"Transient","bouncedRecipients":[{"emailAddress":"slow@example.com"}]}}`
	ev, err := ParseNotification(msg)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ev.Kind != KindSoftBounce || ev.Suppresses() {
		t.Fatalf("transient bounce must not suppress, got %q", ev.Kind)
	}
}

func TestComplaintSuppresses(t *testing.T) {
	msg := `{"eventType":"Complaint","mail":{"source":"a@b.io"},"complaint":{"complaintFeedbackType":"abuse","complainedRecipients":[{"emailAddress":"angry@example.com"}]}}`
	ev, err := ParseNotification(msg)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ev.Kind != KindComplaint || !ev.Suppresses() || ev.Recipients[0] != "angry@example.com" {
		t.Fatalf("unexpected complaint event: %+v", ev)
	}
}

func TestDeliveryAndOpenClick(t *testing.T) {
	for _, tc := range []struct {
		msg  string
		want Kind
	}{
		{`{"eventType":"Delivery","mail":{"source":"a@b.io"},"delivery":{"recipients":["ok@example.com"]}}`, KindDelivery},
		{`{"eventType":"Open","mail":{"source":"a@b.io"}}`, KindOpen},
		{`{"eventType":"Click","mail":{"source":"a@b.io"}}`, KindClick},
		{`{"eventType":"Reject","mail":{"source":"a@b.io"}}`, KindReject},
	} {
		ev, err := ParseNotification(tc.msg)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.want, err)
		}
		if ev.Kind != tc.want {
			t.Fatalf("want %q got %q", tc.want, ev.Kind)
		}
		if ev.Suppresses() {
			t.Fatalf("%q must not suppress", tc.want)
		}
	}
}
