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

// Package reputation computes sending-reputation health from send volume and
// bounce/complaint counts, using thresholds aligned with what AWS SES enforces. Keeping
// the math pure makes the alerting logic unit-testable.
package reputation

// AWS SES review thresholds: complaint rate warns at 0.1% and is critical at 0.5%; bounce
// rate warns at 5% and is critical at 10%. Crossing the critical lines risks suspension.
const (
	ComplaintWarn     = 0.001
	ComplaintCritical = 0.005
	BounceWarn        = 0.05
	BounceCritical    = 0.10
)

type Status string

const (
	StatusHealthy  Status = "healthy"
	StatusWarning  Status = "warning"
	StatusCritical Status = "critical"
)

// Report is the computed reputation snapshot for a period.
type Report struct {
	Sent          int64   `json:"sent"`
	Bounces       int64   `json:"bounces"`
	Complaints    int64   `json:"complaints"`
	BounceRate    float64 `json:"bounce_rate"`
	ComplaintRate float64 `json:"complaint_rate"`
	Status        Status  `json:"status"`
}

// Compute derives rates and the worst-case status. With no volume it reports healthy.
func Compute(sent, bounces, complaints int64) Report {
	r := Report{Sent: sent, Bounces: bounces, Complaints: complaints, Status: StatusHealthy}
	if sent <= 0 {
		return r
	}
	r.BounceRate = float64(bounces) / float64(sent)
	r.ComplaintRate = float64(complaints) / float64(sent)
	r.Status = worst(bounceStatus(r.BounceRate), complaintStatus(r.ComplaintRate))
	return r
}

func bounceStatus(rate float64) Status {
	switch {
	case rate >= BounceCritical:
		return StatusCritical
	case rate >= BounceWarn:
		return StatusWarning
	default:
		return StatusHealthy
	}
}

func complaintStatus(rate float64) Status {
	switch {
	case rate >= ComplaintCritical:
		return StatusCritical
	case rate >= ComplaintWarn:
		return StatusWarning
	default:
		return StatusHealthy
	}
}

func worst(a, b Status) Status {
	rank := map[Status]int{StatusHealthy: 0, StatusWarning: 1, StatusCritical: 2}
	if rank[a] >= rank[b] {
		return a
	}
	return b
}
