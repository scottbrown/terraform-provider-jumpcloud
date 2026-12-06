// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
)

type PasswordPolicy struct {
	ID                                     string `json:"id,omitempty"`
	Name                                   string `json:"name"`
	Description                            string `json:"description,omitempty"`
	Default                                bool   `json:"default,omitempty"`
	MinLength                              int    `json:"minLength,omitempty"`
	EnableMinLength                        bool   `json:"enableMinLength,omitempty"`
	NeedsUppercase                         bool   `json:"needsUppercase,omitempty"`
	NeedsLowercase                         bool   `json:"needsLowercase,omitempty"`
	NeedsNumeric                           bool   `json:"needsNumeric,omitempty"`
	NeedsSymbolic                          bool   `json:"needsSymbolic,omitempty"`
	EnableMaxLoginAttempts                 bool   `json:"enableMaxLoginAttempts,omitempty"`
	MaxLoginAttempts                       int    `json:"maxLoginAttempts,omitempty"`
	EnableLockoutTimeInSeconds             bool   `json:"enableLockoutTimeInSeconds,omitempty"`
	LockoutTimeInSeconds                   int    `json:"lockoutTimeInSeconds,omitempty"`
	EnablePasswordExpirationInDays         bool   `json:"enablePasswordExpirationInDays,omitempty"`
	PasswordExpirationInDays               int    `json:"passwordExpirationInDays,omitempty"`
	EnableDaysBeforeExpirationToForceReset bool   `json:"enableDaysBeforeExpirationToForceReset,omitempty"`
	DaysBeforeExpirationToForceReset       int    `json:"daysBeforeExpirationToForceReset,omitempty"`
	EnableDaysAfterExpirationToSelfRecover bool   `json:"enableDaysAfterExpirationToSelfRecover,omitempty"`
	DaysAfterExpirationToSelfRecover       int    `json:"daysAfterExpirationToSelfRecover,omitempty"`
	EnableMinChangePeriodInDays            bool   `json:"enableMinChangePeriodInDays,omitempty"`
	MinChangePeriodInDays                  int    `json:"minChangePeriodInDays,omitempty"`
	EnableMaxHistory                       bool   `json:"enableMaxHistory,omitempty"`
	MaxHistory                             int    `json:"maxHistory,omitempty"`
	EnableResetLockoutCounter              bool   `json:"enableResetLockoutCounter,omitempty"`
	ResetLockoutCounterMinutes             int    `json:"resetLockoutCounterMinutes,omitempty"`
	DisallowCommonlyUsedPasswords          bool   `json:"disallowCommonlyUsedPasswords,omitempty"`
	DisallowSequentialOrRepetitiveChars    bool   `json:"disallowSequentialOrRepetitiveChars,omitempty"`
	AllowUsernameSubstring                 bool   `json:"allowUsernameSubstring,omitempty"`
	AllowUnenrolledMFAPasswordReset        bool   `json:"allowUnenrolledMFAPasswordReset,omitempty"`
	EnableRecoveryEmail                    bool   `json:"enableRecoveryEmail,omitempty"`
	DisplayComplexityOnResetScreen         bool   `json:"displayComplexityOnResetScreen,omitempty"`
	Precedence                             int    `json:"precedence,omitempty"`

	// GroupIDs are the user groups that the policy applies to. They are sent
	// as groupIds next to the policy, not inside it.
	GroupIDs []string `json:"-"`
}

// passwordPolicyRequest is the body of a create or update request.
type passwordPolicyRequest struct {
	GroupIDs []string        `json:"groupIds,omitempty"`
	Policy   *PasswordPolicy `json:"policy"`
}

type passwordPolicyGetResponse struct {
	ObjectID string         `json:"objectId"`
	Policy   PasswordPolicy `json:"policy"`
	Groups   []struct {
		GroupID string `json:"groupId"`
		Name    string `json:"name"`
	} `json:"groups"`
}

func (r *passwordPolicyGetResponse) toPolicy() *PasswordPolicy {
	result := r.Policy
	result.ID = r.ObjectID
	for _, g := range r.Groups {
		result.GroupIDs = append(result.GroupIDs, g.GroupID)
	}
	return &result
}

// PasswordPolicyPrecedence sets the precedence of one password policy.
type PasswordPolicyPrecedence struct {
	ObjectID   string `json:"objectId"`
	Precedence int    `json:"precedence"`
}

