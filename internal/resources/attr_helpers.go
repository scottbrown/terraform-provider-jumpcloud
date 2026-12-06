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

// optionalInt64 returns an int64 value for a non-zero API value. For zero it
// returns zero when the prior value was zero, and null otherwise.
func optionalInt64(apiValue int64, prior types.Int64) types.Int64 {
	if apiValue != 0 {
		return types.Int64Value(apiValue)
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueInt64() == 0 {
		return prior
	}
	return types.Int64Null()
}

// optionalStrings returns the API list, or nil (null) for an empty list
// unless the prior value was an empty list.
func optionalStrings(apiValue, prior []string) []string {
	if len(apiValue) > 0 {
		return apiValue
	}
	if prior != nil {
		return []string{}
	}
	return nil
}

// normalizeJSON converts v to the generic form that encoding/json produces
// when it decodes into an any (maps, slices, float64, string, bool, nil).
func normalizeJSON(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return v
	}
	return out
}

// jsonSubset reports whether want is contained in got: every object key in
// want is present in got with a contained value, arrays have the same length
// and contained elements, and other values are equal. Both values must be in
// the generic form that encoding/json decodes into.
func jsonSubset(want, got any) bool {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return false
		}
		for k, wv := range w {
			gv, ok := g[k]
			if !ok || !jsonSubset(wv, gv) {
				return false
			}
		}
		return true
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return false
		}
		for i := range w {
			if !jsonSubset(w[i], g[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(want, got)
	}
}
