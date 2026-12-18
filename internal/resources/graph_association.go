// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// userGraphTargetTypes are the targets a user or a user group can be
// associated with directly, as the JumpCloud v2 API lists them.
var userGraphTargetTypes = []string{
	"active_directory",
	"application",
	"g_suite",
	"idp_routing_policy",
	"ldap_server",
	"office_365",
	"password_manager_item",
	"radius_server",
	"system",
	"system_group",
}

// oneOfValidator checks that a string attribute holds one of a fixed set of
// values.
type oneOfValidator struct {
	values []string
}

var _ validator.String = oneOfValidator{}

func (v oneOfValidator) Description(_ context.Context) string {
	return "value must be one of: " + strings.Join(v.values, ", ")
}

func (v oneOfValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v oneOfValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !slices.Contains(v.values, req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid target type",
			fmt.Sprintf("Got %q; %s.", req.ConfigValue.ValueString(), v.Description(ctx)))
	}
}

// parseAssociationID splits a parent_id/target_type/target_id composite ID
// and checks the target type against allowed.
func parseAssociationID(id, parentName string, allowed []string) (parentID, targetType, targetID string, err error) {
	parts := strings.Split(id, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("expected format: %s/target_type/target_id, got: %s", parentName, id)
	}
	if !slices.Contains(allowed, parts[1]) {
		return "", "", "", fmt.Errorf("target type %q is not one of: %s", parts[1], strings.Join(allowed, ", "))
	}
	return parts[0], parts[1], parts[2], nil
}
