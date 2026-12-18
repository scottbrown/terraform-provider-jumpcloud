// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type UserGroup struct {
	ID                      string               `json:"id,omitempty"`
	Name                    string               `json:"name"`
	Description             string               `json:"description,omitempty"`
	Email                   string               `json:"email,omitempty"`
	MembershipMethod        string               `json:"membershipMethod,omitempty"`
	Attributes              *UserGroupAttributes `json:"attributes,omitempty"`
	MemberQuery             *MemberQuery         `json:"memberQuery,omitempty"`
	MemberQueryExemptions   []GraphObject        `json:"memberQueryExemptions,omitempty"`
	MemberSuggestionsNotify bool                 `json:"memberSuggestionsNotify,omitempty"`
}

// UserGroupMemberQuery is kept as an alias of MemberQuery.
type UserGroupMemberQuery = MemberQuery

// UserGroupAttributes are the graph attributes of a user group.
//
// Extra holds every key that is not one of the built-in attributes, such as a
// custom attribute that feeds a SAML attribute statement. It round-trips
// through JSON so that an update does not drop keys the provider does not
// model.
type UserGroupAttributes struct {
	Sudo         *SudoAttribute             `json:"sudo,omitempty"`
	PosixGroups  []PosixGroup               `json:"posixGroups,omitempty"`
	LdapGroups   []LdapGroup                `json:"ldapGroups,omitempty"`
	Radius       *RadiusAttribute           `json:"radius,omitempty"`
	SambaEnabled *bool                      `json:"sambaEnabled,omitempty"`
	Extra        map[string]json.RawMessage `json:"-"`
}

// userGroupBuiltinAttributes are the attribute keys that UserGroupAttributes
// models as fields.
var userGroupBuiltinAttributes = map[string]struct{}{
	"sudo":         {},
	"posixGroups":  {},
	"ldapGroups":   {},
	"radius":       {},
	"sambaEnabled": {},
}

// IsBuiltinUserGroupAttribute reports whether key is a built-in user group
// attribute, and so cannot be used as the name of a custom attribute.
func IsBuiltinUserGroupAttribute(key string) bool {
	_, ok := userGroupBuiltinAttributes[key]
	return ok
}

// userGroupKnownAttributes has the fields of UserGroupAttributes without its
// JSON methods.
type userGroupKnownAttributes UserGroupAttributes

// MarshalJSON encodes the built-in attributes and adds the Extra keys.
func (a UserGroupAttributes) MarshalJSON() ([]byte, error) {
	known, err := json.Marshal(userGroupKnownAttributes(a))
	if err != nil || len(a.Extra) == 0 {
		return known, err
	}
	out := map[string]json.RawMessage{}
	if err := json.Unmarshal(known, &out); err != nil {
		return nil, err
	}
	for key, value := range a.Extra {
		if !IsBuiltinUserGroupAttribute(key) {
			out[key] = value
		}
	}
	return json.Marshal(out)
}

// UnmarshalJSON decodes the built-in attributes and keeps every other key in
// Extra.
func (a *UserGroupAttributes) UnmarshalJSON(data []byte) error {
	var known userGroupKnownAttributes
	if err := json.Unmarshal(data, &known); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	*a = UserGroupAttributes(known)
	a.Extra = nil
	for key, value := range all {
		if IsBuiltinUserGroupAttribute(key) {
			continue
		}
		if a.Extra == nil {
			a.Extra = map[string]json.RawMessage{}
		}
		a.Extra[key] = value
	}
	return nil
}

// SudoAttribute grants administrator permissions on bound systems.
type SudoAttribute struct {
	Enabled         bool `json:"enabled"`
	WithoutPassword bool `json:"withoutPassword"`
}

// PosixGroup is a POSIX group to provision on bound resources.
type PosixGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// LdapGroup is an LDAP group to provision on a bound LDAP instance.
type LdapGroup struct {
	Name string `json:"name"`
}

