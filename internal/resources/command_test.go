// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

func TestCommandResource_Metadata(t *testing.T) {
	r := NewCommandResource()
	req := resource.MetadataRequest{ProviderTypeName: "jumpcloud"}
	var resp resource.MetadataResponse
	r.Metadata(context.Background(), req, &resp)

	if resp.TypeName != "jumpcloud_command" {
		t.Errorf("expected type name 'jumpcloud_command', got %q", resp.TypeName)
	}
}

func TestCommandResource_Schema(t *testing.T) {
	r := NewCommandResource()
	req := resource.SchemaRequest{}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), req, &resp)

	attrs := resp.Schema.Attributes
	required := []string{"name", "command", "command_type"}
	for _, name := range required {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsRequired() {
			t.Errorf("expected attribute %q to be required", name)
		}
	}

	optional := []string{"shell", "trigger", "schedule", "schedule_repeat", "timeout", "launch_type", "templating_required", "template", "description", "time_to_live_seconds", "schedule_year", "files", "command_runners"}
	for _, name := range optional {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsOptional() {
			t.Errorf("expected attribute %q to be optional", name)
		}
	}
}

func TestCommandResource_ModelToAPI(t *testing.T) {
	r := &CommandResource{}

	model := &CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		Name:           types.StringValue("Deploy Script"),
		Command:        types.StringValue("#!/bin/bash\necho hello"),
		CommandType:    types.StringValue("mac"),
		User:           types.StringValue("root"),
		Sudo:           types.BoolValue(true),
		Shell:          types.StringValue("bash"),
		Trigger:        types.StringValue("manual"),
		Schedule:       types.StringValue("0 * * * *"),
		ScheduleRepeat: types.StringValue("daily"),
		Timeout:        types.StringValue("300"),
		LaunchType:     types.StringValue("trigger"),
	}

	cmd := r.modelToAPI(model)

	if cmd.Name != "Deploy Script" {
		t.Errorf("expected name 'Deploy Script', got %q", cmd.Name)
	}
	if cmd.Command != "#!/bin/bash\necho hello" {
		t.Errorf("expected command content, got %q", cmd.Command)
	}
	if cmd.CommandType != "mac" {
		t.Errorf("expected command_type 'mac', got %q", cmd.CommandType)
	}
	if cmd.User != "root" {
		t.Errorf("expected user 'root', got %q", cmd.User)
	}
	if !cmd.Sudo {
		t.Error("expected sudo to be true")
	}
	if cmd.Shell != "bash" {
		t.Errorf("expected shell 'bash', got %q", cmd.Shell)
	}
	if cmd.Trigger != "manual" {
		t.Errorf("expected trigger 'manual', got %q", cmd.Trigger)
	}
	if cmd.Schedule != "0 * * * *" {
		t.Errorf("expected schedule '0 * * * *', got %q", cmd.Schedule)
	}
	if cmd.Timeout != "300" {
		t.Errorf("expected timeout '300', got %q", cmd.Timeout)
	}
	if cmd.LaunchType != "trigger" {
		t.Errorf("expected launch_type 'trigger', got %q", cmd.LaunchType)
	}
}

