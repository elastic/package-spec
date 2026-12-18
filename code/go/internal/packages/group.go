// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package packages

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"

	"github.com/Masterminds/semver/v3"

	"github.com/elastic/package-spec/v3/code/go/internal/linkedfiles"
)

// GroupFolderSpec is the path, within spec/, of the folder spec describing a
// group directory. A group is not a package type: it is never built, published
// or installed. What keeps a manifest from naming this spec is the list in
// PackageTypes; the underscore folder only keeps it apart from the folders named
// after package types, which a reader of spec/ would otherwise take it for.
const GroupFolderSpec = "_entities/group"

// Group is a group directory: the shared definition of a group of packages, as
// it is laid out in source. It is not a package, so it has no manifest, and no
// version or format_version of its own.
type Group struct {
	// Name is the identifier of the group, which is the name of the directory.
	Name string

	fs          fs.FS
	location    string
	specVersion semver.Version
}

// NewGroupDirectory creates a Group representing the group directory at the
// given path, to be validated against the given version of the spec.
func NewGroupDirectory(groupRootPath string, specVersion semver.Version) (*Group, error) {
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

	return &Group{
		Name: filepath.Base(absoluteGroupRootPath),
		// Nothing in a group directory may be a link: the group folder spec sets
		// allowLink on no item, and a group is never built, so there is no build
		// step to resolve one. Block them here, as the other entrypoints do, so a
		// .link file is not read as the file it stands in for.
		fs:          linkedfiles.NewBlockFS(fsys),
		location:    groupRootPath,
		specVersion: specVersion,
	}, nil
}

// Open opens a file in the group directory.
func (g *Group) Open(name string) (fs.File, error) {
	return g.fs.Open(name)
}

// Path returns a path meaningful for the user.
func (g *Group) Path(names ...string) string {
	return path.Join(append([]string{g.location}, names...)...)
}

// SpecVersion returns the version of the spec the group is validated against. A
// group directory has no format_version of its own, so it is the version the
// caller asked for.
func (g *Group) SpecVersion() *semver.Version {
	return &g.specVersion
}
