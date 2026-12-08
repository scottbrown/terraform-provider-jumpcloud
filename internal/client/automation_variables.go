// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
)

// The automation variables API is not part of JumpCloud's published OpenAPI
// specification. The request and response shapes here were established by
// probing the live API.

const (
	AutomationVariableScopeOrganization = "ORGANIZATION"
	AutomationVariableKindScalar        = "SCALAR"
	AutomationVariableDataTypeString    = "STRING"

	// AutomationVariableSecretMask is what the API returns in place of the
	// value of a secret variable.
	AutomationVariableSecretMask = "***"

	automationVariableAssociationCommand = "VARIABLE_ASSOCIATION_TYPE_COMMAND"
	automationVariableAssociationAdd     = "VARIABLE_ASSOCIATION_OPERATION_ADD"
	automationVariableAssociationRemove  = "VARIABLE_ASSOCIATION_OPERATION_REMOVE"
)

// AutomationVariable is a value that JumpCloud substitutes for a {{name}}
// placeholder in a templated command.
//
// The API never returns the value of a secret variable. Value then holds
// AutomationVariableSecretMask.
type AutomationVariable struct {
	ID          string
	Name        string
	Description string
	Scope       string
	Kind        string
	DataType    string
	Secret      bool
	Value       string
}

// AutomationVariableAssociation is a binding of a variable to a target.
type AutomationVariableAssociation struct {
	TargetID   string `json:"targetId"`
	TargetType string `json:"targetType"`
}

type automationVariableMeta struct {
	Key          string `json:"key"`
	Description  string `json:"description"`
	Scope        string `json:"scope"`
	VariableKind string `json:"variableKind"`
}

type automationVariableEntry struct {
	Key      string `json:"key"`
	DataType string `json:"dataType"`
	IsSecret bool   `json:"isSecret"`
	Value    string `json:"value"`
}

type automationVariableConfigPayload struct {
	Meta    automationVariableMeta    `json:"meta"`
	Entries []automationVariableEntry `json:"entries"`
}

type automationVariableWire struct {
	ID            string                          `json:"id,omitempty"`
	ConfigPayload automationVariableConfigPayload `json:"configPayload"`
}

type automationVariableListResponse struct {
	Results    []automationVariableWire `json:"results"`
	TotalCount int                      `json:"totalCount"`
}

type automationVariableAssociationsResponse struct {
	Associations []AutomationVariableAssociation `json:"associations"`
}

