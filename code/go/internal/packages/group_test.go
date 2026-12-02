// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package packages

import (
	"path/filepath"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/require"
)

// TestNewGroupDirectoryName checks that a group takes its name from the last
// element of the path it is given, whichever path names the directory. The name
// is the identifier of the group and is validated as such, so a path that is
// relative, or that does not end in the name at all, has to resolve to the same
// one. The path comes from the caller's filesystem, so on Windows it is
// separated by backslashes and splitting it with the path package would keep the
// whole path as the name.
func TestNewGroupDirectoryName(t *testing.T) {
	groupRootPath := filepath.Join("..", "..", "..", "..", "test", "groups", "good_group")
	absoluteGroupRootPath, err := filepath.Abs(groupRootPath)
	require.NoError(t, err)

	tests := map[string]struct {
		groupRootPath string
		// workingDirectory is where the test runs, for paths that only name the
		// group directory from somewhere else.
		workingDirectory string
		// expectedPath is what Path reports, when it is not the path as given.
		expectedPath string
	}{
		"relative": {groupRootPath: groupRootPath},
		"absolute": {groupRootPath: absoluteGroupRootPath},
		"trailing_separator": {
			groupRootPath: absoluteGroupRootPath + string(filepath.Separator),
			expectedPath:  absoluteGroupRootPath,
		},
		// A caller validating the group directory it is sitting in.
		"current_directory": {groupRootPath: ".", workingDirectory: absoluteGroupRootPath},
		"parent_of_member":  {groupRootPath: filepath.Join(absoluteGroupRootPath, "nginx", "..")},
	}

	for title, testCase := range tests {
		t.Run(title, func(t *testing.T) {
			if testCase.workingDirectory != "" {
				t.Chdir(testCase.workingDirectory)
			}

			group, err := NewGroupDirectory(testCase.groupRootPath, *semver.MustParse("1.0.0"))
			require.NoError(t, err)
			require.Equal(t, "good_group", group.Name)
			require.Equal(t, GroupType, group.Type)
			// The path is kept as it was given, so errors point at what the
			// caller asked for.
			expectedPath := testCase.expectedPath
			if expectedPath == "" {
				expectedPath = testCase.groupRootPath
			}
			require.Equal(t, expectedPath, group.Path())
		})
	}
}