func TestCommandResource_APIToModel(t *testing.T) {
	r := &CommandResource{}

	t.Run("full fields", func(t *testing.T) {
		cmd := &client.Command{
			ID:          "cmd-abc",
			Name:        "Health Check",
			Command:     "curl localhost",
			CommandType: "linux",
			User:        "nobody",
			Sudo:        false,
			Shell:       "sh",
			Trigger:     "periodic",
			Schedule:    "*/5 * * * *",
			LaunchType:  "scheduled",
		}

		var model CommandResourceModel
		r.apiToModel(cmd, &model)

		if model.Name.ValueString() != "Health Check" {
			t.Errorf("expected name 'Health Check', got %q", model.Name.ValueString())
		}
		if model.CommandType.ValueString() != "linux" {
			t.Errorf("expected command_type 'linux', got %q", model.CommandType.ValueString())
		}
		if model.Shell.ValueString() != "sh" {
			t.Errorf("expected shell 'sh', got %q", model.Shell.ValueString())
		}
		if model.LaunchType.ValueString() != "scheduled" {
			t.Errorf("expected launch_type 'scheduled', got %q", model.LaunchType.ValueString())
		}
	})

	t.Run("empty optional fields stay null", func(t *testing.T) {
		cmd := &client.Command{
			ID:          "cmd-xyz",
			Name:        "Simple",
			Command:     "ls",
			CommandType: "mac",
			User:        "root",
		}

		var model CommandResourceModel
		r.apiToModel(cmd, &model)

		if !model.Shell.IsNull() {
			t.Errorf("expected shell to be null, got %q", model.Shell.ValueString())
		}
		if !model.Trigger.IsNull() {
			t.Errorf("expected trigger to be null, got %q", model.Trigger.ValueString())
		}
		if !model.Schedule.IsNull() {
			t.Errorf("expected schedule to be null, got %q", model.Schedule.ValueString())
		}
		if !model.Timeout.IsNull() {
			t.Errorf("expected timeout to be null, got %q", model.Timeout.ValueString())
		}
		if !model.LaunchType.IsNull() {
			t.Errorf("expected launch_type to be null, got %q", model.LaunchType.ValueString())
		}
	})
}

func TestCommandResource_Lifecycle(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())

	state := h.create(CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		Name:           types.StringValue("uptime"),
		Command:        types.StringValue("uptime\n"),
		CommandType:    types.StringValue("linux"),
		User:           types.StringValue("000000000000000000000000"),
		Sudo:           types.BoolValue(false),
		Shell:          types.StringValue("/bin/bash"),
		Timeout:        types.StringValue("120"),
	})
	id := h.decode(state).ID.ValueString()

	state = h.read(state)
	state = h.update(state, CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		Name:           types.StringValue("uptime"),
		Command:        types.StringValue("uptime -p\n"),
		CommandType:    types.StringValue("linux"),
		User:           types.StringValue("000000000000000000000000"),
		Sudo:           types.BoolValue(true),
		Shell:          types.StringValue("/bin/bash"),
		Timeout:        types.StringValue("120"),
	})
	if got := h.fake.Get("/commands", id)["command"]; got != "uptime -p" {
		t.Errorf("expected upstream command 'uptime -p' without trailing newline, got %q", got)
	}

	if got := h.decode(h.importState(id)).Command.ValueString(); got != "uptime -p\n" {
		t.Errorf("expected imported command with trailing newline, got %q", got)
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}

const templatedScript = "#!/bin/bash\ncurl -H \"Authorization: Bearer {{package_download_key}}\" https://example.com/pkg > /tmp/pkg && echo done\n"

func TestCommandResource_TemplatedLifecycle(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())

	config := CommandResourceModel{
		Files:              types.SetNull(types.StringType),
		CommandRunners:     types.SetNull(types.StringType),
		Name:               types.StringValue("Install example package"),
		Command:            types.StringValue(templatedScript),
		CommandType:        types.StringValue("mac"),
		User:               types.StringValue("000000000000000000000000"),
		Sudo:               types.BoolValue(false),
		TemplatingRequired: types.BoolValue(true),
	}
	state := h.create(config)
	id := h.decode(state).ID.ValueString()

	upstream := h.fake.Get("/commands", id)
	if got := upstream["templatingRequired"]; got != true {
		t.Errorf("expected upstream templatingRequired true after create, got %v", got)
	}
	if got, want := upstream["command"], strings.TrimSuffix(templatedScript, "\n"); got != want {
		t.Errorf("script changed in transit:\n got %q\nwant %q", got, want)
	}
	if got := h.decode(state).Template; got.IsUnknown() || got.ValueString() != "" {
		t.Errorf("expected template \"\" after create, got %v", got)
	}

	// An update of another attribute, with templating_required left out of
	// the configuration, keeps the flag on.
	config.Name = types.StringValue("Install example package v2")
	config.TemplatingRequired = types.BoolNull()
	state = h.update(h.read(state), config)
	if got := h.fake.Get("/commands", id)["templatingRequired"]; got != true {
		t.Errorf("expected upstream templatingRequired true after update, got %v", got)
	}

	imported := h.decode(h.importState(id))
	if !imported.TemplatingRequired.ValueBool() {
		t.Error("expected imported templating_required to be true")
	}
	if got := imported.Command.ValueString(); got != templatedScript {
		t.Errorf("imported script differs from configuration:\n got %q\nwant %q", got, templatedScript)
	}

	h.delete(state)
}

