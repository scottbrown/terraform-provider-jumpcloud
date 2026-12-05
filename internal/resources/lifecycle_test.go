// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

// harness drives a resource's CRUD and import methods directly, the way the
// framework would, against a fake JumpCloud API.
type harness[M any] struct {
	t      *testing.T
	ctx    context.Context
	r      resource.Resource
	schema schema.Schema
	fake   *fakejc.Server
}

func newHarness[M any](t *testing.T, r resource.Resource) *harness[M] {
	t.Helper()
	ctx := context.Background()
	fake := fakejc.New(t)

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	requireNoDiags(t, "schema", schemaResp.Diagnostics)

	rc, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("resource does not implement ResourceWithConfigure")
	}
	var configureResp resource.ConfigureResponse
	rc.Configure(ctx, resource.ConfigureRequest{ProviderData: fake.Client()}, &configureResp)
	requireNoDiags(t, "configure", configureResp.Diagnostics)

	return &harness[M]{t: t, ctx: ctx, r: r, schema: schemaResp.Schema, fake: fake}
}

func (h *harness[M]) emptyState() tfsdk.State {
	return tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.schema.Type().TerraformType(h.ctx), nil)}
}

func (h *harness[M]) raw(model M) tftypes.Value {
	h.t.Helper()
	s := h.emptyState()
	requireNoDiags(h.t, "encode model", s.Set(h.ctx, &model))
	return s.Raw
}

func (h *harness[M]) decode(s tfsdk.State) M {
	h.t.Helper()
	var m M
	requireNoDiags(h.t, "decode state", s.Get(h.ctx, &m))
	return m
}

// plan converts null top-level computed attributes to unknown, or to their
// prior-state value when prior is non-nil, as Terraform does when planning.
func (h *harness[M]) plan(model M, prior *tftypes.Value) tfsdk.Plan {
	h.t.Helper()
	raw := h.raw(model)
	var priorAttrs map[string]tftypes.Value
	if prior != nil {
		if err := prior.As(&priorAttrs); err != nil {
			h.t.Fatalf("reading prior state: %v", err)
		}
	}
	var attrs map[string]tftypes.Value
	if err := raw.As(&attrs); err != nil {
		h.t.Fatalf("reading plan: %v", err)
	}
	for name, attr := range h.schema.Attributes {
		if !attr.IsComputed() || !attrs[name].IsNull() {
			continue
		}
		if d, ok := h.defaultValue(attr); ok {
			attrs[name] = d
			continue
		}
		if priorValue, ok := priorAttrs[name]; ok {
			attrs[name] = priorValue
		} else {
			attrs[name] = tftypes.NewValue(attrs[name].Type(), tftypes.UnknownValue)
		}
	}
	return tfsdk.Plan{Schema: h.schema, Raw: tftypes.NewValue(raw.Type(), attrs)}
}

func (h *harness[M]) defaultValue(a schema.Attribute) (tftypes.Value, bool) {
	h.t.Helper()
	var v attr.Value
	switch a := a.(type) {
	case schema.BoolAttribute:
		if a.Default == nil {
			return tftypes.Value{}, false
		}
		var resp defaults.BoolResponse
		a.Default.DefaultBool(h.ctx, defaults.BoolRequest{}, &resp)
		v = resp.PlanValue
	case schema.StringAttribute:
		if a.Default == nil {
			return tftypes.Value{}, false
		}
		var resp defaults.StringResponse
		a.Default.DefaultString(h.ctx, defaults.StringRequest{}, &resp)
		v = resp.PlanValue
	case schema.Int64Attribute:
		if a.Default == nil {
			return tftypes.Value{}, false
		}
		var resp defaults.Int64Response
		a.Default.DefaultInt64(h.ctx, defaults.Int64Request{}, &resp)
		v = resp.PlanValue
	default:
		return tftypes.Value{}, false
	}
	tv, err := v.ToTerraformValue(h.ctx)
	if err != nil {
		h.t.Fatalf("converting default value: %v", err)
	}
	return tv, true
}

func (h *harness[M]) config(model M) tfsdk.Config {
	return tfsdk.Config{Schema: h.schema, Raw: h.raw(model)}
}

