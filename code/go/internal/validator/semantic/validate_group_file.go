// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package semantic

import (
	"errors"
	"io/fs"

	"gopkg.in/yaml.v3"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
	"github.com/elastic/package-spec/v3/code/go/pkg/specerrors"
)

// groupDefinitionFile is the group definition copied into each member package.
const groupDefinitionFile = "group.yml"

type groupMembershipManifest struct {
	Group string `yaml:"group"`
}

// ValidateGroupFileRequiresGroupField errors when a built package carries a
// group.yml but its manifest does not declare the group it belongs to.
//
// Both are written by the same build step: elastic-package copies group.yml and
// its icon out of the parent group directory and sets group to the name of that
// directory. A package carrying the file without the field means only half of
// that step ran, and since packages are grouped by the manifest field, the
// copied definition would never be used.
//
// The reverse is allowed on purpose: a package may declare a group without
// carrying a group.yml. That is how packages outside a group directory join a
// group today, and those definitions come from elsewhere.
func ValidateGroupFileRequiresGroupField(fsys fspath.FS) specerrors.ValidationErrors {
	if _, err := fs.Stat(fsys, groupDefinitionFile); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("file \"%s\" is invalid: failed to read file: %w", fsys.Path(groupDefinitionFile), err),
		}
	}

	const manifestRelPath = "manifest.yml"
	data, err := fs.ReadFile(fsys, manifestRelPath)
	if err != nil {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("file \"%s\" is invalid: failed to read manifest: %w", fsys.Path(manifestRelPath), err),
		}
	}

	var manifest groupMembershipManifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf(
				"file \"%s\" is invalid: failed to parse manifest: %w", fsys.Path(manifestRelPath), err),
		}
	}

	if manifest.Group == "" {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf(
				"file \"%s\" is invalid: package contains a \"%s\" file but does not define the group it belongs to in the manifest",
				fsys.Path(manifestRelPath), groupDefinitionFile),
		}
	}

	return nil
}

type groupDefinition struct {
	Icons []struct {
		Src string `yaml:"src"`
	} `yaml:"icons"`
}

// ValidateUniqueGroupIcons errors when group.yml lists the same icon src more
// than once.
//
// elastic-package copies group.yml and each of its icons into every member
// package at build time, and refuses to overwrite a file it has already
// written, so the second entry for a src fails the build of each member. The
// items do not have to be identical for that to happen, only their src, which
// is why this is checked here and not with uniqueItems in the schema.
//
// It applies to a group directory and to a built package alike, as both carry
// group.yml at their root. Packages without the file are not touched.
func ValidateUniqueGroupIcons(fsys fspath.FS) specerrors.ValidationErrors {
	data, err := fs.ReadFile(fsys, groupDefinitionFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("file \"%s\" is invalid: failed to read file: %w", fsys.Path(groupDefinitionFile), err),
		}
	}

	// A file that does not parse, or whose icons are not a list of objects, is
	// already reported by the schema validation of group.yml.
	var group groupDefinition
	if err := yaml.Unmarshal(data, &group); err != nil {
		return nil
	}

	var errs specerrors.ValidationErrors
	seen := make(map[string]int, len(group.Icons))
	for _, icon := range group.Icons {
		// A missing src is reported by the schema.
		if icon.Src == "" {
			continue
		}
		seen[icon.Src]++
		// Reported once per src, however many times it is repeated.
		if seen[icon.Src] == 2 {
			errs = append(errs, specerrors.NewStructuredErrorf(
				"file \"%s\" is invalid: icon src \"%s\" is listed more than once",
				fsys.Path(groupDefinitionFile), icon.Src))
		}
	}

	return errs
}
