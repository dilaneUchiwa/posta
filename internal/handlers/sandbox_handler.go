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
	"github.com/goposta/posta/internal/storage/repositories"
	"github.com/jkaninda/okapi"
)

// SandboxHandler serves the testing inbox: captured, never-delivered messages.
type SandboxHandler struct {
	repo *repositories.SandboxRepository
}

func NewSandboxHandler(repo *repositories.SandboxRepository) *SandboxHandler {
	return &SandboxHandler{repo: repo}
}

type GetSandboxRequest struct {
	ID int `param:"id"`
}

type DeleteSandboxRequest struct {
	ID int `param:"id"`
}

func (h *SandboxHandler) List(c *okapi.Context, req *ListRequest) error {
	page, size, offset := normalizePageParams(req.Page, req.Size)
	msgs, total, err := h.repo.FindByScope(getScope(c), size, offset)
	if err != nil {
		return c.AbortInternalServerError("failed to list sandbox messages")
	}
	return paginated(c, msgs, total, page, size)
}

func (h *SandboxHandler) Get(c *okapi.Context, req *GetSandboxRequest) error {
	m, err := h.repo.FindByID(uint(req.ID))
	if err != nil || !ownsResource(c, m.UserID, m.WorkspaceID) {
		return c.AbortNotFound("sandbox message not found")
	}
	return ok(c, m)
}

func (h *SandboxHandler) Delete(c *okapi.Context, req *DeleteSandboxRequest) error {
	if err := requireEdit(c); err != nil {
		return c.AbortForbidden("insufficient workspace permissions", err)
	}
	m, err := h.repo.FindByID(uint(req.ID))
	if err != nil || !ownsResource(c, m.UserID, m.WorkspaceID) {
		return c.AbortNotFound("sandbox message not found")
	}
	if err := h.repo.Delete(m.ID); err != nil {
		return c.AbortInternalServerError("failed to delete sandbox message")
	}
	return noContent(c)
}

// Clear empties the active workspace's testing inbox.
func (h *SandboxHandler) Clear(c *okapi.Context) error {
	if err := requireEdit(c); err != nil {
		return c.AbortForbidden("insufficient workspace permissions", err)
	}
	if err := h.repo.DeleteByScope(getScope(c)); err != nil {
		return c.AbortInternalServerError("failed to clear sandbox")
	}
	return noContent(c)
}
