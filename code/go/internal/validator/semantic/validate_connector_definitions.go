// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package semantic

import (
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
	"github.com/elastic/package-spec/v3/code/go/pkg/specerrors"
)

const connectorDefinitionsFolder = "kibana/connector_type"

type connectorDefinition struct {
	ID      string `yaml:"id"`
	Version string `yaml:"version"`
}

// ValidateConnectorDefinitions checks that each connector definition in
// kibana/connector_type/<id>/<version>.yaml declares the id and version its path
// names. The id in the folder name drops the leading dot of the connector id.
//
// Connectors are pinned to the version they were created with, so a definition
// that lives under another version's path would be loaded as the wrong one.
// Definitions that cannot be parsed, or that lack an id or version, are
// reported by the schema validation instead.
func ValidateConnectorDefinitions(fsys fspath.FS) specerrors.ValidationErrors {
	folders, err := fs.ReadDir(fsys, connectorDefinitionsFolder)
	if err != nil {
		return nil
	}

	var errs specerrors.ValidationErrors
	for _, folder := range folders {
		if !folder.IsDir() {
			continue
		}
		folderPath := path.Join(connectorDefinitionsFolder, folder.Name())
		files, err := fs.ReadDir(fsys, folderPath)
		if err != nil {
			errs = append(errs, specerrors.NewStructuredErrorf(
				"file \"%s\" is invalid: failed to read folder: %w", fsys.Path(folderPath), err))
			continue
		}
		for _, file := range files {
			if file.IsDir() || !strings.HasSuffix(file.Name(), ".yaml") {
				continue
			}
			filePath := path.Join(folderPath, file.Name())
			data, err := fs.ReadFile(fsys, filePath)
			if err != nil {
				errs = append(errs, specerrors.NewStructuredErrorf(
					"file \"%s\" is invalid: failed to read file: %w", fsys.Path(filePath), err))
				continue
			}
			var definition connectorDefinition
			if err := yaml.Unmarshal(data, &definition); err != nil {
				continue
			}

			if definition.ID != "" && strings.TrimPrefix(definition.ID, ".") != folder.Name() {
				errs = append(errs, specerrors.NewStructuredErrorf(
					"file \"%s\" is invalid: id \"%s\" does not match the folder name \"%s\"",
					fsys.Path(filePath), definition.ID, folder.Name()))
			}
			if want := strings.TrimSuffix(file.Name(), ".yaml"); definition.Version != "" && definition.Version != want {
				errs = append(errs, specerrors.NewStructuredErrorf(
					"file \"%s\" is invalid: version \"%s\" does not match the file name \"%s\"",
					fsys.Path(filePath), definition.Version, file.Name()))
			}
		}
	}
	return errs
}

// ValidateConnectorOnlyPackage checks that a package with connector definitions
// has no other Kibana or Elasticsearch assets.
//
// Fleet installs those assets with version rollback, while Kibana loads
// connectors from the newest signed version of the package and refuses
// rollback. A package that mixed both would be installed two ways, possibly at
// different versions.
func ValidateConnectorOnlyPackage(fsys fspath.FS) specerrors.ValidationErrors {
	if _, err := fs.Stat(fsys, connectorDefinitionsFolder); err != nil {
		return nil
	}

	var errs specerrors.ValidationErrors
	if entries, err := fs.ReadDir(fsys, "kibana"); err == nil {
		for _, entry := range entries {
			if entry.Name() == "connector_type" {
				continue
			}
			errs = append(errs, specerrors.NewStructuredErrorf(
				"file \"%s\" is invalid: packages with connector definitions cannot contain other assets",
				fsys.Path(path.Join("kibana", entry.Name()))))
		}
	}
	if _, err := fs.Stat(fsys, "elasticsearch"); err == nil {
		errs = append(errs, specerrors.NewStructuredErrorf(
			"file \"%s\" is invalid: packages with connector definitions cannot contain other assets",
			fsys.Path("elasticsearch")))
	}
	return errs
}
