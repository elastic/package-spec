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
// element of the path it is given. The path comes from the caller's filesystem,
// so on Windows it is separated by backslashes and splitting it with the path
// package would keep the whole path as the name.
func TestNewGroupDirectoryName(t *testing.T) {
	groupRootPath := filepath.Join("..", "..", "..", "..", "test", "groups", "good_group")

	group, err := NewGroupDirectory(groupRootPath, *semver.MustParse("1.0.0"))
	require.NoError(t, err)
	require.Equal(t, "good_group", group.Name)
	require.Equal(t, GroupType, group.Type)
	require.Equal(t, groupRootPath, group.Path())
}
