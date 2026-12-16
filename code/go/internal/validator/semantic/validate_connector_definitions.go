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

const connectorDefinitionsFolder = "kibana/connector"

type connectorDefinition struct {
	ID      string `yaml:"id"`
	Version string `yaml:"version"`
}

// ValidateConnectorDefinitions checks that each connector definition in
// kibana/connector/<id>/<version>.yaml declares the id and version its path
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
