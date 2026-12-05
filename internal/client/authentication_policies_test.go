// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAuthenticationPolicyConditions_UnmarshalJSON(t *testing.T) {
	trueVal, falseVal := true, false

	tests := []struct {
		name string
		json string
		want AuthenticationPolicyConditions
	}{
		{
			name: "flat fields",
			json: `{"ipAddressIn":["ipl-1"],"deviceTrusted":true}`,
			want: AuthenticationPolicyConditions{IPAddressIn: []string{"ipl-1"}, DeviceTrusted: &trueVal},
		},
		{
			name: "location in and not in",
			json: `{"locationIn":{"countries":["CA"]},"locationNotIn":{"countries":["RU"]}}`,
			want: AuthenticationPolicyConditions{GeoIPIn: []string{"CA"}, GeoIPNotIn: []string{"RU"}},
		},
		{
			name: "negated IP list and location",
			json: `{"not":{"ipAddressIn":["ipl-office"],"locationIn":{"countries":["US"]}}}`,
			want: AuthenticationPolicyConditions{IPAddressNotIn: []string{"ipl-office"}, GeoIPNotIn: []string{"US"}},
		},
		{
			name: "all of several conditions",
			json: `{"all":[{"ipAddressIn":["ipl-1"]},{"ipAddressNotIn":["ipl-2"]},{"deviceManaged":true},{"locationIn":{"countries":["CA"]}}]}`,
			want: AuthenticationPolicyConditions{
				IPAddressIn:    []string{"ipl-1"},
				IPAddressNotIn: []string{"ipl-2"},
				DeviceTrusted:  &trueVal,
				GeoIPIn:        []string{"CA"},
			},
		},
		{
			name: "any of several conditions",
			json: `{"any":[{"deviceManaged":false},"not-an-object"]}`,
			want: AuthenticationPolicyConditions{DeviceTrusted: &falseVal},
		},
		{
			name: "malformed list is ignored",
			json: `{"all":{"ipAddressIn":["ipl-1"]}}`,
			want: AuthenticationPolicyConditions{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got AuthenticationPolicyConditions
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAuthenticationPolicyConditions_UnmarshalJSON_RejectsNonObject(t *testing.T) {
	var got AuthenticationPolicyConditions
	if err := json.Unmarshal([]byte(`["not","an","object"]`), &got); err == nil {
		t.Error("expected an error for a non-object conditions value")
	}
}
