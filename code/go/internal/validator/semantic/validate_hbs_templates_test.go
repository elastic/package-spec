// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package semantic

import (
	"os"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
)

func TestValidateTemplateDir(t *testing.T) {
	t.Run("empty directory", func(t *testing.T) {
		tmpDir := t.TempDir()
		pkgDir := path.Join(tmpDir, "package")
		err := os.MkdirAll(pkgDir, 0o755)
		require.NoError(t, err)

		templateDir := path.Join(pkgDir, "agent", "input")
		err = os.MkdirAll(templateDir, 0o755)
		require.NoError(t, err)

		fsys := fspath.DirFS(pkgDir)
		errs := validateTemplateDir(fsys, path.Join("agent", "input"))
		require.Empty(t, errs)

	})
	t.Run("valid handlebars file", func(t *testing.T) {
		tmpDir := t.TempDir()
		pkgDir := path.Join(tmpDir, "package")
		err := os.MkdirAll(pkgDir, 0o755)
		require.NoError(t, err)

		templateDir := path.Join(pkgDir, "agent", "input")
		err = os.MkdirAll(templateDir, 0o755)
		require.NoError(t, err)
		hbsFilePath := path.Join(templateDir, "template.hbs")
		hbsContent := `{{#if condition}}Valid Handlebars{{/if}}`
		err = os.WriteFile(hbsFilePath, []byte(hbsContent), 0o644)
		require.NoError(t, err)

		fsys := fspath.DirFS(pkgDir)
		errs := validateTemplateDir(fsys, path.Join("agent", "input"))
		require.Empty(t, errs)
	})

	t.Run("valid handlebars file template with multiline", func(t *testing.T) {
		tmpDir := t.TempDir()
		pkgDir := path.Join(tmpDir, "package")
		err := os.MkdirAll(pkgDir, 0o755)
		require.NoError(t, err)

		templateDir := path.Join(pkgDir, "agent", "input")
		err = os.MkdirAll(templateDir, 0o755)
		require.NoError(t, err)
		hbsFilePath := path.Join(templateDir, "template.hbs")
		hbsContent := `audit_rules: "# Session data audit rules\n-a always,exit -F arch=b64 -S execve,execveat -k exec\n-a always,exit -F arch=b64 -S exit_group\n-a always,exit -F arch=b64 -S setsid\n{{escape_multiline_string audit_rules}}"`
		err = os.WriteFile(hbsFilePath, []byte(hbsContent), 0o644)
		require.NoError(t, err)

		fsys := fspath.DirFS(pkgDir)
		errs := validateTemplateDir(fsys, path.Join("agent", "input"))
		require.Empty(t, errs)
	})
	t.Run("invalid handlebars file", func(t *testing.T) {
		tmpDir := t.TempDir()
		pkgDir := path.Join(tmpDir, "package")
		err := os.MkdirAll(pkgDir, 0o755)
		require.NoError(t, err)

		templateDir := path.Join(pkgDir, "agent", "input")
		err = os.MkdirAll(templateDir, 0o755)
		require.NoError(t, err)
		hbsFilePath := path.Join(templateDir, "template.hbs")
		hbsContent := `{{#if condition}}Valid Handlebars`
		err = os.WriteFile(hbsFilePath, []byte(hbsContent), 0o644)
		require.NoError(t, err)

		fsys := fspath.DirFS(pkgDir)
		errs := validateTemplateDir(fsys, path.Join("agent", "input"))
		require.NotEmpty(t, errs)
		assert.Len(t, errs, 1)
	})
	t.Run("valid linked handlebars file", func(t *testing.T) {
		tmpDir := t.TempDir()
		pkgDir := path.Join(tmpDir, "package")
		err := os.MkdirAll(pkgDir, 0o755)
		require.NoError(t, err)

		pkgDirLinked := path.Join(tmpDir, "linked")
		err = os.MkdirAll(pkgDirLinked, 0o755)
		require.NoError(t, err)
		linkedHbsFilePath := path.Join(pkgDirLinked, "linked_template.hbs")
		linkedHbsContent := `{{#if condition}}Valid Linked Handlebars{{/if}}`
		err = os.WriteFile(linkedHbsFilePath, []byte(linkedHbsContent), 0o644)
		require.NoError(t, err)

		templateDir := path.Join(pkgDir, "agent", "input")
		err = os.MkdirAll(templateDir, 0o755)
		require.NoError(t, err)
		hbsFilePath := path.Join(templateDir, "template.hbs.link")
		hbsContent := `../../../linked/linked_template.hbs`
		err = os.WriteFile(hbsFilePath, []byte(hbsContent), 0o644)
		require.NoError(t, err)

		fsys := fspath.DirFS(pkgDir)
		errs := validateTemplateDir(fsys, path.Join("agent", "input"))
		require.Empty(t, errs)

	})
	t.Run("invalid linked handlebars file", func(t *testing.T) {
		tmpDir := t.TempDir()
		pkgDir := path.Join(tmpDir, "package")
		err := os.MkdirAll(pkgDir, 0o755)
		require.NoError(t, err)

		pkgDirLinked := path.Join(tmpDir, "linked")
		err = os.MkdirAll(pkgDirLinked, 0o755)
		require.NoError(t, err)
		linkedHbsFilePath := path.Join(pkgDirLinked, "linked_template.hbs")
		linkedHbsContent := `{{#if condition}}Valid Linked Handlebars`
		err = os.WriteFile(linkedHbsFilePath, []byte(linkedHbsContent), 0o644)
		require.NoError(t, err)

		templateDir := path.Join(pkgDir, "agent", "input")
		err = os.MkdirAll(templateDir, 0o755)
		require.NoError(t, err)
		hbsFilePath := path.Join(templateDir, "template.hbs.link")
		hbsContent := `../../../linked/linked_template.hbs`
		err = os.WriteFile(hbsFilePath, []byte(hbsContent), 0o644)
		require.NoError(t, err)

		fsys := fspath.DirFS(pkgDir)
		errs := validateTemplateDir(fsys, path.Join("agent", "input"))
		require.NotEmpty(t, errs)
		assert.Len(t, errs, 1)
	})
}

