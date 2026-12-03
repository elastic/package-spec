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

// nonPackageFolderSpecs are the folders bundled under spec/ that do not describe
// a package type. They hold specs loaded explicitly, never through a package
// manifest, so they are not named by the type field of one.
var nonPackageFolderSpecs = []string{"_entities"}

// TestPackageTypesDoNotReachNonPackageFolders checks that the folders holding
// specs which are not package types can never be named by a package manifest.
// A folder spec is looked up by joining the type onto the spec path, so a
// package type sharing a name with one of these folders would reach into it.
func TestPackageTypesDoNotReachNonPackageFolders(t *testing.T) {
	for _, folder := range nonPackageFolderSpecs {
		require.NotContains(t, packages.PackageTypes(), folder,
			"%q holds folder specs that are not package types, so it cannot be one itself", folder)

		// Nothing is reachable by naming the folder on its own either: it holds
		// specs, it is not one.
		_, err := loader.LoadSpec(spec.FS(), latestReleasedVersion(t), folder)
		require.Error(t, err, "%q must not load as a folder spec", folder)
	}
}

// latestReleasedVersion is the most recent version in the changelog, with any
// prerelease tag stripped.
func latestReleasedVersion(t *testing.T) semver.Version {
	t.Helper()
	versions, err := spec.VersionsInChangelog()
	require.NoError(t, err)
	require.NotEmpty(t, versions)

	latest := slices.MaxFunc(versions, func(a, b semver.Version) int { return a.Compare(&b) })
	released, err := latest.SetPrerelease("")
	require.NoError(t, err)
	return released
}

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
		if slices.Contains(packageTypes, name) || slices.Contains(nonPackageFolderSpecs, name) {
			continue
		}
		t.Errorf("spec folder %q is neither a package type nor a declared non-package folder spec: "+
			"add it to packages.PackageTypes or nonPackageFolderSpecs", name)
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

	_, err = loader.LoadSpec(spec.FS(), released, packages.GroupType)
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
