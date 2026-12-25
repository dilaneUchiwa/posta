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

// Package dmarc parses DMARC aggregate (RUA) reports into a compact summary. The XML
// handling is pure and unit-testable; storage and ingestion live elsewhere.
package dmarc

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"time"
)

type feedback struct {
	Metadata struct {
		OrgName   string `xml:"org_name"`
		ReportID  string `xml:"report_id"`
		DateRange struct {
			Begin int64 `xml:"begin"`
			End   int64 `xml:"end"`
		} `xml:"date_range"`
	} `xml:"report_metadata"`
	PolicyPublished struct {
		Domain string `xml:"domain"`
	} `xml:"policy_published"`
	Records []struct {
		Row struct {
			Count           int64 `xml:"count"`
			PolicyEvaluated struct {
				DKIM string `xml:"dkim"`
				SPF  string `xml:"spf"`
			} `xml:"policy_evaluated"`
		} `xml:"row"`
	} `xml:"record"`
}

// Summary is the aggregated outcome of one DMARC report.
type Summary struct {
	OrgName    string
	ReportID   string
	Domain     string
	Begin      time.Time
	End        time.Time
	TotalCount int64
	PassCount  int64 // messages where DKIM or SPF aligned (pass)
	FailCount  int64
}

// Parse decodes a DMARC aggregate report. Gzipped input (the common RUA attachment form)
// is transparently decompressed.
func Parse(raw []byte) (*Summary, error) {
	data := raw
	if gz, err := maybeGunzip(raw); err == nil {
		data = gz
	}

	var fb feedback
	if err := xml.Unmarshal(data, &fb); err != nil {
		return nil, fmt.Errorf("decode DMARC report: %w", err)
	}

	s := &Summary{
		OrgName:  fb.Metadata.OrgName,
		ReportID: fb.Metadata.ReportID,
		Domain:   fb.PolicyPublished.Domain,
		Begin:    time.Unix(fb.Metadata.DateRange.Begin, 0).UTC(),
		End:      time.Unix(fb.Metadata.DateRange.End, 0).UTC(),
	}
	for _, rec := range fb.Records {
		s.TotalCount += rec.Row.Count
		if rec.Row.PolicyEvaluated.DKIM == "pass" || rec.Row.PolicyEvaluated.SPF == "pass" {
			s.PassCount += rec.Row.Count
		} else {
			s.FailCount += rec.Row.Count
		}
	}
	return s, nil
}

func maybeGunzip(raw []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer func() { _ = zr.Close() }()
	return io.ReadAll(zr)
}

// FailRateString is a helper for display (e.g. "12.5%").
func (s *Summary) FailRateString() string {
	if s.TotalCount == 0 {
		return "0%"
	}
	rate := float64(s.FailCount) / float64(s.TotalCount) * 100
	return strconv.FormatFloat(rate, 'f', 1, 64) + "%"
}
