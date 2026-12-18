// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package semantic

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
)

func TestValidateConnectorDefinitions(t *testing.T) {
	cases := map[string]struct {
		// files written under the package root, by relative path.
		files map[string]string
		// expectedErrContains is empty when the package is expected to validate.
		expectedErrContains string
	}{
		"matching_id_and_version": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.0.yaml": "schemaVersion: 1\nid: .abuseipdb\nversion: \"1.0\"\n",
			},
		},
		"id_without_leading_dot": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.0.yaml": "id: abuseipdb\nversion: \"1.0\"\n",
			},
		},
		"no_connector_folder": {
			files: map[string]string{"manifest.yml": "type: content\n"},
		},
		"id_in_another_folder": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.0.yaml": "id: .virustotal\nversion: \"1.0\"\n",
			},
			expectedErrContains: `id ".virustotal" does not match the folder name "abuseipdb"`,
		},
		"version_in_another_file": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.0.yaml": "id: .abuseipdb\nversion: \"1.1\"\n",
			},
			expectedErrContains: `version "1.1" does not match the file name "1.0.yaml"`,
		},
		"unquoted_number_version": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.10.yaml": "id: .abuseipdb\nversion: 1.10\n",
			},
		},
		// The schema validation reports these.
		"malformed_definition": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.0.yaml": "id: [\n",
			},
		},
		"definition_without_id_and_version": {
			files: map[string]string{
				"kibana/connector_type/abuseipdb/1.0.yaml": "schemaVersion: \"1\"\n",
			},
		},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			for relPath, contents := range testCase.files {
				fullPath := filepath.Join(d, relPath)
				require.NoError(t, os.MkdirAll(filepath.Dir(fullPath), 0o755))
				require.NoError(t, os.WriteFile(fullPath, []byte(contents), 0o644))
			}

			errs := ValidateConnectorDefinitions(fspath.DirFS(d))

			if testCase.expectedErrContains == "" {
				require.Empty(t, errs, "expected no validation errors")
				return
			}
			require.Len(t, errs, 1)
			assert.ErrorContains(t, errs, testCase.expectedErrContains)
		})
	}
}

func TestValidateConnectorOnlyPackage(t *testing.T) {
	cases := map[string]struct {
		files               []string
		expectedErrContains []string
	}{
		"connectors_only": {
			files: []string{"kibana/connector_type/abuseipdb/1.0.yaml", "docs/README.md"},
		},
		"no_connectors": {
			files: []string{"kibana/dashboard/a.json", "elasticsearch/esql_view/v.yml"},
		},
		"with_other_kibana_assets": {
			files:               []string{"kibana/connector_type/abuseipdb/1.0.yaml", "kibana/dashboard/a.json", "kibana/tags.yml"},
			expectedErrContains: []string{"kibana/dashboard", "kibana/tags.yml"},
		},
		"with_elasticsearch_assets": {
			files:               []string{"kibana/connector_type/abuseipdb/1.0.yaml", "elasticsearch/esql_view/v.yml"},
			expectedErrContains: []string{"elasticsearch"},
		},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			for _, relPath := range testCase.files {
				fullPath := filepath.Join(d, relPath)
				require.NoError(t, os.MkdirAll(filepath.Dir(fullPath), 0o755))
				require.NoError(t, os.WriteFile(fullPath, []byte("x\n"), 0o644))
			}

			errs := ValidateConnectorOnlyPackage(fspath.DirFS(d))

			require.Len(t, errs, len(testCase.expectedErrContains))
			for _, want := range testCase.expectedErrContains {
				assert.ErrorContains(t, errs, filepath.FromSlash(want))
			}
		})
	}
}
