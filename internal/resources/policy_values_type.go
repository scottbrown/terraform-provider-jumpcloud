// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ basetypes.StringTypable                    = PolicyValuesType{}
	_ basetypes.StringValuableWithSemanticEquals = PolicyValuesValue{}
)

// PolicyValuesType is the type of a policy's JSON-encoded values. Two values
// are semantically equal when they hold the same settings, even when
// JumpCloud has rewritten them. See PolicyValuesValue.StringSemanticEquals.
type PolicyValuesType struct {
	basetypes.StringType
}

func (t PolicyValuesType) String() string {
	return "resources.PolicyValuesType"
}

func (t PolicyValuesType) ValueType(context.Context) attr.Value {
	return PolicyValuesValue{}
}

func (t PolicyValuesType) Equal(o attr.Type) bool {
	other, ok := o.(PolicyValuesType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t PolicyValuesType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return PolicyValuesValue{StringValue: in}, nil
}

func (t PolicyValuesType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}
	return PolicyValuesValue{StringValue: stringValue}, nil
}

// PolicyValuesValue is a policy's JSON-encoded values.
type PolicyValuesValue struct {
	basetypes.StringValue
}

func NewPolicyValuesNull() PolicyValuesValue {
	return PolicyValuesValue{StringValue: basetypes.NewStringNull()}
}

func NewPolicyValuesValue(value string) PolicyValuesValue {
	return PolicyValuesValue{StringValue: basetypes.NewStringValue(value)}
}

func (v PolicyValuesValue) Type(context.Context) attr.Type {
	return PolicyValuesType{}
}

func (v PolicyValuesValue) Equal(o attr.Value) bool {
	other, ok := o.(PolicyValuesValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals reports whether two values hold the same settings.
// The framework calls it with the value JumpCloud returned and keeps the
// configured value in state when the two are equal.
//
// JSON is compared by content. A string that is a base64-encoded XML property
// list, as the payload of a custom MDM policy is, is compared as a property
// list: JumpCloud stores it on one line, so the bytes it returns differ from
// the bytes it was sent. The PayloadIdentifier of the profile itself is left
// out of the comparison, because JumpCloud replaces it with
// com.jumpcloud.mdm.custom-policy.<PayloadUUID>.
func (v PolicyValuesValue) StringSemanticEquals(ctx context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	newValue, diags := newValuable.ToStringValue(ctx)
	if diags.HasError() {
		return false, diags
	}
	a, err := canonicalPolicyValues(v.ValueString())
	if err != nil {
		return false, diags
	}
	b, err := canonicalPolicyValues(newValue.ValueString())
	if err != nil {
		return false, diags
	}
	return reflect.DeepEqual(a, b), diags
}

// plistPayload is a property list found in a policy value, parsed so that two
// payloads with the same settings compare equal.
type plistPayload struct {
	root any
}

// plistScalar is a property list value other than a dict or an array.
type plistScalar struct {
	kind string
	text string
}

func canonicalPolicyValues(s string) (any, error) {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return nil, err
	}
	return canonicalPolicyValue(v), nil
}

func canonicalPolicyValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = canonicalPolicyValue(e)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = canonicalPolicyValue(e)
		}
		return out
	case string:
		if p, ok := decodePlistPayload(v); ok {
			return p
		}
	}
	return v
}

func decodePlistPayload(s string) (plistPayload, bool) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil || !bytes.Contains(raw, []byte("<plist")) {
		return plistPayload{}, false
	}
	root, err := parsePlist(raw)
	if err != nil {
		return plistPayload{}, false
	}
	if profile, ok := root.(map[string]any); ok {
		delete(profile, "PayloadIdentifier")
	}
	return plistPayload{root: root}, true
}

// parsePlist reads an XML property list into maps (dict), slices (array) and
// plistScalar values.
func parsePlist(data []byte) (any, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	root, err := nextPlistElement(dec)
	if err != nil {
		return nil, err
	}
	if root == nil || root.Name.Local != "plist" {
		return nil, fmt.Errorf("not a property list")
	}
	start, err := nextPlistElement(dec)
	if err != nil {
		return nil, err
	}
	if start == nil {
		return nil, fmt.Errorf("empty property list")
	}
	return parsePlistValue(dec, *start)
}

// nextPlistElement returns the next start element, or nil at the end of the
// enclosing element or of the document. Anything else between elements must
// be white space, a comment, a processing instruction or a directive.
func nextPlistElement(dec *xml.Decoder) (*xml.StartElement, error) {
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return &t, nil
		case xml.EndElement:
			return nil, nil
		case xml.CharData:
			if len(bytes.TrimSpace(t)) > 0 {
				return nil, fmt.Errorf("unexpected text %q", string(t))
			}
		}
	}
}

func parsePlistValue(dec *xml.Decoder, start xml.StartElement) (any, error) {
	switch kind := start.Name.Local; kind {
	case "dict":
		out := map[string]any{}
		for {
			key, err := nextPlistElement(dec)
			if err != nil {
				return nil, err
			}
			if key == nil {
				return out, nil
			}
			if key.Name.Local != "key" {
				return nil, fmt.Errorf("expected key, found %s", key.Name.Local)
			}
			name, err := plistText(dec)
			if err != nil {
				return nil, err
			}
			value, err := nextPlistElement(dec)
			if err != nil {
				return nil, err
			}
			if value == nil {
				return nil, fmt.Errorf("key %q has no value", name)
			}
			if out[name], err = parsePlistValue(dec, *value); err != nil {
				return nil, err
			}
		}
	case "array":
		out := []any{}
		for {
			item, err := nextPlistElement(dec)
			if err != nil {
				return nil, err
			}
			if item == nil {
				return out, nil
			}
			value, err := parsePlistValue(dec, *item)
			if err != nil {
				return nil, err
			}
			out = append(out, value)
		}
	case "string", "integer", "real", "date", "data", "true", "false":
		text, err := plistText(dec)
		if err != nil {
			return nil, err
		}
		switch kind {
		case "string":
		case "data":
			text = strings.Join(strings.Fields(text), "")
		default:
			text = strings.TrimSpace(text)
		}
		return plistScalar{kind: kind, text: text}, nil
	default:
		return nil, fmt.Errorf("unexpected element %s", kind)
	}
}

// plistText reads the text of the current element up to its end tag.
func plistText(dec *xml.Decoder) (string, error) {
	var sb strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			sb.Write(t)
		case xml.EndElement:
			return sb.String(), nil
		case xml.StartElement:
			return "", fmt.Errorf("unexpected element %s", t.Name.Local)
		}
	}
}