func TestCommandResource_UpdateReadsUnknownTemplating(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())
	id := h.fake.Seed("/commands", fakejc.Item{
		"name": "templated", "command": "echo {{name}}", "commandType": "linux", "user": "root",
		"template": "", "templatingRequired": true,
		"description": "Keep me", "timeToLiveSeconds": 600, "scheduleYear": 0,
		"files": []any{"file-1"}, "commandRunners": []any{},
	})

	// State written before the templating attributes existed, not refreshed.
	prior := CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		ID:             types.StringValue(id),
		Name:           types.StringValue("templated"),
		Command:        types.StringValue("echo {{name}}\n"),
		CommandType:    types.StringValue("linux"),
		User:           types.StringValue("root"),
		Sudo:           types.BoolValue(false),
	}
	planned := prior
	planned.Name = types.StringValue("renamed")
	planned.TemplatingRequired = types.BoolUnknown()
	planned.Template = types.StringUnknown()
	planned.Description = types.StringUnknown()
	planned.TimeToLiveSeconds = types.Int64Unknown()
	planned.ScheduleYear = types.Int64Unknown()
	planned.Files = types.SetUnknown(types.StringType)
	planned.CommandRunners = types.SetUnknown(types.StringType)

	resp := resource.UpdateResponse{State: h.emptyState()}
	h.r.Update(h.ctx, resource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: h.schema, Raw: h.raw(planned)},
		State: tfsdk.State{Schema: h.schema, Raw: h.raw(prior)},
	}, &resp)
	requireNoDiags(t, "update", resp.Diagnostics)
	requireFullyKnown(t, "update", resp.State)

	if got := h.fake.Get("/commands", id)["templatingRequired"]; got != true {
		t.Errorf("expected upstream templatingRequired true after update, got %v", got)
	}
	if !h.decode(resp.State).TemplatingRequired.ValueBool() {
		t.Error("expected templating_required true in state")
	}
	upstream := h.fake.Get("/commands", id)
	if files, ok := upstream["files"].([]any); !ok || len(files) != 1 || upstream["description"] != "Keep me" {
		t.Errorf("expected files and description kept upstream, got %v and %v", upstream["files"], upstream["description"])
	}
}

func TestCommandResource_CreateDefaultsTemplatingOff(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())
	state := h.create(CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		Name:           types.StringValue("uptime"),
		Command:        types.StringValue("uptime\n"),
		CommandType:    types.StringValue("linux"),
		User:           types.StringValue("root"),
		Sudo:           types.BoolValue(false),
	})
	m := h.decode(state)
	if m.TemplatingRequired.ValueBool() {
		t.Error("expected templating_required false")
	}
	upstream := h.fake.Get("/commands", m.ID.ValueString())
	if got, ok := upstream["templatingRequired"]; !ok || got != false {
		t.Errorf("expected templatingRequired false to be sent, got %v (present=%v)", got, ok)
	}
	if _, ok := upstream["template"]; ok {
		t.Error("expected template to be left out of the create request")
	}
}

