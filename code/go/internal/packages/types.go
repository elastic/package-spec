// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package packages

import (
	"io/fs"
	"slices"
	"strings"
	"sync"

	spec "github.com/elastic/package-spec/v3"
)

// packageTypes are the types a package may declare in the type field of its
// manifest. A package is validated against the folder spec named after its
// type, so the package types are the folder specs bundled directly under spec/.
//
// A folder whose name begins with an underscore holds specs that are not
// package types, as the one describing a group directory does. They are loaded
// explicitly by the entrypoint that knows about them, never through a manifest,
// and the underscore keeps them out of this list: it is the same mark the _dev
// folders carry for contents that are not part of a package.
//
// The spec filesystem is embedded at build time, so this is read once.
var packageTypes = sync.OnceValue(readPackageTypes)

func readPackageTypes() []string {
	entries, err := fs.ReadDir(spec.FS(), ".")
	if err != nil {
		// The filesystem is compiled in, so it is readable or the binary is not
		// usable at all. spec.FS panics for the same reason.
		panic(err)
	}

	var types []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
			continue
		}
		types = append(types, entry.Name())
	}
	return types
}

// PackageTypes returns the types a package may declare in the type field of its
// manifest.
func PackageTypes() []string {
	return slices.Clone(packageTypes())
}

// IsPackageType reports whether name is a package type, and so names a folder
// spec that a package manifest may ask for.
func IsPackageType(name string) bool {
	return slices.Contains(packageTypes(), name)
}