// RadiusAttribute holds RADIUS reply attributes.
type RadiusAttribute struct {
	Reply []RadiusReply `json:"reply,omitempty"`
}

// RadiusReply is one RADIUS reply attribute.
type RadiusReply struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type UserGroupMembership struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (c *Client) CreateUserGroup(ctx context.Context, group *UserGroup) (*UserGroup, error) {
	var result UserGroup
	err := c.do(ctx, "POST", "/usergroups", group, &result)
	if err != nil {
		return nil, fmt.Errorf("creating user group: %w", err)
	}
	return &result, nil
}

func (c *Client) GetUserGroup(ctx context.Context, id string) (*UserGroup, error) {
	var result UserGroup
	err := c.do(ctx, "GET", "/usergroups/"+id, nil, &result)
	if err != nil {
		return nil, fmt.Errorf("getting user group: %w", err)
	}
	return &result, nil
}

func (c *Client) UpdateUserGroup(ctx context.Context, id string, group *UserGroup) (*UserGroup, error) {
	var result UserGroup
	err := c.do(ctx, "PUT", "/usergroups/"+id, group, &result)
	if err != nil {
		return nil, fmt.Errorf("updating user group: %w", err)
	}
	return &result, nil
}

func (c *Client) DeleteUserGroup(ctx context.Context, id string) error {
	err := c.do(ctx, "DELETE", "/usergroups/"+id, nil, nil)
	if err != nil {
		return fmt.Errorf("deleting user group: %w", err)
	}
	return nil
}

func (c *Client) ListUserGroups(ctx context.Context, params *PaginationParams) ([]UserGroup, error) {
	path := c.buildPaginatedPath("/usergroups", params)
	var result []UserGroup
	err := c.do(ctx, "GET", path, nil, &result)
	if err != nil {
		return nil, fmt.Errorf("listing user groups: %w", err)
	}
	return result, nil
}

func (c *Client) GetUserGroupByName(ctx context.Context, name string) (*UserGroup, error) {
	limit := 100
	skip := 0
	for {
		groups, err := c.ListUserGroups(ctx, &PaginationParams{Limit: limit, Skip: skip})
		if err != nil {
			return nil, err
		}
		for i := range groups {
			if groups[i].Name == name {
				return &groups[i], nil
			}
		}
		if len(groups) < limit {
			break
		}
		skip += limit
	}
	return nil, fmt.Errorf("user group with name %q not found", name)
}

// GetUserGroupMembers returns every member of the user group. It reads the
// GraphConnection list page by page.
func (c *Client) GetUserGroupMembers(ctx context.Context, groupID string) ([]UserGroupMembership, error) {
	assocs, err := c.listGraphMembers(ctx, "/usergroups/"+url.PathEscape(groupID))
	if err != nil {
		return nil, fmt.Errorf("getting user group members: %w", err)
	}
	return graphEdges(assocs, func(id, typ string) UserGroupMembership {
		return UserGroupMembership{ID: id, Type: typ}
	}), nil
}

func (c *Client) AddUserGroupMember(ctx context.Context, groupID string, member *UserGroupMembership) error {
	path := fmt.Sprintf("/usergroups/%s/members", groupID)
	body := map[string]any{
		"op":   "add",
		"type": member.Type,
		"id":   member.ID,
	}
	err := c.do(ctx, "POST", path, body, nil)
	if err != nil {
		return fmt.Errorf("adding user group member: %w", err)
	}
	return nil
}

func (c *Client) RemoveUserGroupMember(ctx context.Context, groupID, memberID string) error {
	path := fmt.Sprintf("/usergroups/%s/members", groupID)
	body := map[string]any{
		"op":   "remove",
		"type": "user",
		"id":   memberID,
	}
	err := c.do(ctx, "POST", path, body, nil)
	if err != nil {
		return fmt.Errorf("removing user group member: %w", err)
	}
	return nil
}
