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

package handlers

import (
	"io"
	"time"

	"github.com/goposta/posta/internal/models"
	"github.com/goposta/posta/internal/services/dmarc"
	"github.com/goposta/posta/internal/services/reputation"
	"github.com/goposta/posta/internal/storage/repositories"
	"github.com/jkaninda/okapi"
)

// DeliverabilityHandler exposes sending reputation and DMARC aggregate reports for the
// active workspace.
type DeliverabilityHandler struct {
	usageRepo       *repositories.UsageRepository
	suppressionRepo *repositories.SuppressionRepository
	dmarcRepo       *repositories.DMARCRepository
}

func NewDeliverabilityHandler(
	usageRepo *repositories.UsageRepository,
	suppressionRepo *repositories.SuppressionRepository,
	dmarcRepo *repositories.DMARCRepository,
) *DeliverabilityHandler {
	return &DeliverabilityHandler{usageRepo: usageRepo, suppressionRepo: suppressionRepo, dmarcRepo: dmarcRepo}
}

// Reputation reports the current month's bounce/complaint rates and health status.
func (h *DeliverabilityHandler) Reputation(c *okapi.Context) error {
	scope := getScope(c)
	monthStart := monthStartUTC()

	sent, _ := h.usageRepo.CurrentUsage(scope.WorkspaceID)
	bounces, _ := h.suppressionRepo.CountByKindSince(scope, models.SuppressionKindBounce, monthStart)
	complaints, _ := h.suppressionRepo.CountByKindSince(scope, models.SuppressionKindComplaint, monthStart)

	return ok(c, reputation.Compute(sent, bounces, complaints))
}

// IngestDMARC accepts a raw (optionally gzipped) DMARC aggregate report and stores its
// summary for the active workspace.
func (h *DeliverabilityHandler) IngestDMARC(c *okapi.Context) error {
	if err := requireEdit(c); err != nil {
		return c.AbortForbidden("insufficient workspace permissions", err)
	}
	body, err := io.ReadAll(io.LimitReader(c.Request().Body, 10<<20))
	if err != nil {
		return c.AbortBadRequest("cannot read body")
	}
	summary, err := dmarc.Parse(body)
	if err != nil {
		return c.AbortBadRequest("invalid DMARC report")
	}
	scope := getScope(c)
	rep := &models.DMARCReport{
		UserID:      scope.UserID,
		WorkspaceID: scope.WorkspaceID,
		Domain:      summary.Domain,
		OrgName:     summary.OrgName,
		ReportID:    summary.ReportID,
		RangeBegin:  summary.Begin,
		RangeEnd:    summary.End,
		TotalCount:  summary.TotalCount,
		PassCount:   summary.PassCount,
		FailCount:   summary.FailCount,
		CreatedAt:   time.Now(),
	}
	if err := h.dmarcRepo.Upsert(rep); err != nil {
		return c.AbortInternalServerError("failed to store DMARC report")
	}
	return created(c, rep)
}

// ListDMARC returns stored DMARC reports for the active workspace.
func (h *DeliverabilityHandler) ListDMARC(c *okapi.Context, req *ListRequest) error {
	page, size, offset := normalizePageParams(req.Page, req.Size)
	reports, total, err := h.dmarcRepo.FindByScope(getScope(c), size, offset)
	if err != nil {
		return c.AbortInternalServerError("failed to list DMARC reports")
	}
	return paginated(c, reports, total, page, size)
}

func monthStartUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}
