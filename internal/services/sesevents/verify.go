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
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// CanonicalString builds the exact byte sequence AWS signs, per the SNS message
// signature spec: sorted, fixed key order, each "key\nvalue\n". Getting this wrong is the
// usual cause of verification failures, so it is isolated and unit-tested.
func CanonicalString(env *Envelope) (string, error) {
	var keys []string
	switch env.Type {
	case SNSNotification:
		keys = []string{"Message", "MessageId", "Subject", "Timestamp", "TopicArn", "Type"}
	case SNSSubscriptionConfirmation, SNSUnsubscribeConfirmation:
		keys = []string{"Message", "MessageId", "SubscribeURL", "Timestamp", "Token", "TopicArn", "Type"}
	default:
		return "", fmt.Errorf("unsupported SNS type %q", env.Type)
	}

	values := map[string]string{
		"Message":      env.Message,
		"MessageId":    env.MessageID,
		"Subject":      env.Subject,
		"SubscribeURL": env.SubscribeURL,
		"Timestamp":    env.Timestamp,
		"Token":        env.Token,
		"TopicArn":     env.TopicArn,
		"Type":         env.Type,
	}

	var b strings.Builder
	for _, k := range keys {
		v, ok := values[k]
		// Subject is optional: skip it entirely when absent.
		if k == "Subject" && v == "" {
			continue
		}
		if !ok {
			continue
		}
		b.WriteString(k)
		b.WriteByte('\n')
		b.WriteString(v)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// Verifier validates SNS signatures. It caches signing certificates and only trusts certs
// served from an amazonaws.com host over HTTPS.
type Verifier struct {
	client *http.Client
	mu     sync.Mutex
	certs  map[string]*x509.Certificate
}

func NewVerifier() *Verifier {
	return &Verifier{
		client: &http.Client{Timeout: 10 * time.Second},
		certs:  make(map[string]*x509.Certificate),
	}
}

// trustedCertHost guards against an attacker pointing SigningCertURL at a cert they control.
func trustedCertHost(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("bad SigningCertURL: %w", err)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("SigningCertURL must be https")
	}
	host := strings.ToLower(u.Hostname())
	if host != "amazonaws.com" && !strings.HasSuffix(host, ".amazonaws.com") {
		return fmt.Errorf("untrusted SigningCertURL host %q", host)
	}
	return nil
}

func (v *Verifier) cert(certURL string) (*x509.Certificate, error) {
	if err := trustedCertHost(certURL); err != nil {
		return nil, err
	}
	v.mu.Lock()
	if c, ok := v.certs[certURL]; ok {
		v.mu.Unlock()
		return c, nil
	}
	v.mu.Unlock()

	resp, err := v.client.Get(certURL)
	if err != nil {
		return nil, fmt.Errorf("fetch signing cert: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(body)
	if block == nil {
		return nil, fmt.Errorf("signing cert is not PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse signing cert: %w", err)
	}

	v.mu.Lock()
	v.certs[certURL] = cert
	v.mu.Unlock()
	return cert, nil
}

// Verify checks the SNS signature end to end. It returns nil only when the signature is
// valid for an AWS-served certificate.
func (v *Verifier) Verify(env *Envelope) error {
	if env.Signature == "" || env.SigningCertURL == "" {
		return fmt.Errorf("missing SNS signature material")
	}
	cert, err := v.cert(env.SigningCertURL)
	if err != nil {
		return err
	}
	pub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("signing cert is not RSA")
	}

	canonical, err := CanonicalString(env)
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(env.Signature)
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}

	// SignatureVersion 1 uses SHA1, version 2 uses SHA256.
	if env.SignatureVersion == "2" {
		sum := sha256.Sum256([]byte(canonical))
		return rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig)
	}
	sum := sha1.Sum([]byte(canonical))
	return rsa.VerifyPKCS1v15(pub, crypto.SHA1, sum[:], sig)
}
