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

package reputation

import "testing"

func TestComputeHealthy(t *testing.T) {
	r := Compute(10000, 100, 5) // 1% bounce, 0.05% complaint
	if r.Status != StatusHealthy {
		t.Fatalf("expected healthy, got %s (b=%.4f c=%.4f)", r.Status, r.BounceRate, r.ComplaintRate)
	}
}

func TestComputeComplaintCritical(t *testing.T) {
	r := Compute(10000, 0, 60) // 0.6% complaints >= 0.5% critical
	if r.Status != StatusCritical {
		t.Fatalf("expected critical from complaints, got %s", r.Status)
	}
}

func TestComputeBounceWarning(t *testing.T) {
	r := Compute(1000, 60, 0) // 6% bounces -> warning
	if r.Status != StatusWarning {
		t.Fatalf("expected warning from bounces, got %s", r.Status)
	}
}

func TestComputeNoVolume(t *testing.T) {
	r := Compute(0, 0, 0)
	if r.Status != StatusHealthy || r.BounceRate != 0 {
		t.Fatalf("expected healthy zero, got %+v", r)
	}
}
