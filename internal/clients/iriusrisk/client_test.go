// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package iriusrisk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/uuid"

	"github.com/Cliftonz/provider-iriusrisk/internal/clients/clienttest"
)

const (
	businessUnitID = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	userID         = "0b5708f5-0092-47d4-9f75-8d49c347fb13"
	globalRoleID   = "9a8b7c6d-5e4f-4a3b-8c2d-1e0f9a8b7c6d"
	permissionID   = "8b428429-852a-4cb2-b805-bee58ce244ab"
)

func TestOperations(t *testing.T) {
	cases := map[string]clienttest.Case[*ClientWithResponses]{
		"createBusinessUnit": {
			Call: func(ctx context.Context, c *ClientWithResponses) error {
				rsp, err := c.CreateBusinessUnitWithResponse(ctx, CreateBusinessUnitRequest{
					Name:        "Payments",
					ReferenceId: "payments",
					Description: new("Payments department"),
				})
				if err != nil {
					return err
				}
				if got := rsp.HALJSON200.Id.String(); got != businessUnitID {
					return fmt.Errorf("id = %s, want %s", got, businessUnitID)
				}
				return nil
			},
			Status:   http.StatusOK,
			Response: `{"id":"` + businessUnitID + `"}`,
			Want: clienttest.Request{
				Method:   http.MethodPost,
				Path:     "/api/v2/business-units",
				BodyKeys: []string{"description", "name", "referenceId"},
			},
		},
		"getUser not found": {
			Call: func(ctx context.Context, c *ClientWithResponses) error {
				rsp, err := c.GetUserWithResponse(ctx, uuid.MustParse(userID))
				if err != nil {
					return err
				}
				if rsp.StatusCode() != http.StatusNotFound {
					return fmt.Errorf("status = %d, want %d", rsp.StatusCode(), http.StatusNotFound)
				}
				return nil
			},
			Status:   http.StatusNotFound,
			Response: `{"status":404,"title":"Content not found"}`,
			Want:     clienttest.Request{Method: http.MethodGet, Path: "/api/v2/users/" + userID},
		},
		"assignGlobalPermissionsToGlobalRole": {
			Call: func(ctx context.Context, c *ClientWithResponses) error {
				_, err := c.AssignGlobalPermissionsToGlobalRoleWithResponse(ctx,
					uuid.MustParse(globalRoleID),
					&AssignGlobalPermissionsToGlobalRoleParams{XIriusAsync: false},
					AssignPermissionToRoleRequest{Permissions: []uuid.UUID{uuid.MustParse(permissionID)}})
				return err
			},
			Status:   http.StatusOK,
			Response: `{}`,
			Want: clienttest.Request{
				Method:   http.MethodPost,
				Path:     "/api/v2/global-roles/" + globalRoleID + "/global-permissions/bulk",
				Header:   http.Header{"X-Irius-Async": {"false"}},
				BodyKeys: []string{"permissions"},
			},
		},
		"getFilteredCustomFieldTypes": {
			Call: func(ctx context.Context, c *ClientWithResponses) error {
				_, err := c.GetFilteredCustomFieldTypesWithResponse(ctx, &GetFilteredCustomFieldTypesParams{Filter: new("'name'='text'")})
				return err
			},
			Status:   http.StatusOK,
			Response: `{}`,
			Want: clienttest.Request{
				Method: http.MethodGet,
				Path:   "/api/v2/custom-fields/types",
				Query:  url.Values{"filter": {"'name'='text'"}},
			},
		},
	}
	clienttest.Run(t, NewClientWithResponses, clienttest.RecordObject, cases)
}

func TestGeneratedClientStartsWithBoilerplate(t *testing.T) {
	clienttest.AssertGeneratedHeader(t)
}
