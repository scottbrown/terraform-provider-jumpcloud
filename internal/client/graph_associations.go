// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// graphAssociationPageSize is the largest page the v2 associations endpoints
// return. They return 10 entries when no limit is sent.
const graphAssociationPageSize = 100

// AssociationSudo is the sudo attribute of an association between a user and
// a system or system group.
type AssociationSudo struct {
	Enabled         bool `json:"enabled"`
	WithoutPassword bool `json:"withoutPassword"`
}

// GraphAssociation is one direct association of a graph object, such as a
// user or a user group, with a target.
type GraphAssociation struct {
	ID   string
	Type string
	// Sudo is the sudo attribute of the association, or nil when the API
	// returned none.
	Sudo *AssociationSudo
}

type graphObject struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type graphConnection struct {
	To         *graphObject   `json:"to"`
	Attributes map[string]any `json:"attributes,omitempty"`
	// ID and Type are set when an entry comes back without the "to"
	// wrapper.
	ID   string `json:"id"`
	Type string `json:"type"`
}

// UnmarshalJSON reads a GraphConnection, {"attributes": {...}, "to": {"id",
// "type"}}, which is what the v2 associations endpoints return. It also reads
// a bare {"id", "type"} entry.
func (a *GraphAssociation) UnmarshalJSON(data []byte) error {
	var gc graphConnection
	if err := json.Unmarshal(data, &gc); err != nil {
		return err
	}

	*a = GraphAssociation{ID: gc.ID, Type: gc.Type}
	attrs := gc.Attributes
	if gc.To != nil {
		a.ID = gc.To.ID
		a.Type = gc.To.Type
		if len(attrs) == 0 {
			attrs = gc.To.Attributes
		}
	}
	a.Sudo = sudoFromAttributes(attrs)
	return nil
}

func sudoFromAttributes(attrs map[string]any) *AssociationSudo {
	raw, ok := attrs["sudo"].(map[string]any)
	if !ok {
		return nil
	}
	sudo := &AssociationSudo{}
	sudo.Enabled, _ = raw["enabled"].(bool)
	sudo.WithoutPassword, _ = raw["withoutPassword"].(bool)
	return sudo
}

// listGraphAssociations returns every direct association of the object at
// parentPath (for example "/usergroups/{id}") with targets of targetType,
// reading all pages.
func (c *Client) listGraphAssociations(ctx context.Context, parentPath, targetType string) ([]GraphAssociation, error) {
	q := url.Values{}
	q.Set("targets", targetType)
	return c.listGraphConnections(ctx, parentPath+"/associations", q)
}

// listGraphMembers returns every direct member of the group at parentPath
// (for example "/usergroups/{id}"), reading all pages.
func (c *Client) listGraphMembers(ctx context.Context, parentPath string) ([]GraphAssociation, error) {
	return c.listGraphConnections(ctx, parentPath+"/members", url.Values{})
}

// listGraphConnections reads every page of a v2 graph list endpoint, such as
// ".../associations" or ".../members", which returns GraphConnections and
// only 10 of them when no limit is sent. query holds any other parameters.
func (c *Client) listGraphConnections(ctx context.Context, path string, query url.Values) ([]GraphAssociation, error) {
	all := []GraphAssociation{}
	for skip := 0; ; skip += graphAssociationPageSize {
		q := url.Values{}
		for k, v := range query {
			q[k] = v
		}
		q.Set("limit", strconv.Itoa(graphAssociationPageSize))
		q.Set("skip", strconv.Itoa(skip))

		var page []GraphAssociation
		if err := c.do(ctx, "GET", path+"?"+q.Encode(), nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < graphAssociationPageSize {
			return all, nil
		}
	}
}

// graphEdges converts graph associations to one of the {id, type} edge types
// the association and membership clients return.
func graphEdges[T any](assocs []GraphAssociation, edge func(id, typ string) T) []T {
	result := make([]T, 0, len(assocs))
	for _, a := range assocs {
		result = append(result, edge(a.ID, a.Type))
	}
	return result
}

// setGraphAssociation adds or removes a direct association of the object at
// parentPath.
func (c *Client) setGraphAssociation(ctx context.Context, parentPath, op string, assoc *GraphAssociation) error {
	body := map[string]any{
		"op":   op,
		"type": assoc.Type,
		"id":   assoc.ID,
	}
	if assoc.Sudo != nil && op == "add" {
		body["attributes"] = map[string]any{"sudo": assoc.Sudo}
	}
	return c.do(ctx, "POST", parentPath+"/associations", body, nil)
}

// GetUserGroupAssociations returns the direct associations of a user group
// with targets of targetType.
func (c *Client) GetUserGroupAssociations(ctx context.Context, groupID, targetType string) ([]GraphAssociation, error) {
	result, err := c.listGraphAssociations(ctx, "/usergroups/"+url.PathEscape(groupID), targetType)
	if err != nil {
		return nil, fmt.Errorf("getting user group associations: %w", err)
	}
	return result, nil
}

// AddUserGroupAssociation associates a user group with a target.
func (c *Client) AddUserGroupAssociation(ctx context.Context, groupID string, assoc *GraphAssociation) error {
	if err := c.setGraphAssociation(ctx, "/usergroups/"+url.PathEscape(groupID), "add", assoc); err != nil {
		return fmt.Errorf("adding user group association: %w", err)
	}
	return nil
}

// RemoveUserGroupAssociation removes the association of a user group with a
// target.
func (c *Client) RemoveUserGroupAssociation(ctx context.Context, groupID string, assoc *GraphAssociation) error {
	if err := c.setGraphAssociation(ctx, "/usergroups/"+url.PathEscape(groupID), "remove", assoc); err != nil {
		return fmt.Errorf("removing user group association: %w", err)
	}
	return nil
}

// GetUserAssociations returns the direct associations of a user with
// targets of targetType.
func (c *Client) GetUserAssociations(ctx context.Context, userID, targetType string) ([]GraphAssociation, error) {
	result, err := c.listGraphAssociations(ctx, "/users/"+url.PathEscape(userID), targetType)
	if err != nil {
		return nil, fmt.Errorf("getting user associations: %w", err)
	}
	return result, nil
}

// AddUserAssociation associates a user with a target. A non-nil Sudo is sent
// as the association's sudo attribute.
func (c *Client) AddUserAssociation(ctx context.Context, userID string, assoc *GraphAssociation) error {
	if err := c.setGraphAssociation(ctx, "/users/"+url.PathEscape(userID), "add", assoc); err != nil {
		return fmt.Errorf("adding user association: %w", err)
	}
	return nil
}

// RemoveUserAssociation removes the association of a user with a target.
func (c *Client) RemoveUserAssociation(ctx context.Context, userID string, assoc *GraphAssociation) error {
	if err := c.setGraphAssociation(ctx, "/users/"+url.PathEscape(userID), "remove", assoc); err != nil {
		return fmt.Errorf("removing user association: %w", err)
	}
	return nil
}
