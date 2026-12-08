// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package datasources

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

// memberQueryValue returns the JSON encoding of a group member query, or null
// when the group has no query.
func memberQueryValue(mq *client.MemberQuery) types.String {
	if mq == nil || (len(mq.Filters) == 0 && mq.SearchFilters == "") {
		return types.StringNull()
	}
	b, err := json.Marshal(mq)
	if err != nil {
		return types.StringNull()
	}
	return types.StringValue(string(b))
}