type automationVariableAssociationOperation struct {
	Op   string `json:"op"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

type automationVariableAssociationRequest struct {
	Operations []automationVariableAssociationOperation `json:"operations"`
}

func (v *AutomationVariable) toWire() *automationVariableWire {
	return &automationVariableWire{
		ConfigPayload: automationVariableConfigPayload{
			Meta: automationVariableMeta{
				Key:          v.Name,
				Description:  v.Description,
				Scope:        v.Scope,
				VariableKind: v.Kind,
			},
			// The value is always sent. The API rejects an update without it.
			Entries: []automationVariableEntry{{
				Key:      v.Name,
				DataType: v.DataType,
				IsSecret: v.Secret,
				Value:    v.Value,
			}},
		},
	}
}

func (w *automationVariableWire) toVariable() *AutomationVariable {
	meta := w.ConfigPayload.Meta
	v := &AutomationVariable{
		ID:          w.ID,
		Name:        meta.Key,
		Description: meta.Description,
		Scope:       meta.Scope,
		Kind:        meta.VariableKind,
	}
	if len(w.ConfigPayload.Entries) > 0 {
		entry := w.ConfigPayload.Entries[0]
		v.DataType = entry.DataType
		v.Secret = entry.IsSecret
		v.Value = entry.Value
	}
	return v
}

func (c *Client) CreateAutomationVariable(ctx context.Context, v *AutomationVariable) (*AutomationVariable, error) {
	var result automationVariableWire
	err := c.do(ctx, "POST", "/automation-variables", v.toWire(), &result)
	if err != nil {
		return nil, fmt.Errorf("creating automation variable: %w", err)
	}
	return result.toVariable(), nil
}

func (c *Client) GetAutomationVariable(ctx context.Context, id string) (*AutomationVariable, error) {
	var result automationVariableWire
	err := c.do(ctx, "GET", "/automation-variables/"+id, nil, &result)
	if err != nil {
		return nil, fmt.Errorf("getting automation variable: %w", err)
	}
	return result.toVariable(), nil
}

// UpdateAutomationVariable replaces the variable. The API has no partial
// update, so v must hold every field, including the value.
func (c *Client) UpdateAutomationVariable(ctx context.Context, id string, v *AutomationVariable) (*AutomationVariable, error) {
	var result automationVariableWire
	err := c.do(ctx, "PUT", "/automation-variables/"+id, v.toWire(), &result)
	if err != nil {
		return nil, fmt.Errorf("updating automation variable: %w", err)
	}
	return result.toVariable(), nil
}

func (c *Client) DeleteAutomationVariable(ctx context.Context, id string) error {
	err := c.do(ctx, "DELETE", "/automation-variables/"+id, nil, nil)
	if err != nil {
		return fmt.Errorf("deleting automation variable: %w", err)
	}
	return nil
}

func (c *Client) ListAutomationVariables(ctx context.Context, params *PaginationParams) ([]AutomationVariable, error) {
	path := c.buildPaginatedPath("/automation-variables", params)
	var resp automationVariableListResponse
	err := c.do(ctx, "GET", path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("listing automation variables: %w", err)
	}
	variables := make([]AutomationVariable, 0, len(resp.Results))
	for i := range resp.Results {
		variables = append(variables, *resp.Results[i].toVariable())
	}
	return variables, nil
}

// GetAutomationVariableByName pages through every variable, because the API
// cannot filter by name.
func (c *Client) GetAutomationVariableByName(ctx context.Context, name string) (*AutomationVariable, error) {
	limit := 100
	skip := 0
	for {
		variables, err := c.ListAutomationVariables(ctx, &PaginationParams{Limit: limit, Skip: skip})
		if err != nil {
			return nil, err
		}
		for i := range variables {
			if variables[i].Name == name {
				return &variables[i], nil
			}
		}
		if len(variables) < limit {
			break
		}
		skip += limit
	}
	return nil, fmt.Errorf("automation variable with name %q not found", name)
}

// GetAutomationVariableCommandIDs returns the IDs of the commands the
// variable is associated with. The API returns every association in one
// response and ignores limit and skip.
func (c *Client) GetAutomationVariableCommandIDs(ctx context.Context, variableID string) ([]string, error) {
	var resp automationVariableAssociationsResponse
	err := c.do(ctx, "GET", "/automation-variables/"+variableID+"/associations", nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("getting automation variable associations: %w", err)
	}
	ids := []string{}
	for _, a := range resp.Associations {
		if a.TargetType == automationVariableAssociationCommand {
			ids = append(ids, a.TargetID)
		}
	}
	return ids, nil
}

func (c *Client) AddAutomationVariableCommand(ctx context.Context, variableID, commandID string) error {
	err := c.changeAutomationVariableCommand(ctx, automationVariableAssociationAdd, variableID, commandID)
	if err != nil {
		return fmt.Errorf("adding automation variable association: %w", err)
	}
	return nil
}

func (c *Client) RemoveAutomationVariableCommand(ctx context.Context, variableID, commandID string) error {
	err := c.changeAutomationVariableCommand(ctx, automationVariableAssociationRemove, variableID, commandID)
	if err != nil {
		return fmt.Errorf("removing automation variable association: %w", err)
	}
	return nil
}

func (c *Client) changeAutomationVariableCommand(ctx context.Context, op, variableID, commandID string) error {
	body := automationVariableAssociationRequest{
		Operations: []automationVariableAssociationOperation{{
			Op:   op,
			ID:   commandID,
			Type: automationVariableAssociationCommand,
		}},
	}
	return c.do(ctx, "POST", "/automation-variables/"+variableID+"/associations", body, nil)
}
