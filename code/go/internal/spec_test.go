// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package internal

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/require"

	spec "github.com/elastic/package-spec/v3"
	"github.com/elastic/package-spec/v3/code/go/internal/loader"
	"github.com/elastic/package-spec/v3/code/go/internal/packages"
)

// nonPackageFolders are the folders bundled directly under spec/ that are not
// package types. They hold folder specs that are loaded explicitly, never
// through a package manifest, such as the one describing a group directory.
var nonPackageFolders = []string{"_entities"}

func TestLoadAllBundledVersions(t *testing.T) {
	versions, err := spec.VersionsInChangelog()
	require.NoError(t, err)

	for _, version := range versions {
		for _, packageType := range packages.PackageTypes() {
			testForVersionType(t, version, packageType)
		}
	}
}

// TestEveryBundledFolderSpecIsClassified fails when a folder spec is added under
// spec/ without deciding whether it is a package type. Specs are resolved by
// folder name, so a folder left out of packages.PackageTypes is not reachable
// through a manifest at all: the omission is silent either way, and this is
// where it is caught.
func TestEveryBundledFolderSpecIsClassified(t *testing.T) {
	entries, err := fs.ReadDir(spec.FS(), ".")
	require.NoError(t, err)

	packageTypes := packages.PackageTypes()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if slices.Contains(packageTypes, name) || slices.Contains(nonPackageFolders, name) {
			continue
		}
		t.Errorf("spec folder %q is neither a package type nor a declared non-package folder: "+
			"add it to packages.PackageTypes or nonPackageFolders", name)
	}
}

// TestLoadGroupFolderSpec checks the group folder spec loads, as it is not
// covered by TestLoadAllBundledVersions: a group has no format_version and is
// always validated against the latest spec version.
func TestLoadGroupFolderSpec(t *testing.T) {
	versions, err := spec.VersionsInChangelog()
	require.NoError(t, err)
	require.NotEmpty(t, versions)

	latest := slices.MaxFunc(versions, func(a, b semver.Version) int { return a.Compare(&b) })
	released, err := latest.SetPrerelease("")
	require.NoError(t, err)

	_, err = loader.LoadSpec(spec.FS(), released, packages.GroupFolderSpec)
	require.NoError(t, err)
}

func testForVersionType(t *testing.T, version semver.Version, pkgType string) {
	t.Run(version.String(), func(t *testing.T) {
		t.Run(pkgType, func(t *testing.T) {
			fs := spec.FS()
			_, err := loader.LoadSpec(fs, version, pkgType)
			require.NoError(t, err)
		})
	})
}
