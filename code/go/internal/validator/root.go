// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package validator

import (
	"github.com/Masterminds/semver/v3"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
)

// root is what a folder spec is applied to: the root folder of the thing being
// validated, as a filesystem whose errors can name a path the user recognises,
// together with the few properties that decide how strictly the spec is read.
// A package and a group directory each implement it, so neither has to be
// described in terms of the other.
type root interface {
	fspath.FS

	// Name of the root folder, for error messages and for the {PACKAGE_NAME}
	// placeholder in the pattern of an item.
	Name() string

	// SpecVersion is the version of the spec the root folder is held to.
	SpecVersion() *semver.Version

	// IsGA reports whether what is in the root folder is generally available,
	// which decides whether it may use features still in beta.
	IsGA() bool
}
