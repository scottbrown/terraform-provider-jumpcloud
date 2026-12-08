// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

// attrString returns the string value of the named attribute from a nested
// object's attribute map. The boolean is false when the attribute is absent,
// null, unknown, or not a string.
func attrString(attrs map[string]attr.Value, name string) (string, bool) {
	v, ok := attrs[name]
	if !ok || v.IsNull() || v.IsUnknown() {
		return "", false
	}
	s, ok := v.(types.String)
	if !ok {
		return "", false
	}
	return s.ValueString(), true
}

// attrBool returns the boolean value of the named attribute from a nested
// object's attribute map. The second boolean is false when the attribute is
// absent, null, unknown, or not a bool.
func attrBool(attrs map[string]attr.Value, name string) (bool, bool) {
	v, ok := attrs[name]
	if !ok || v.IsNull() || v.IsUnknown() {
		return false, false
	}
	b, ok := v.(types.Bool)
	if !ok {
		return false, false
	}
	return b.ValueBool(), true
}

// attrStringList returns the string elements of the named list attribute from
// a nested object's attribute map. The boolean is false when the attribute is
// absent, null, unknown, not a list, or cannot be converted to []string.
func attrStringList(ctx context.Context, attrs map[string]attr.Value, name string) ([]string, bool) {
	v, ok := attrs[name]
	if !ok || v.IsNull() || v.IsUnknown() {
		return nil, false
	}
	l, ok := v.(types.List)
	if !ok {
		return nil, false
	}
	var out []string
	if diags := l.ElementsAs(ctx, &out, false); diags.HasError() {
		return nil, false
	}
	return out, true
}

// stringOrNull returns a null string for the empty string, which is how the
// JumpCloud API reports an unset optional string.
// stringSet returns a set of strings. A nil slice gives an empty set.
func stringSet(values []string) types.Set {
	elems := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elems = append(elems, types.StringValue(v))
	}
	return types.SetValueMust(types.StringType, elems)
}

// setStrings returns the known string elements of a set. A null or unknown
// set gives an empty slice.
func setStrings(set types.Set) []string {
	values := []string{}
	for _, e := range set.Elements() {
		if s, ok := e.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
			values = append(values, s.ValueString())
		}
	}
	return values
}

func stringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// jsonStateValue returns the value to store for a JSON-encoded string
// attribute. It keeps the prior value when it is semantically equal to the
// API value, so that key order and whitespace do not cause drift.
func jsonStateValue(prior types.String, apiJSON []byte) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && jsonEqual([]byte(prior.ValueString()), apiJSON) {
		return prior
	}
	return types.StringValue(string(apiJSON))
}

// jsonEqual reports whether two JSON documents decode to equal values.
func jsonEqual(a, b []byte) bool {
	var va, vb any
	if err := json.Unmarshal(a, &va); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &vb); err != nil {
		return false
	}
	return reflect.DeepEqual(va, vb)
}

// graphObjectModel is a JumpCloud graph object reference in Terraform state.
type graphObjectModel struct {
	ID   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

func graphObjectsToAPI(objs []graphObjectModel) []client.GraphObject {
	if len(objs) == 0 {
		return nil
	}
	out := make([]client.GraphObject, len(objs))
	for i, o := range objs {
		out[i] = client.GraphObject{ID: o.ID.ValueString(), Type: o.Type.ValueString()}
	}
	return out
}

// graphObjectsFromAPI converts API graph objects to state. It returns nil
// (null) for an empty list unless the prior state held an empty list.
func graphObjectsFromAPI(objs []client.GraphObject, prior []graphObjectModel) []graphObjectModel {
	if len(objs) == 0 {
		if prior != nil {
			return []graphObjectModel{}
		}
		return nil
	}
	out := make([]graphObjectModel, len(objs))
	for i, o := range objs {
		out[i] = graphObjectModel{ID: types.StringValue(o.ID), Type: types.StringValue(o.Type)}
	}
	return out
}

var pathMemberQuery = path.Root("member_query")

// optionalString returns a string value for a non-empty API value. For an
// empty API value it returns an empty string when the prior value was an
// empty string, and null otherwise.
func optionalString(apiValue string, prior types.String) types.String {
	if apiValue != "" {
		return types.StringValue(apiValue)
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
		return prior
	}
	return types.StringNull()
}

var pathAttributes = path.Root("attributes")
