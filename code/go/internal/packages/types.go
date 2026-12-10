// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package packages

import "slices"

// packageTypes are the types a package may declare in the type field of its
// manifest.
//
// A package is validated against the folder spec named after its type, so
// without this list the set of package types would be whatever folders happen
// to be bundled under spec/: adding a folder spec there would be enough to make
// it loadable through a manifest. The spec filesystem is embedded at build time
// and cannot be replaced, so this list can be stated here in full. A folder spec
// that is not a package type, such as the one describing a group directory, is
// loaded explicitly by the entrypoint that knows about it.
var packageTypes = []string{"content", "input", "integration"}

// PackageTypes returns the types a package may declare in the type field of its
// manifest.
func PackageTypes() []string {
	return slices.Clone(packageTypes)
}

// IsPackageType reports whether name is a package type, and so names a folder
// spec that a package manifest may ask for.
func IsPackageType(name string) bool {
	return slices.Contains(packageTypes, name)
}
