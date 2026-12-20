// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

const testPlistIndented = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<dict>
			<key>PayloadIdentifier</key>
			<string>com.example.settings</string>
			<key>allowedHosts</key>
			<array>
				<string>a.example.com</string>
				<string>b &amp; c</string>
			</array>
			<key>enabled</key>
			<true/>
			<key>limit</key>
			<integer>5</integer>
		</dict>
	</array>
	<key>PayloadIdentifier</key>
	<string>com.example</string>
	<key>PayloadUUID</key>
	<string>29414976-901A-5735-8E4A-25B158261AAA</string>
</dict>
</plist>
`

// testPlistStored is testPlistIndented in the form JumpCloud returns it.
const testPlistStored = `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict><key>PayloadContent</key><array><dict><key>PayloadIdentifier</key><string>com.example.settings</string><key>allowedHosts</key><array><string>a.example.com</string><string>b &#38; c</string></array><key>enabled</key><true/><key>limit</key><integer>5</integer></dict></array><key>PayloadIdentifier</key><string>com.jumpcloud.mdm.custom-policy.29414976-901A-5735-8E4A-25B158261AAA</string><key>PayloadUUID</key><string>29414976-901A-5735-8E4A-25B158261AAA</string></dict></plist>
`

func testPayloadValues(t *testing.T, plist string) string {
	t.Helper()
	out, err := json.Marshal([]map[string]any{{
		"configFieldID":   "5f21c4d3b544067fd53ba0b0",
		"configFieldName": "payload",
		"sensitive":       false,
		"value":           base64.StdEncoding.EncodeToString([]byte(plist)),
	}})
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestPolicyValuesValue_StringSemanticEquals(t *testing.T) {
	change := func(from, to string) string {
		t.Helper()
		if !strings.Contains(testPlistStored, from) {
			t.Fatalf("fixture does not contain %q", from)
		}
		return strings.Replace(testPlistStored, from, to, 1)
	}

	tests := []struct {
		name   string
		a, b   string
		expect bool
	}{
		{
			name:   "payload stored on one line with JumpCloud's identifier",
			a:      testPayloadValues(t, testPlistIndented),
			b:      testPayloadValues(t, testPlistStored),
			expect: true,
		},
		{
			name:   "setting changed",
			a:      testPayloadValues(t, testPlistIndented),
			b:      testPayloadValues(t, change("<true/>", "<false/>")),
			expect: false,
		},
		{
			name:   "setting type changed",
			a:      testPayloadValues(t, testPlistIndented),
			b:      testPayloadValues(t, change("<integer>5</integer>", "<string>5</string>")),
			expect: false,
		},
		{
			name:   "white space in a string changed",
			a:      testPayloadValues(t, testPlistIndented),
			b:      testPayloadValues(t, change("<string>a.example.com</string>", "<string> a.example.com</string>")),
			expect: false,
		},
		{
			name:   "array order changed",
			a:      testPayloadValues(t, testPlistIndented),
			b:      testPayloadValues(t, change("<string>a.example.com</string><string>b &#38; c</string>", "<string>b &#38; c</string><string>a.example.com</string>")),
			expect: false,
		},
		{
			name:   "identifier of an inner payload changed",
			a:      testPayloadValues(t, testPlistIndented),
			b:      testPayloadValues(t, change("com.example.settings", "com.example.other")),
			expect: false,
		},
		{
			name:   "JSON key order and spacing",
			a:      `[{"configFieldName":"setting","value":true}]`,
			b:      `[ { "value": true, "configFieldName": "setting" } ]`,
			expect: true,
		},
		{
			name:   "JSON value changed",
			a:      `[{"configFieldName":"setting","value":true}]`,
			b:      `[{"configFieldName":"setting","value":false}]`,
			expect: false,
		},
		{
			name:   "string that is not a property list",
			a:      `[{"configFieldName":"payload","value":"ZGF0YQ=="}]`,
			b:      `[{"configFieldName":"payload","value":"ZGF0YQo="}]`,
			expect: false,
		},
		{
			name:   "malformed property list is compared as a string",
			a:      testPayloadValues(t, "<plist><dict><key>a</key></dict></plist>"),
			b:      testPayloadValues(t, "<plist><dict> <key>a</key></dict></plist>"),
			expect: false,
		},
		{
			name:   "not JSON",
			a:      `not json`,
			b:      `not json `,
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, pair := range [][2]string{{tt.a, tt.b}, {tt.b, tt.a}} {
				got, diags := NewPolicyValuesValue(pair[0]).StringSemanticEquals(context.Background(), NewPolicyValuesValue(pair[1]))
				if diags.HasError() {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				if got != tt.expect {
					t.Errorf("expected %t, got %t", tt.expect, got)
				}
			}
		})
	}
}
