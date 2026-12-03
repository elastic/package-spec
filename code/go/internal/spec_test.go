// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package internal

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/require"

	spec "github.com/elastic/package-spec/v3"
	"github.com/elastic/package-spec/v3/code/go/internal/loader"
	"github.com/elastic/package-spec/v3/code/go/internal/packages"
)

// nonPackageFolderSpecs are the folder specs bundled under spec/ that are not
// package types. They sit inside a folder whose name begins with an underscore,
// which is what keeps them out of the package types, and are loaded by name by
// the entrypoint that knows about them rather than through a manifest. They are
// read rather than listed, so a new one is covered here without being added
// anywhere.
func nonPackageFolderSpecs(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(spec.FS(), ".")
	require.NoError(t, err)

	var specs []string
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "_") {
			continue
		}

		// The underscore folder holds the specs, it is not one itself, so the
		// specs are the folders inside it.
		held, err := fs.ReadDir(spec.FS(), entry.Name())
		require.NoError(t, err)
		for _, h := range held {
			if h.IsDir() {
				specs = append(specs, path.Join(entry.Name(), h.Name()))
			}
		}
	}
	return specs
}

// TestPackageTypesDoNotReachNonPackageFolders checks that a folder spec which is
// not a package type cannot be named by a package manifest, while still loading
// for the entrypoint that asks for it by name.
func TestPackageTypesDoNotReachNonPackageFolders(t *testing.T) {
	folders := nonPackageFolderSpecs(t)
	require.NotEmpty(t, folders,
		"the group folder spec is expected to sit in an underscore folder, so at least one is expected")

	for _, folder := range folders {
		require.False(t, packages.IsPackageType(folder),
			"%q is a folder spec that is not a package type, so no manifest may name it", folder)

		// It does load, by the entrypoint that knows about it: what must not
		// happen is a manifest reaching it.
		_, err := loader.LoadSpec(spec.FS(), latestReleasedVersion(t), folder)
		require.NoError(t, err, "%q must still load when asked for explicitly", folder)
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

// TestPackageTypesAreTheExpectedOnes fails when a folder spec is added under
// spec/ without deciding whether it is a package type. The types are read from
// the folders bundled there, so a new folder becomes one merely by being added,
// and nothing else would say so. This is where that is noticed.
func TestPackageTypesAreTheExpectedOnes(t *testing.T) {
	require.ElementsMatch(t, []string{"content", "input", "integration"}, packages.PackageTypes(),
		"a folder under spec/ is a package type unless its name begins with an underscore: "+
			"add the new type here, or give the folder a name that starts with one")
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
