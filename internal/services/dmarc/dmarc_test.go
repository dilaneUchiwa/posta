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

package dmarc

import (
	"bytes"
	"compress/gzip"
	"testing"
)

const sampleReport = `<?xml version="1.0"?>
<feedback>
  <report_metadata>
    <org_name>google.com</org_name>
    <report_id>12345</report_id>
    <date_range><begin>1700000000</begin><end>1700086400</end></date_range>
  </report_metadata>
  <policy_published><domain>greeze.io</domain></policy_published>
  <record>
    <row><count>8</count><policy_evaluated><dkim>pass</dkim><spf>pass</spf></policy_evaluated></row>
  </record>
  <record>
    <row><count>2</count><policy_evaluated><dkim>fail</dkim><spf>fail</spf></policy_evaluated></row>
  </record>
</feedback>`

func TestParsePlain(t *testing.T) {
	s, err := Parse([]byte(sampleReport))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s.Domain != "greeze.io" || s.OrgName != "google.com" || s.ReportID != "12345" {
		t.Fatalf("unexpected metadata: %+v", s)
	}
	if s.TotalCount != 10 || s.PassCount != 8 || s.FailCount != 2 {
		t.Fatalf("unexpected counts: %+v", s)
	}
	if s.FailRateString() != "20.0%" {
		t.Fatalf("unexpected fail rate: %s", s.FailRateString())
	}
}

func TestParseGzip(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write([]byte(sampleReport))
	_ = zw.Close()

	s, err := Parse(buf.Bytes())
	if err != nil {
		t.Fatalf("parse gzip: %v", err)
	}
	if s.TotalCount != 10 {
		t.Fatalf("unexpected total from gzip: %d", s.TotalCount)
	}
}
