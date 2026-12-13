// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// SystemUser is a JumpCloud user (a v1 "system user").
//
// The v1 PUT endpoint updates only the fields it is sent. The optional
// fields are therefore pointers: nil leaves the field out of the request,
// so JumpCloud keeps its value, and a pointer to the zero value clears it.
type SystemUser struct {
	// ID is read from "_id" (or "id") and never sent.
	ID string `json:"-"`

	Username string `json:"username"`
	Email    string `json:"email"`

	Firstname      *string `json:"firstname,omitempty"`
	Middlename     *string `json:"middlename,omitempty"`
	Lastname       *string `json:"lastname,omitempty"`
	Displayname    *string `json:"displayname,omitempty"`
	AlternateEmail *string `json:"alternateEmail,omitempty"`
	ManagedAppleID *string `json:"managedAppleId,omitempty"`

	Company            *string `json:"company,omitempty"`
	Department         *string `json:"department,omitempty"`
	CostCenter         *string `json:"costCenter,omitempty"`
	JobTitle           *string `json:"jobTitle,omitempty"`
	EmployeeIdentifier *string `json:"employeeIdentifier,omitempty"`
	EmployeeType       *string `json:"employeeType,omitempty"`
	Location           *string `json:"location,omitempty"`
	Manager            *string `json:"manager,omitempty"`
	Description        *string `json:"description,omitempty"`

	Sudo                          *bool  `json:"sudo,omitempty"`
	PasswordlessSudo              *bool  `json:"passwordless_sudo,omitempty"`
	AllowPublicKey                *bool  `json:"allow_public_key,omitempty"`
	EnableManagedUID              *bool  `json:"enable_managed_uid,omitempty"`
	UnixUID                       *int64 `json:"unix_uid,omitempty"`
	UnixGUID                      *int64 `json:"unix_guid,omitempty"`
	LdapBindingUser               *bool  `json:"ldap_binding_user,omitempty"`
	SambaServiceUser              *bool  `json:"samba_service_user,omitempty"`
	PasswordNeverExpires          *bool  `json:"password_never_expires,omitempty"`
	EnableUserPortalMultifactor   *bool  `json:"enable_user_portal_multifactor,omitempty"`
	DisableDeviceMaxLoginAttempts *bool  `json:"disableDeviceMaxLoginAttempts,omitempty"`

	// State is STAGED, ACTIVATED or SUSPENDED.
	State string `json:"state,omitempty"`

	// Password is sent only when set. The API never returns it.
	Password string `json:"password,omitempty"`

	// The lists are pointers so that nil leaves them out of the request and
	// a pointer to an empty slice clears them.
	Attributes   *[]SystemUserAttribute   `json:"attributes,omitempty"`
	Addresses    *[]SystemUserAddress     `json:"addresses,omitempty"`
	PhoneNumbers *[]SystemUserPhoneNumber `json:"phoneNumbers,omitempty"`

	// The fields below are returned by the API. The provider never sets
	// them, so they are left out of every request.
	Activated     bool   `json:"activated,omitempty"`
	Suspended     bool   `json:"suspended,omitempty"`
	AccountLocked bool   `json:"account_locked,omitempty"`
	Created       string `json:"created,omitempty"`
}

type SystemUserAttribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type SystemUserAddress struct {
	Type            string `json:"type,omitempty"`
	StreetAddress   string `json:"streetAddress,omitempty"`
	ExtendedAddress string `json:"extendedAddress,omitempty"`
	PoBox           string `json:"poBox,omitempty"`
	Locality        string `json:"locality,omitempty"`
	Region          string `json:"region,omitempty"`
	PostalCode      string `json:"postalCode,omitempty"`
	Country         string `json:"country,omitempty"`
}

type SystemUserPhoneNumber struct {
	Type   string `json:"type,omitempty"`
	Number string `json:"number"`
}

