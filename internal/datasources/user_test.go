// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package datasources

import (
	"testing"

	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

func TestUserDataSource_LookupByEmail(t *testing.T) {
	fake := fakejc.New(t)
	ds := newConfiguredDataSource(t, NewUserDataSource(), fake)
	id := fake.Seed("/systemusers", fakejc.Item{"username": "jdoe", "email": "jdoe@example.com", "unix_uid": 5001})
	fake.Seed("/systemusers", fakejc.Item{"username": "jdoe2", "email": "jdoe@example.com.au"})

	// The match ignores case, and the configured spelling is kept.
	state, diags := readDataSource(t, ds, map[string]string{"email": "JDoe@Example.com"})
	requireNoDiags(t, diags)
	assertAttrs(t, state, map[string]string{"id": id, "username": "jdoe", "email": "JDoe@Example.com"})

	_, diags = readDataSource(t, ds, map[string]string{"email": "nobody@example.com"})
	requireErrorDiag(t, diags)

	_, diags = readDataSource(t, ds, map[string]string{"username": "jdoe", "email": "jdoe@example.com"})
	requireErrorDiag(t, diags)
}

func TestUserDataSource_DuplicateUsername(t *testing.T) {
	fake := fakejc.New(t)
	ds := newConfiguredDataSource(t, NewUserDataSource(), fake)
	fake.Seed("/systemusers", fakejc.Item{"username": "jdoe", "email": "a@example.com"})
	fake.Seed("/systemusers", fakejc.Item{"username": "JDOE", "email": "b@example.com"})

	_, diags := readDataSource(t, ds, map[string]string{"username": "jdoe"})
	requireErrorDiag(t, diags)
}
