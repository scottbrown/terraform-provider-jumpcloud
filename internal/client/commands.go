// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/url"
)

type Command struct {
	ID             string `json:"id,omitempty"`
	Name           string `json:"name"`
	Command        string `json:"command"`
	CommandType    string `json:"commandType"`
	User           string `json:"user,omitempty"`
	Sudo           bool   `json:"sudo,omitempty"`
	Shell          string `json:"shell,omitempty"`
	Trigger        string `json:"trigger,omitempty"`
	Schedule       string `json:"schedule,omitempty"`
	ScheduleRepeat string `json:"scheduleRepeatType,omitempty"`
	Timeout        string `json:"timeout,omitempty"`
	LaunchType     string `json:"launchType,omitempty"`
	Organization   string `json:"organization,omitempty"`
	// The fields below are always sent. The update replaces the command, so
	// a field left out could be reset by the API.
	Description       string   `json:"description"`
	TimeToLiveSeconds int64    `json:"timeToLiveSeconds"`
	ScheduleYear      int64    `json:"scheduleYear"`
	Files             []string `json:"files"`
	CommandRunners    []string `json:"commandRunners"`
	// TemplatingRequired is always sent. If it were omitted the API could
	// reset it to false, and the {{name}} placeholders in the script would
	// reach the shell as literal text.
	TemplatingRequired bool `json:"templatingRequired"`
	// Template is a pointer so that nil omits the field and an empty string
	// is still sent.
	Template *string `json:"template,omitempty"`
}

type CommandAssociation struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type commandListResponse struct {
	TotalCount int       `json:"totalCount"`
	Results    []Command `json:"results"`
}

// commandBody returns a copy of cmd in which the ID lists are never nil, so
// that they are sent as empty arrays, not as null.
func commandBody(cmd *Command) *Command {
	body := *cmd
	if body.Files == nil {
		body.Files = []string{}
	}
	if body.CommandRunners == nil {
		body.CommandRunners = []string{}
	}
	return &body
}

func (c *Client) CreateCommand(ctx context.Context, cmd *Command) (*Command, error) {
	var result Command
	err := c.doV1(ctx, "POST", "/commands", commandBody(cmd), &result)
	if err != nil {
		return nil, fmt.Errorf("creating command: %w", err)
	}
	return &result, nil
}

func (c *Client) GetCommand(ctx context.Context, id string) (*Command, error) {
	var result Command
	err := c.doV1(ctx, "GET", "/commands/"+id, nil, &result)
	if err != nil {
		return nil, fmt.Errorf("getting command: %w", err)
	}
	return &result, nil
}

func (c *Client) UpdateCommand(ctx context.Context, id string, cmd *Command) (*Command, error) {
	var result Command
	err := c.doV1(ctx, "PUT", "/commands/"+id, commandBody(cmd), &result)
	if err != nil {
		return nil, fmt.Errorf("updating command: %w", err)
	}
	return &result, nil
}

func (c *Client) DeleteCommand(ctx context.Context, id string) error {
	err := c.doV1(ctx, "DELETE", "/commands/"+id, nil, nil)
	if err != nil {
		return fmt.Errorf("deleting command: %w", err)
	}
	return nil
}

func (c *Client) ListCommands(ctx context.Context, params *PaginationParams) ([]Command, error) {
	path := c.buildPaginatedPath("/commands", params)
	var resp commandListResponse
	err := c.doV1(ctx, "GET", path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("listing commands: %w", err)
	}
	return resp.Results, nil
}

// GetCommandAssociations returns every association of the command with
// targets of targetType. It reads the GraphConnection list page by page.
func (c *Client) GetCommandAssociations(ctx context.Context, commandID, targetType string) ([]CommandAssociation, error) {
	assocs, err := c.listGraphAssociations(ctx, "/commands/"+url.PathEscape(commandID), targetType)
	if err != nil {
		return nil, fmt.Errorf("getting command associations: %w", err)
	}
	return graphEdges(assocs, func(id, typ string) CommandAssociation {
		return CommandAssociation{ID: id, Type: typ}
	}), nil
}

func (c *Client) AddCommandAssociation(ctx context.Context, commandID string, assoc *CommandAssociation) error {
	path := fmt.Sprintf("/commands/%s/associations", commandID)
	body := map[string]any{
		"op":   "add",
		"type": assoc.Type,
		"id":   assoc.ID,
	}
	err := c.do(ctx, "POST", path, body, nil)
	if err != nil {
		return fmt.Errorf("adding command association: %w", err)
	}
	return nil
}

func (c *Client) RemoveCommandAssociation(ctx context.Context, commandID string, assoc *CommandAssociation) error {
	path := fmt.Sprintf("/commands/%s/associations", commandID)
	body := map[string]any{
		"op":   "remove",
		"type": assoc.Type,
		"id":   assoc.ID,
	}
	err := c.do(ctx, "POST", path, body, nil)
	if err != nil {
		return fmt.Errorf("removing command association: %w", err)
	}
	return nil
}