func (u *SystemUser) UnmarshalJSON(data []byte) error {
	// The v1 API returns the ID as "_id". Accept "id" as well.
	type plain SystemUser
	var raw struct {
		plain
		UnderscoreID string `json:"_id"`
		ID           string `json:"id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*u = SystemUser(raw.plain)
	u.ID = raw.UnderscoreID
	if u.ID == "" {
		u.ID = raw.ID
	}
	return nil
}

type systemUserListResponse struct {
	TotalCount int          `json:"totalCount"`
	Results    []SystemUser `json:"results"`
}

func (c *Client) CreateSystemUser(ctx context.Context, user *SystemUser) (*SystemUser, error) {
	var result SystemUser
	err := c.doV1(ctx, "POST", "/systemusers", user, &result)
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}
	return &result, nil
}

func (c *Client) GetSystemUser(ctx context.Context, id string) (*SystemUser, error) {
	var result SystemUser
	err := c.doV1(ctx, "GET", "/systemusers/"+id, nil, &result)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}
	return &result, nil
}

func (c *Client) UpdateSystemUser(ctx context.Context, id string, user *SystemUser) (*SystemUser, error) {
	var result SystemUser
	err := c.doV1(ctx, "PUT", "/systemusers/"+id, user, &result)
	if err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}
	return &result, nil
}

func (c *Client) DeleteSystemUser(ctx context.Context, id string) error {
	err := c.doV1(ctx, "DELETE", "/systemusers/"+id, nil, nil)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}
	return nil
}

func (c *Client) ListSystemUsers(ctx context.Context, params *PaginationParams) ([]SystemUser, error) {
	path := c.buildPaginatedPath("/systemusers", params)
	var resp systemUserListResponse
	err := c.doV1(ctx, "GET", path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	return resp.Results, nil
}

// SearchSystemUsers returns the users that POST /search/systemusers finds
// for body, which holds a "filter" or a "searchFilter". It pages through all
// results.
func (c *Client) SearchSystemUsers(ctx context.Context, body map[string]any) ([]SystemUser, error) {
	const limit = 100
	var all []SystemUser
	for skip := 0; ; skip += limit {
		page := map[string]any{"limit": limit, "skip": skip}
		for k, v := range body {
			page[k] = v
		}
		var resp systemUserListResponse
		if err := c.doV1(ctx, "POST", "/search/systemusers", page, &resp); err != nil {
			return nil, fmt.Errorf("searching users: %w", err)
		}
		all = append(all, resp.Results...)
		if len(resp.Results) < limit {
			return all, nil
		}
	}
}

// GetSystemUserByUsername returns the one user with the given username.
func (c *Client) GetSystemUserByUsername(ctx context.Context, username string) (*SystemUser, error) {
	return c.getSystemUserBy(ctx, "username", username, func(u *SystemUser) string { return u.Username })
}

// GetSystemUserByEmail returns the one user with the given email address.
func (c *Client) GetSystemUserByEmail(ctx context.Context, email string) (*SystemUser, error) {
	return c.getSystemUserBy(ctx, "email", email, func(u *SystemUser) string { return u.Email })
}

// getSystemUserBy runs a text search on field, which matches part of the
// value, and keeps only the results whose whole value matches, ignoring case,
// because JumpCloud treats usernames and email addresses as case-insensitive.
// It is an error when there is not exactly one match.
func (c *Client) getSystemUserBy(ctx context.Context, field, value string, get func(*SystemUser) string) (*SystemUser, error) {
	users, err := c.SearchSystemUsers(ctx, map[string]any{
		"searchFilter": map[string]any{"searchTerm": value, "fields": []string{field}},
	})
	if err != nil {
		return nil, err
	}
	var matches []SystemUser
	for i := range users {
		if strings.EqualFold(get(&users[i]), value) {
			matches = append(matches, users[i])
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("user with %s %q not found", field, value)
	case 1:
		return &matches[0], nil
	default:
		return nil, fmt.Errorf("found %d users with %s %q", len(matches), field, value)
	}
}
