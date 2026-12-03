// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package validator

import (
	"github.com/Masterminds/semver/v3"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
	"github.com/elastic/package-spec/v3/code/go/internal/packages"
)

// root is what a folder spec is applied to: the root folder of the thing being
// validated, as a filesystem whose errors can name a path the user recognises,
// together with the few properties that decide how strictly the spec is read.
// A package and a group directory are both roots, so neither has to be
// described in terms of the other.
type root struct {
	fspath.FS

	// name of the root folder, for error messages and for the {PACKAGE_NAME}
	// placeholder in the pattern of an item.
	name string

	// specVersion is the version of the spec the root folder is held to.
	specVersion *semver.Version

	// isGA reports whether what is in the root folder is generally available,
	// which decides whether it may use features still in beta.
	isGA bool
}

// rootOfPackage describes the root folder of a package.
func rootOfPackage(pkg *packages.Package) root {
	return root{
		FS:          pkg,
		name:        pkg.Name,
		specVersion: pkg.SpecVersion,
		isGA:        pkg.IsGA(),
	}
}

// rootOfGroup describes the root folder of a group directory. A group is never
// published, so it is never GA: there is no release for it to be the GA of.
func rootOfGroup(group *packages.Group) root {
	return root{
		FS:          group,
		name:        group.Name,
		specVersion: group.SpecVersion(),
		isGA:        false,
	}
}