type passwordPolicyListResponse struct {
	Results []struct {
		ObjectID    string `json:"objectId"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Precedence  int    `json:"precedence"`
		Default     bool   `json:"default"`
	} `json:"results"`
}

func (c *Client) CreatePasswordPolicy(ctx context.Context, policy *PasswordPolicy) (*PasswordPolicy, error) {
	var resp passwordPolicyGetResponse
	body := passwordPolicyRequest{GroupIDs: policy.GroupIDs, Policy: policy}
	err := c.do(ctx, "POST", "/passwordpolicies", body, &resp)
	if err != nil {
		return nil, fmt.Errorf("creating password policy: %w", err)
	}
	return resp.toPolicy(), nil
}

func (c *Client) GetPasswordPolicy(ctx context.Context, id string) (*PasswordPolicy, error) {
	var resp passwordPolicyGetResponse
	err := c.do(ctx, "GET", "/passwordpolicies/"+id, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("getting password policy: %w", err)
	}
	return resp.toPolicy(), nil
}

func (c *Client) UpdatePasswordPolicy(ctx context.Context, id string, policy *PasswordPolicy) (*PasswordPolicy, error) {
	var resp passwordPolicyGetResponse
	body := passwordPolicyRequest{GroupIDs: policy.GroupIDs, Policy: policy}
	err := c.do(ctx, "PUT", "/passwordpolicies/"+id, body, &resp)
	if err != nil {
		return nil, fmt.Errorf("updating password policy: %w", err)
	}
	return resp.toPolicy(), nil
}

// SetPasswordPolicyPrecedence updates the precedence of password policies.
func (c *Client) SetPasswordPolicyPrecedence(ctx context.Context, precedences []PasswordPolicyPrecedence) error {
	err := c.do(ctx, "PUT", "/passwordpolicies/precedence/set", precedences, nil)
	if err != nil {
		return fmt.Errorf("setting password policy precedence: %w", err)
	}
	return nil
}

// GetPasswordPolicyForUser returns the password policy that applies to a user.
func (c *Client) GetPasswordPolicyForUser(ctx context.Context, userID string) (*PasswordPolicy, error) {
	var resp passwordPolicyGetResponse
	if err := c.do(ctx, "GET", "/passwordpolicies/user/"+userID, nil, &resp); err != nil {
		return nil, fmt.Errorf("getting password policy for user: %w", err)
	}
	return resp.toPolicy(), nil
}

// GetPasswordPolicyForUserGroup returns the password policy that applies to a user group.
func (c *Client) GetPasswordPolicyForUserGroup(ctx context.Context, groupID string) (*PasswordPolicy, error) {
	var resp passwordPolicyGetResponse
	if err := c.do(ctx, "GET", "/passwordpolicies/usergroup/"+groupID, nil, &resp); err != nil {
		return nil, fmt.Errorf("getting password policy for user group: %w", err)
	}
	return resp.toPolicy(), nil
}

func (c *Client) DeletePasswordPolicy(ctx context.Context, id string) error {
	err := c.do(ctx, "DELETE", "/passwordpolicies/"+id, nil, nil)
	if err != nil {
		return fmt.Errorf("deleting password policy: %w", err)
	}
	return nil
}

func (c *Client) ListPasswordPolicies(ctx context.Context, params *PaginationParams) ([]PasswordPolicy, error) {
	path := c.buildPaginatedPath("/passwordpolicies", params)
	var resp passwordPolicyListResponse
	err := c.do(ctx, "GET", path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("listing password policies: %w", err)
	}
	policies := make([]PasswordPolicy, len(resp.Results))
	for i, r := range resp.Results {
		policies[i] = PasswordPolicy{
			ID:         r.ObjectID,
			Name:       r.Name,
			Precedence: r.Precedence,
			Default:    r.Default,
		}
	}
	return policies, nil
}

func (c *Client) GetPasswordPolicyByName(ctx context.Context, name string) (*PasswordPolicy, error) {
	policies, err := c.ListPasswordPolicies(ctx, nil)
	if err != nil {
		return nil, err
	}
	for _, p := range policies {
		if p.Name == name {
			return c.GetPasswordPolicy(ctx, p.ID)
		}
	}
	return nil, fmt.Errorf("password policy with name %q not found", name)
}