func TestCommandResource_AdditionalFields(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())

	config := CommandResourceModel{
		Name:              types.StringValue("deploy"),
		Command:           types.StringValue("./deploy.sh\n"),
		CommandType:       types.StringValue("linux"),
		User:              types.StringValue("root"),
		Sudo:              types.BoolValue(false),
		Description:       types.StringValue("Deploys the app"),
		TimeToLiveSeconds: types.Int64Value(3600),
		ScheduleYear:      types.Int64Value(2027),
		Files:             stringSet([]string{"file-1", "file-2"}),
		CommandRunners:    stringSet([]string{"runner-1"}),
	}
	state := h.create(config)
	id := h.decode(state).ID.ValueString()

	requireUpstream := func(step string, want map[string]any, files, runners int) {
		t.Helper()
		upstream := h.fake.Get("/commands", id)
		for k, v := range want {
			if upstream[k] != v {
				t.Errorf("%s: expected upstream %s=%v, got %v", step, k, v, upstream[k])
			}
		}
		if got, ok := upstream["files"].([]any); !ok || len(got) != files {
			t.Errorf("%s: expected %d upstream files, got %v", step, files, upstream["files"])
		}
		if got, ok := upstream["commandRunners"].([]any); !ok || len(got) != runners {
			t.Errorf("%s: expected %d upstream command runners, got %v", step, runners, upstream["commandRunners"])
		}
	}
	full := map[string]any{"description": "Deploys the app", "timeToLiveSeconds": float64(3600), "scheduleYear": float64(2027)}
	requireUpstream("create", full, 2, 1)

	read := h.read(state)
	if !read.Raw.Equal(state.Raw) {
		t.Errorf("read changed state (drift):\nbefore: %v\nafter:  %v", state.Raw, read.Raw)
	}

	// Leaving the attributes out of the configuration keeps what JumpCloud holds.
	state = h.update(read, CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		Name:           types.StringValue("deploy v2"),
		Command:        types.StringValue("./deploy.sh\n"),
		CommandType:    types.StringValue("linux"),
		User:           types.StringValue("root"),
		Sudo:           types.BoolValue(false),
	})
	requireUpstream("update without the attributes", full, 2, 1)
	if got := h.decode(state).Description.ValueString(); got != "Deploys the app" {
		t.Errorf("expected description kept in state, got %q", got)
	}

	// Explicit empty values clear them.
	config.Description = types.StringValue("")
	config.TimeToLiveSeconds = types.Int64Value(0)
	config.ScheduleYear = types.Int64Value(0)
	config.Files = stringSet(nil)
	config.CommandRunners = stringSet(nil)
	state = h.update(state, config)
	requireUpstream("clear", map[string]any{"description": "", "timeToLiveSeconds": float64(0), "scheduleYear": float64(0)}, 0, 0)

	imported := h.decode(h.importState(id))
	if imported.Files.IsNull() || len(imported.Files.Elements()) != 0 {
		t.Errorf("expected an empty files set after import, got %v", imported.Files)
	}

	h.delete(state)
}

func TestCommandResource_CreateSendsDefaults(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())
	state := h.create(CommandResourceModel{
		Files:          types.SetNull(types.StringType),
		CommandRunners: types.SetNull(types.StringType),
		Name:           types.StringValue("uptime"),
		Command:        types.StringValue("uptime\n"),
		CommandType:    types.StringValue("linux"),
		User:           types.StringValue("root"),
		Sudo:           types.BoolValue(false),
	})
	m := h.decode(state)
	if m.Description.ValueString() != "" || m.TimeToLiveSeconds.ValueInt64() != 0 || m.ScheduleYear.ValueInt64() != 0 ||
		len(m.Files.Elements()) != 0 || len(m.CommandRunners.Elements()) != 0 {
		t.Errorf("expected empty defaults in state, got %+v", m)
	}
	upstream := h.fake.Get("/commands", m.ID.ValueString())
	for _, k := range []string{"files", "commandRunners"} {
		if got, ok := upstream[k].([]any); !ok || len(got) != 0 {
			t.Errorf("expected %s to be sent as an empty array, got %v", k, upstream[k])
		}
	}
}
