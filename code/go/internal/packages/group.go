// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package packages

import (
	"fmt"
	"path/filepath"

	"github.com/Masterminds/semver/v3"

	"github.com/elastic/package-spec/v3/code/go/internal/linkedfiles"
)

// GroupType is the name of the folder spec describing a group directory. It is
// not a package type: a group is never built, published or installed.
const GroupType = "_entities/group"

// NewGroupDirectory creates a Package representing the group directory at the
// given path.
//
// A group directory has no manifest, so it has no name, version or
// format_version of its own: it takes its name from the folder, the spec version
// it is validated against, and a version below 1.0.0 so that it is never GA.
func NewGroupDirectory(groupRootPath string, specVersion semver.Version) (*Package, error) {
	fsys, err := openRootFolder(groupRootPath, "group")
	if err != nil {
		return nil, err
	}

	// The name is the last element of the path, so the path is resolved first:
	// "." and "nginx/.." name a directory without naming it. The path comes from
	// the caller's filesystem, so it is split with filepath: on Windows it is
	// separated by backslashes, which path.Base would take for part of the name.
	absoluteGroupRootPath, err := filepath.Abs(groupRootPath)
	if err != nil {
		return nil, fmt.Errorf("could not resolve group path \"%s\": %w", groupRootPath, err)
	}

	return &Package{
		Name:        filepath.Base(absoluteGroupRootPath),
		Type:        GroupType,
		Version:     semver.MustParse("0.0.0"),
		SpecVersion: &specVersion,
		// Nothing in a group directory may be a link: the group folder spec sets
		// allowLink on no item, and a group is never built, so there is no build
		// step to resolve one. Block them here, as the other entrypoints do, so a
		// .link file is not read as the file it stands in for.
		fs: linkedfiles.NewBlockFS(fsys),

		location: groupRootPath,
	}, nil
}
