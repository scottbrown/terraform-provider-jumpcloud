// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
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

	optional := []string{"shell", "trigger", "schedule", "schedule_repeat", "timeout", "launch_type"}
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
		Name:        types.StringValue("uptime"),
		Command:     types.StringValue("uptime\n"),
		CommandType: types.StringValue("linux"),
		User:        types.StringValue("000000000000000000000000"),
		Sudo:        types.BoolValue(false),
		Shell:       types.StringValue("/bin/bash"),
		Timeout:     types.StringValue("120"),
	})
	id := h.decode(state).ID.ValueString()

	state = h.read(state)
	state = h.update(state, CommandResourceModel{
		Name:        types.StringValue("uptime"),
		Command:     types.StringValue("uptime -p\n"),
		CommandType: types.StringValue("linux"),
		User:        types.StringValue("000000000000000000000000"),
		Sudo:        types.BoolValue(true),
		Shell:       types.StringValue("/bin/bash"),
		Timeout:     types.StringValue("120"),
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

func TestCommandResource_AdditionalFields(t *testing.T) {
	h := newHarness[CommandResourceModel](t, NewCommandResource())

	state := h.create(CommandResourceModel{
		Name:               types.StringValue("deploy"),
		Command:            types.StringValue("./deploy.sh\n"),
		CommandType:        types.StringValue("linux"),
		Description:        types.StringValue("Deploys the app"),
		TimeToLiveSeconds:  types.Int64Value(3600),
		ScheduleYear:       types.Int64Value(2027),
		Files:              []string{"file-1", "file-2"},
		CommandRunners:     []string{"runner-1"},
		Template:           types.StringValue("tmpl-1"),
		TemplatingRequired: types.BoolValue(true),
	})
	id := h.decode(state).ID.ValueString()

	upstream := h.fake.Get("/commands", id)
	want := map[string]any{
		"description":        "Deploys the app",
		"timeToLiveSeconds":  float64(3600),
		"scheduleYear":       float64(2027),
		"template":           "tmpl-1",
		"templatingRequired": true,
	}
	for k, v := range want {
		if upstream[k] != v {
			t.Errorf("expected upstream %s=%v, got %v", k, v, upstream[k])
		}
	}
	if files, ok := upstream["files"].([]any); !ok || len(files) != 2 {
		t.Errorf("expected 2 upstream files, got %v", upstream["files"])
	}
	if runners, ok := upstream["commandRunners"].([]any); !ok || len(runners) != 1 {
		t.Errorf("expected 1 upstream command runner, got %v", upstream["commandRunners"])
	}

	read := h.read(state)
	if !read.Raw.Equal(state.Raw) {
		t.Errorf("read changed state (drift):\nbefore: %v\nafter:  %v", state.Raw, read.Raw)
	}

	state = h.update(read, CommandResourceModel{
		Name:        types.StringValue("deploy"),
		Command:     types.StringValue("./deploy.sh\n"),
		CommandType: types.StringValue("linux"),
	})
	got := h.decode(h.read(state))
	if !got.Description.IsNull() || !got.TimeToLiveSeconds.IsNull() || !got.ScheduleYear.IsNull() ||
		got.Files != nil || got.CommandRunners != nil || !got.Template.IsNull() || got.TemplatingRequired.ValueBool() {
		t.Errorf("expected removed fields to be null or false, got %+v", got)
	}
}