func (h *harness[M]) create(model M) tfsdk.State {
	h.t.Helper()
	resp := resource.CreateResponse{State: h.emptyState()}
	h.r.Create(h.ctx, resource.CreateRequest{Plan: h.plan(model, nil), Config: h.config(model)}, &resp)
	requireNoDiags(h.t, "create", resp.Diagnostics)
	requireFullyKnown(h.t, "create", resp.State)
	return resp.State
}

func (h *harness[M]) createDiags(model M) diag.Diagnostics {
	resp := resource.CreateResponse{State: h.emptyState()}
	h.r.Create(h.ctx, resource.CreateRequest{Plan: h.plan(model, nil), Config: h.config(model)}, &resp)
	return resp.Diagnostics
}

func (h *harness[M]) readDiags(state tfsdk.State) (tfsdk.State, diag.Diagnostics) {
	resp := resource.ReadResponse{State: state}
	h.r.Read(h.ctx, resource.ReadRequest{State: state}, &resp)
	return resp.State, resp.Diagnostics
}

func (h *harness[M]) read(state tfsdk.State) tfsdk.State {
	h.t.Helper()
	newState, diags := h.readDiags(state)
	requireNoDiags(h.t, "read", diags)
	if newState.Raw.IsNull() {
		h.t.Fatal("read removed the resource from state")
	}
	return newState
}

func (h *harness[M]) update(state tfsdk.State, model M) tfsdk.State {
	h.t.Helper()
	newState, diags := h.updateDiags(state, model)
	requireNoDiags(h.t, "update", diags)
	requireFullyKnown(h.t, "update", newState)
	return newState
}

func (h *harness[M]) updateDiags(state tfsdk.State, model M) (tfsdk.State, diag.Diagnostics) {
	h.t.Helper()
	resp := resource.UpdateResponse{State: state}
	req := resource.UpdateRequest{Plan: h.plan(model, &state.Raw), State: state, Config: h.config(model)}
	h.r.Update(h.ctx, req, &resp)
	return resp.State, resp.Diagnostics
}

func (h *harness[M]) delete(state tfsdk.State) {
	h.t.Helper()
	requireNoDiags(h.t, "delete", h.deleteDiags(state))
}

func (h *harness[M]) deleteDiags(state tfsdk.State) diag.Diagnostics {
	resp := resource.DeleteResponse{State: state}
	h.r.Delete(h.ctx, resource.DeleteRequest{State: state}, &resp)
	return resp.Diagnostics
}

func (h *harness[M]) importState(id string) tfsdk.State {
	h.t.Helper()
	state, diags := h.importDiags(id)
	requireNoDiags(h.t, "import", diags)
	return state
}

func (h *harness[M]) importDiags(id string) (tfsdk.State, diag.Diagnostics) {
	ri, ok := h.r.(resource.ResourceWithImportState)
	if !ok {
		h.t.Fatal("resource does not implement ResourceWithImportState")
	}
	resp := resource.ImportStateResponse{State: h.emptyState()}
	ri.ImportState(h.ctx, resource.ImportStateRequest{ID: id}, &resp)
	return resp.State, resp.Diagnostics
}

// requireRemovedAfterDelete checks that Read drops the resource once it no
// longer exists upstream.
func (h *harness[M]) requireRemovedAfterDelete(state tfsdk.State) {
	h.t.Helper()
	newState, diags := h.readDiags(state)
	requireNoDiags(h.t, "read after delete", diags)
	if !newState.Raw.IsNull() {
		h.t.Fatal("expected read to remove the resource from state")
	}
}

func requireNoDiags(t *testing.T, step string, diags diag.Diagnostics) {
	t.Helper()
	if diags.HasError() {
		t.Fatalf("%s: unexpected diagnostics: %v", step, diags)
	}
}

func requireFullyKnown(t *testing.T, step string, s tfsdk.State) {
	t.Helper()
	if !s.Raw.IsFullyKnown() {
		t.Fatalf("%s: state contains unknown values, which Terraform rejects after apply: %v", step, s.Raw)
	}
}

func requireErrorDiag(t *testing.T, step string, diags diag.Diagnostics) {
	t.Helper()
	if !diags.HasError() {
		t.Fatalf("%s: expected an error diagnostic", step)
	}
}

var idPath = path.Root("id")
