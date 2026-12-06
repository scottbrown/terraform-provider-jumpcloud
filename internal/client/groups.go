// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

// MemberQuery is the dynamic membership query of a user group or system
// group. Filters and SearchFilters hold stringified JSON that the API
// validates.
type MemberQuery struct {
	QueryType     string   `json:"queryType,omitempty"`
	Filters       []string `json:"filters,omitempty"`
	SearchFilters string   `json:"searchFilters,omitempty"`
}

// GraphObject identifies an object in the JumpCloud graph, for example a
// member that is exempt from a dynamic group query.
type GraphObject struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}
