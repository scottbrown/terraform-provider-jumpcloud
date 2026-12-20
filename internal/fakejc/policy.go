// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package fakejc

import (
	"encoding/base64"
	"regexp"
	"strings"
)

var (
	plistGap        = regexp.MustCompile(`>\s+<`)
	plistIdentifier = regexp.MustCompile(`<key>PayloadIdentifier</key><string>[^<]*</string>`)
	plistUUID       = regexp.MustCompile(`<key>PayloadUUID</key><string>([^<]*)</string>`)
)

// encodePolicy returns a policy the way JumpCloud does. JumpCloud does not
// store a custom MDM payload as sent: it puts the property list on one line
// and sets the profile's own PayloadIdentifier to
// com.jumpcloud.mdm.custom-policy.<PayloadUUID>.
func encodePolicy(item Item) Item {
	values, ok := item["values"].([]any)
	if !ok {
		return item
	}
	out := copyItem(item)
	rewritten := make([]any, len(values))
	for i, v := range values {
		rewritten[i] = v
		field, ok := v.(map[string]any)
		if !ok || field["configFieldName"] != "payload" {
			continue
		}
		encoded, ok := field["value"].(string)
		if !ok {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || !strings.Contains(string(raw), "<plist") {
			continue
		}
		f := make(map[string]any, len(field))
		for k, fv := range field {
			f[k] = fv
		}
		f["value"] = base64.StdEncoding.EncodeToString([]byte(storedPayload(string(raw))))
		rewritten[i] = f
	}
	out["values"] = rewritten
	return out
}

// storedPayload rewrites a property list into the form JumpCloud stores. The
// profile's own identifier and UUID are the last in the document, after the
// PayloadContent array.
func storedPayload(plist string) string {
	plist = plistGap.ReplaceAllString(strings.TrimSpace(plist), "><") + "\n"
	uuids := plistUUID.FindAllStringSubmatch(plist, -1)
	ids := plistIdentifier.FindAllStringIndex(plist, -1)
	if len(uuids) == 0 || len(ids) == 0 {
		return plist
	}
	last := ids[len(ids)-1]
	id := "<key>PayloadIdentifier</key><string>com.jumpcloud.mdm.custom-policy." + uuids[len(uuids)-1][1] + "</string>"
	return plist[:last[0]] + id + plist[last[1]:]
}
