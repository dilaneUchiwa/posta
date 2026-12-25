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

import "testing"

func TestTenantFromMetadata(t *testing.T) {
	userID, wsID := tenantFromMetadata(map[string]string{"user_id": "7", "workspace_id": "42"})
	if userID != 7 {
		t.Fatalf("expected user 7, got %d", userID)
	}
	if wsID == nil || *wsID != 42 {
		t.Fatalf("expected workspace 42, got %v", wsID)
	}
}

func TestTenantFromMetadataMissingWorkspace(t *testing.T) {
	userID, wsID := tenantFromMetadata(map[string]string{"user_id": "3"})
	if userID != 3 || wsID != nil {
		t.Fatalf("expected user 3 and nil workspace, got %d / %v", userID, wsID)
	}
}

func TestTenantFromMetadataEmpty(t *testing.T) {
	userID, wsID := tenantFromMetadata(nil)
	if userID != 0 || wsID != nil {
		t.Fatalf("expected zero values, got %d / %v", userID, wsID)
	}
}
