// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package validator

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestValidateGroupDirectory covers the group folder spec: the group.yml file, the
// img folder, and how far member packages are checked.
func TestValidateGroupDirectory(t *testing.T) {
	basePath := filepath.Join("..", "..", "..", "..", "test", "groups")
	tests := map[string]struct {
		expectedErrContains []string
	}{
		// A group with one member of each type that can belong to a group.
		"good_group": {},
		// A member's own contents are not the group's to check. Validating a
		// member in full means validating it as a package, which applies the
		// package rules to it there, such as the one against a hyphen in the name
		// of a directory.
		"good_group_member_contents": {},
		"bad_group_missing_group_file": {
			expectedErrContains: []string{"expecting to find [group.yml] file in folder"},
		},
		"bad_group_img": {
			expectedErrContains: []string{
				"item [notes.txt] is not allowed in folder",
				// Images have to sit directly in img, as they are copied from there
				// into each member package at build time.
				"item [screenshots] is not allowed in folder",
			},
		},
		"bad_group_member": {
			expectedErrContains: []string{
				// A directory that is not a package at all.
				"expecting to find [manifest.yml] file in folder",
				// A package of a type that cannot belong to a group.
				`field type: type must be one of the following: "integration", "input", "content"`,
			},
		},
		// The group.yml in the group directory is validated against the same schema
		// as the copy that lands in each built package.
		"bad_group_file": {
			expectedErrContains: []string{
				"field (root): title is required",
				"field (root): Additional property unknown_key is not allowed",
				"field icons.0.src: relative path is invalid",
				`field icons.0.src: Does not match pattern '^/img/[^/]+\.(png|svg|jpg|jpeg)$'`,
				"field icons.1: src is required",
				// Right shape and right folder, but the file is not there.
				"field icons.2.src: relative path is invalid",
			},
		},
		// Each icon is copied into every member package at build time, so a src
		// listed twice would be copied twice. The two items differ in title, so
		// this is checked by a semantic rule, not by the schema.
		"bad_group_duplicate_icon": {
			expectedErrContains: []string{`icon src "/img/logo_group.svg" is listed more than once`},
		},
		"bad_group_extra_content": {
			expectedErrContains: []string{"item [README.md] is not allowed in folder"},
		},
		// No item in the group folder spec allows a link, and a group is never
		// built, so nothing would resolve one. A .link file cannot stand in for a
		// file the spec requires.
		"bad_group_link": {
			expectedErrContains: []string{
				// Required by name, so each is turned down on being read. The paths are
				// left out of the match: they are separated by backslashes on Windows.
				`group.yml.link" is invalid: linked files are not supported in this filesystem`,
				`manifest.yml.link" is invalid: linked files are not supported in this filesystem`,
				// Matched by pattern, so it is turned down on its name.
				"item [logo_group.svg] is a link but is not allowed",
			},
		},
		// The directory name is the identifier of the group, written into the group
		// field of every member package at build time.
		"bad-group-name": {
			expectedErrContains: []string{
				"the name of a group directory is the identifier of the group, so it must match the pattern '^[a-z0-9_]+$'",
			},
		},
		// Paths rejected before any spec is loaded.
		"does_not_exist": {
			expectedErrContains: []string{"no group found at path"},
		},
		filepath.Join("good_group", "group.yml"): {
			expectedErrContains: []string{"no group folder found at path"},
		},
	}

	for groupName, testCase := range tests {
		t.Run(groupName, func(t *testing.T) {
			t.Parallel()
			err := ValidateGroupDirectory(filepath.Join(basePath, groupName))
			if len(testCase.expectedErrContains) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, expectedError := range testCase.expectedErrContains {
				require.ErrorContains(t, err, expectedError)
			}
		})
	}
}

// TestPackageTypeNotSupported checks that a package is only validated against
// the folder spec of a declared package type. The spec is looked up by folder
// name, so without that list any folder spec bundled under spec/ would be
// reachable from a manifest, the one describing a group directory among them.
func TestPackageTypeNotSupported(t *testing.T) {
	tests := map[string]string{
		// A folder spec that is bundled, but is not a package type.
		"bad_group_folder_spec_package_type": `package type "_entities/group" not supported`,
		// A group is not a package type under its plain name either.
		"bad_group_package_type": `package type "group" not supported`,
		// A type with no folder spec at all. It is turned down by the same check,
		// rather than by the spec file not being found.
		"bad_unknown_package_type": `package type "foobar" not supported`,
	}

	for packageName, expectedErr := range tests {
		t.Run(packageName, func(t *testing.T) {
			packagePath := filepath.Join("..", "..", "..", "..", "test", "packages", packageName)
			for _, mode := range []Mode{BuildMode, SourceMode, LegacyMode} {
				t.Run(string(mode), func(t *testing.T) {
					t.Parallel()
					v, err := New(mode)
					require.NoError(t, err)
					err = v.ValidateFromPath(packagePath)
					require.ErrorContains(t, err, expectedErr)
					// The type is turned down before any folder spec is looked
					// up, so the error is not about the spec file being missing.
					require.NotContains(t, err.Error(), "could not read root folder spec file")
				})
			}
		})
	}
}