func TestValidateTemplateDirSemverSatisfies(t *testing.T) {
	tests := map[string]struct {
		template      string
		errorContains string
	}{
		"no helper": {
			template: `{{#if condition}}foo{{/if}}`,
		},
		"minor boundary": {
			template: `{{#semverSatisfies _meta.agent.version ">=9.5.0"}}foo{{/semverSatisfies}}`,
		},
		"caret minor": {
			template: `{{#semverSatisfies _meta.agent.version "^9.4"}}foo{{/semverSatisfies}}`,
		},
		"greater or equal minor": {
			template: `{{#semverSatisfies _meta.agent.version ">=9.4"}}foo{{/semverSatisfies}}`,
		},
		"less than minor": {
			template: `{{#semverSatisfies _meta.agent.version "<9.2.0"}}foo{{else}}bar{{/semverSatisfies}}`,
		},
		"or constraint": {
			template: `{{#semverSatisfies _meta.agent.version "^9.3.0 || >=10.0.0"}}foo{{/semverSatisfies}}`,
		},
		"wildcard patch": {
			template: `{{#semverSatisfies _meta.agent.version "9.4.x"}}foo{{/semverSatisfies}}`,
		},
		"nested block": {
			template: `{{#if condition}}{{#semverSatisfies _meta.agent.version ">=9.5.0"}}foo{{/semverSatisfies}}{{/if}}`,
		},
		"caret patch": {
			template:      `{{#semverSatisfies _meta.agent.version "^9.4.4"}}foo{{/semverSatisfies}}`,
			errorContains: `version constraint "^9.4.4" uses a patch-level version (9.4.4)`,
		},
		"greater or equal patch": {
			template:      `{{#semverSatisfies _meta.agent.version ">=9.4.1"}}foo{{/semverSatisfies}}`,
			errorContains: `version constraint ">=9.4.1" uses a patch-level version (9.4.1)`,
		},
		"or constraint with patch": {
			template:      `{{#semverSatisfies _meta.agent.version "~9.4.6 || ^9.5.0"}}foo{{/semverSatisfies}}`,
			errorContains: `uses a patch-level version (9.4.6)`,
		},
		"less than patch": {
			template:      `{{#semverSatisfies _meta.agent.version "<9.4.4"}}foo{{/semverSatisfies}}`,
			errorContains: `uses a patch-level version (9.4.4)`,
		},
		"prerelease": {
			template:      `{{#semverSatisfies _meta.agent.version ">=9.5.0-SNAPSHOT"}}foo{{/semverSatisfies}}`,
			errorContains: `uses a prerelease version (9.5.0-SNAPSHOT)`,
		},
		"prerelease lower bound idiom": {
			template:      `{{#semverSatisfies _meta.agent.version ">=9.4.0 <9.5.0-0"}}foo{{/semverSatisfies}}`,
			errorContains: `uses a prerelease version (9.5.0-0)`,
		},
		"patch in nested block": {
			template:      `{{#if condition}}{{#semverSatisfies _meta.agent.version ">=9.4.1"}}foo{{/semverSatisfies}}{{/if}}`,
			errorContains: `uses a patch-level version (9.4.1)`,
		},
		"subexpression": {
			template:      `{{#if (semverSatisfies _meta.agent.version ">=9.5.0")}}foo{{/if}}`,
			errorContains: `semverSatisfies must be used as a block helper`,
		},
		"nested subexpression": {
			template:      `{{#if condition}}{{#unless (semverSatisfies _meta.agent.version ">=9.5.0")}}foo{{/unless}}{{/if}}`,
			errorContains: `semverSatisfies must be used as a block helper`,
		},
		"inline": {
			template:      `{{semverSatisfies _meta.agent.version ">=9.5.0"}}`,
			errorContains: `semverSatisfies must be used as a block helper`,
		},
		"comma separated comparators": {
			template:      `{{#semverSatisfies _meta.agent.version ">=9.4.0, <9.5.0"}}foo{{/semverSatisfies}}`,
			errorContains: `version constraint ">=9.4.0, <9.5.0" uses ",", which Fleet does not support in semver ranges`,
		},
		"not equal": {
			template:      `{{#semverSatisfies _meta.agent.version "!=9.4.0"}}foo{{/semverSatisfies}}`,
			errorContains: `uses "!=", which Fleet does not support in semver ranges`,
		},
		"reversed greater or equal": {
			template:      `{{#semverSatisfies _meta.agent.version "=>9.4.0"}}foo{{/semverSatisfies}}`,
			errorContains: `uses "=>", which Fleet does not support in semver ranges; use ">=" instead`,
		},
		"reversed less or equal": {
			template:      `{{#semverSatisfies _meta.agent.version "=<9.5.0"}}foo{{/semverSatisfies}}`,
			errorContains: `uses "=<", which Fleet does not support in semver ranges; use "<=" instead`,
		},
		"space separated comparators": {
			template: `{{#semverSatisfies _meta.agent.version ">=9.4.0 <9.5.0"}}foo{{/semverSatisfies}}`,
		},
		"less or equal": {
			template: `{{#semverSatisfies _meta.agent.version "<=9.5.0"}}foo{{/semverSatisfies}}`,
		},
		"invalid constraint": {
			template:      `{{#semverSatisfies _meta.agent.version "not a version"}}foo{{/semverSatisfies}}`,
			errorContains: `version constraint "not a version" is not valid`,
		},
		"wrong variable": {
			template:      `{{#semverSatisfies _meta.agent.verison ">=9.5.0"}}foo{{/semverSatisfies}}`,
			errorContains: `first argument must be _meta.agent.version, found _meta.agent.verison`,
		},
		"non-string constraint": {
			template:      `{{#semverSatisfies _meta.agent.version constraint}}foo{{/semverSatisfies}}`,
			errorContains: `second argument must be a string with a version constraint, found constraint`,
		},
		"wrong argument count": {
			template:      `{{#semverSatisfies ">=9.5.0"}}foo{{/semverSatisfies}}`,
			errorContains: `expected 2 arguments (_meta.agent.version and a version constraint), found 1`,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			pkgDir := t.TempDir()
			templateDir := path.Join(pkgDir, "agent", "input")
			require.NoError(t, os.MkdirAll(templateDir, 0o755))
			require.NoError(t, os.WriteFile(path.Join(templateDir, "input.yml.hbs"), []byte(tc.template), 0o644))

			errs := validateTemplateDir(fspath.DirFS(pkgDir), path.Join("agent", "input"))
			if tc.errorContains == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			assert.ErrorIs(t, errs[0], errInvalidSemverSatisfies)
			assert.Contains(t, errs[0].Error(), `invalid semverSatisfies condition: error validating agent/input/input.yml.hbs: line 1: `)
			assert.Contains(t, errs[0].Error(), tc.errorContains)
		})
	}
}
