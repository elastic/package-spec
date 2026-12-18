// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package validator

import (
	"github.com/Masterminds/semver/v3"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
	"github.com/elastic/package-spec/v3/code/go/internal/packages"
)

// rootFolder is what a folder spec is applied to: the root folder of the thing
// being validated, as a filesystem whose errors can name a path the user
// recognises, together with the few properties that decide how strictly the
// spec is read. It is the counterpart of the root folder spec it is checked
// against. A package and a group directory each have one, so neither has to be
// described in terms of the other.
type rootFolder struct {
	fspath.FS

	// name of what is in the root folder. For a package it is the name in its
	// manifest, which need not match the name of the folder: a built package
	// usually sits in one named after its name and version. For a group it is
	// the name of the folder itself. Used in error messages, and for the
	// {PACKAGE_NAME} placeholder in the pattern of an item, so it must not be
	// taken from the folder for a package.
	name string

	// specVersion is the version of the spec the root folder is held to.
	specVersion *semver.Version

	// isGA reports whether what is in the root folder is generally available,
	// which decides whether it may use features still in beta.
	isGA bool

	// noHyphenInDirNames reports whether a directory in the root folder that no
	// item of the spec describes must not have a hyphen in its name, as the
	// package registry rejects those. It holds for a package. A group directory
	// never reaches the registry, and its members are held to it when they are
	// validated as packages.
	noHyphenInDirNames bool
}

// rootFolderOfPackage describes the root folder of a package.
func rootFolderOfPackage(pkg *packages.Package) rootFolder {
	return rootFolder{
		FS:                 pkg,
		name:               pkg.Name,
		specVersion:        pkg.SpecVersion,
		isGA:               pkg.IsGA(),
		noHyphenInDirNames: true,
	}
}

// rootFolderOfGroup describes the root folder of a group directory. A group is
// never published, so it is never GA: there is no release for it to be the GA
// of.
func rootFolderOfGroup(group *packages.Group) rootFolder {
	return rootFolder{
		FS:                 group,
		name:               group.Name,
		specVersion:        group.SpecVersion(),
		isGA:               false,
		noHyphenInDirNames: false,
	}
}
