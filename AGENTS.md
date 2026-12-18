# AGENTS.md

Contribution rules for the package-spec repository. This is the single source of truth for
these rules: the PR review checklist in
[.agents/skills/review-pr/references/checklist.md](.agents/skills/review-pr/references/checklist.md)
links back to the sections below. For narrative onboarding, see [CONTRIBUTING.md](CONTRIBUTING.md).
Rules for AI-assisted contributions are in [AI.md](AI.md).

## Agent Skills

Agent skills live in `.agents/skills/`
(symlinked from `.claude/skills/`, `.github/skills/`, and `.cursor/skills/`):

- `review-pr`: review a branch or PR against the rules in this file.
- `open-pull-request`: draft a PR body from `.github/PULL_REQUEST_TEMPLATE.md`.
- `package-spec-release`: prepare a release.

## Releases

Maintainers preparing a versioned release (`prepare-release-X.Y.Z`, changelog finalization, compliance CI, PR to `elastic/main`) should follow **[docs/releasing-package-spec.md](docs/releasing-package-spec.md)**.

## Contribution Process

- Changes that impact the Elastic Stack or Elastic Packages beyond this repo follow the
  [Change Proposals](CONTRIBUTING.md#change-proposals) process before landing as a single PR.
- New package categories follow the [Category Proposals](CONTRIBUTING.md#category-proposals) process.
- Contributors outside Elastic agree on the approach before writing code. Their pull requests
  reference an issue labeled `help wanted` or `good first issue`, or the issue or proposal
  document where a maintainer has agreed to the approach. A newly opened issue or document is
  not an invitation to submit a fix, and pull requests without that agreement may be closed
  without review. Agents do not open such a pull request; if no agreed proposal exists, stop and
  tell the user to propose the change on an issue first.

## Pull Requests

- Fill in the [PR template](.github/PULL_REQUEST_TEMPLATE.md), including the **Generative AI
  disclosure** section ([AI.md](AI.md#disclose-your-use-of-ai)).

## Repository Structure

```
package-spec/
├── spec/                         # Package specifications
│   ├── integration/              # Integration package specs
│   │   └── manifest.spec.yml     # Main integration manifest spec (shared definitions go here)
│   ├── input/                    # Input package specs
│   ├── content/                  # Content package specs
│   ├── _entities/                # Specs that are not package types
│   │   └── group/                # Group directory spec (ValidateGroupDirectory)
│   └── changelog.yml             # Spec version changelog
├── code/go/                      # Go implementation
│   ├── internal/validator/semantic/  # Custom validation logic beyond JSON schema
│   └── pkg/validator/
│       └── validator_test.go     # Test cases for validation
├── test/packages/                # Test packages for validation
├── test/groups/                  # Test group directories for ValidateGroupDirectory
└── Makefile                      # Build and test commands
```

## Spec File Structure

The spec files use JSON Schema (https://json-schema.org/) written in YAML for readability:

```yaml
spec:
  type: object
  definitions:
    my_definition:
      description: Reusable definition
      type: string
  properties:
    my_property:
      $ref: "#/definitions/my_definition"
```

### Key Concepts

1. **Definitions**: Reusable schema components in `definitions` section
2. **Properties**: Fields referencing definitions via `$ref`
3. **Cross-file References**: Always use relative paths (e.g., `$ref: "../integration/manifest.spec.yml#/definitions/my_field"`); absolute or root-relative paths break portability
4. **AdditionalProperties**: Set to `false` on new object schemas to disallow undeclared fields

### Sharing Definitions

When a field is used in multiple locations, define it once in `spec/integration/manifest.spec.yml` and reference it. Never duplicate the same definition inline in two spec files; the copies drift out of sync.

```yaml
# In spec/integration/manifest.spec.yml
definitions:
  my_common_field:
    description: A field used in multiple places
    type: string

# In spec/input/manifest.spec.yml
properties:
  field:
    $ref: "../integration/manifest.spec.yml#/definitions/my_common_field"

# In spec/integration/data_stream/manifest.spec.yml
properties:
  field:
    $ref: "../../integration/manifest.spec.yml#/definitions/my_common_field"
```

### Version Patches

Version patches enable backward compatibility by removing features from older spec versions.
**Not every** new `properties` or `definitions` entry needs a patch: use remove patches when the
same file still validates older `format_version` values and new schema must be stripped for them;
for changes that are **only** defined for the introducing version (e.g. new **required** fields or
**breaking** changes with a clear minimum `format_version`), **scope** the change to that version
instead of adding remove patches.

Patches live in the same `.spec.yml` file, under a top-level `versions` key. Insert new entries
at the **top** of the list (newer `before` values first):

```yaml
versions:
  # Newer `before` first: insert new patch blocks here, above existing entries.
  - before: 3.7.0
    patch:
      - op: remove
        path: "/properties/recent_field"
  - before: 3.6.0
    patch:
      - op: remove
        path: "/properties/my_new_field"
      - op: remove
        path: "/definitions/my_new_definition"
```

**Important**: Remove property references before the definitions they depend on; otherwise the patch fails.
**Important**: This is not needed for development files (files under `_dev` directories)

#### Version Patch Comment Conventions

Comments in version patches should:
- Be placed on the `path` line, not the `op` line
- Only be added for complex paths with array indices (e.g., `required/-`)
- Be omitted for simple, self-explanatory paths

```yaml
# Good - comment on path line for array index
- op: add
  path: "/properties/policy_templates/items/required/-" # re-add type as required
  value: type

# Good - no comment for simple path
- op: remove
  path: "/properties/requires"

# Bad - comment on op line
- op: remove  # removes requires field
  path: "/properties/requires"

# Bad - redundant comment on simple path
- op: remove
  path: "/properties/requires"  # removes requires property
```

### Folder Spec Files

`spec/**/spec.yml` files describe the folders and files a package contains (`contents`), and
`$ref` the `.spec.yml` schema for each file. An item can set `validationMode` to restrict where
it is allowed:

```yaml
  - description: Folder containing development resources
    type: folder
    name: _dev
    required: false
    visibility: private
    validationMode: source
    $ref: "./_dev/spec.yml"
```

- `validationMode: source`: only allowed in source packages; reported as an error in built packages.
- `validationMode: build`: only allowed in built packages; reported as an error in source packages.
- Omit it when the item is valid in both. Legacy mode ignores `validationMode`.

Each folder directly under `spec/`, other than `_entities/`, is the spec of a package type, and
must also be listed in `packageTypes` in `code/go/internal/packages/types.go`: a manifest can
only name a type in that list. A spec that is not a package type goes under
`spec/_entities/<name>/` instead. It is loaded by its own entrypoint, never through a manifest,
and is already embedded. Files in it whose names begin with `_` or `.` are not embedded.
`TestEveryBundledFolderSpecIsClassified` in `code/go/internal/spec_test.go` fails when a folder
directly under `spec/` is neither a package type nor listed in `nonPackageFolders` there.

## Test Packages

### Creating Test Packages

⚠️ **Always use elastic-package when available!**

```bash
cd test/packages
elastic-package create package
```

To scaffold a **new data stream** under an existing test package, run from that package’s root:

```bash
cd test/packages/my_package
elastic-package create data-stream
```

The tool prompts for: package type, name, title, description, license (Apache-2.0), Kibana version (^8.0.0), subscription (basic), owner (elastic/foobar), and categories (for `create package`).

**After creation**: Adjust `format_version` and modify manifest.yml to test specific fields.

### Required Files

These rules apply to packages in both `test/packages/` and `compliance/testdata/packages/`.
Package roots created by **`elastic-package create package`** include:

```
test/packages/my_package/
├── manifest.yml          # Package manifest
├── changelog.yml         # Version changelog
└── docs/
    └── README.md         # Documentation
```

**For data streams**, include valid ingest pipelines:
- Processors must have `tag` field
- on_failure must set `event.kind` to `pipeline_error`
- on_failure error.message must include `_ingest.on_failure_processor_type`, `_ingest.on_failure_processor_tag`, and `_ingest.pipeline`

Example pipeline:
```yaml
---
description: Pipeline description
processors:
  - set:
      tag: set_field_name
      field: my.field
      value: test
on_failure:
  - set:
      field: event.kind
      value: pipeline_error
  - set:
      field: error.message
      value: >-
        Processor '{{{ _ingest.on_failure_processor_type }}}'
        with tag '{{{ _ingest.on_failure_processor_tag }}}'
        in pipeline '{{{ _ingest.pipeline }}}'
        failed with message '{{{ _ingest.on_failure_message }}}'
```

### Test Case Format (validator_test.go)

```go
tests := map[string]struct {
    invalidPkgFilePath  string
    expectedErrContains []string
}{
    "good_package": {},  // Valid package, no errors expected
    "bad_package": {
        "manifest.yml",
        []string{`field my_field: validation error message`},
    },
}
```

**Note**: Use tabs for indentation in Go files.

## Compliance Testing

Compliance tests are integration tests that verify package functionality in a real Kibana/Elasticsearch environment. They are located in `compliance/features/*.feature` files using Gherkin syntax.

### Creating Compliance Tests

Add a new feature file in `compliance/features/`:

```gherkin
Feature: Basic package types support
  Basic tests with minimal packages

  @3.3.0
  Scenario: Basic content package can be installed
   Given the "basic_content" package is installed
     And prebuilt detection rules are loaded
    Then there is a dashboard "basic_content-dashboard-abc-1"
     And there is a detection rule "12cea9e9-5766-474d-a9dc-34ef7c7677c7"
```

**Version tags**: Use `@X.Y.Z` to indicate the minimum spec version required for the test. Tests tagged with versions higher than the current version won't be executed until that version is released.

Every `Scenario:` must have a version tag directly above it.

**Skipping scenarios**: When a scenario cannot pass because Kibana or elastic-package hasn't implemented support yet, add `@skip` directly after the version tag, followed by a `# Pending <description>: <url>` comment referencing the blocking issue. Never add `@skip` without a tracking URL:

```gherkin
  @3.6.0
  @skip
  # Pending elastic-package support for composable packages: https://github.com/elastic/elastic-package/issues/3277
  Scenario: Integration package with dependencies installs required packages
   Given the "good_requires" package is installed
```

Always restore the corresponding `# Pending on <issue>` comment in `spec/changelog.yml` when adding a `@skip`. Remove both when the blocker is resolved.

**Common patterns**:
- Package installation: `Given the "package_name" package is installed`
- Policy creation: `And a policy is created with "package_name" package`
- Verification: `Then there is an index template "template_name" with pattern "pattern-*"`
- Dependencies: `And the required input/content packages are installed`

### Executing Compliance Tests

**Warning:** never run the compliance tests against production clusters, or any
stack whose data you want to keep. They are destructive: scenarios install packages
and create agent and package policies, and after each scenario they delete the agent
policy created by the scenario and uninstall the packages it installed (including the
content packages required by them, even if they were already installed before). Some
scenarios also delete the detection rules they check for. Only these resources are
removed, but any of them that exist on the target are lost. Use only disposable stacks.

The suite refuses to start unless `KIBANA_HOST` and `ELASTICSEARCH_HOST` point to the
local machine (`localhost`, `127.0.0.1` or `::1`). To run it against any other target
you must set `COMPLIANCE_ALLOW_DESTRUCTIVE=true`, and you accept that it can delete
packages and other resources there. AI agents must never set
`COMPLIANCE_ALLOW_DESTRUCTIVE=true` on their own: ask the user for explicit
confirmation first.

Compliance tests require a running Kibana and Elasticsearch stack. The easiest
way to run them locally is with `elastic-package stack`:

```bash
# Start a local stack (run from the compliance/ directory)
cd compliance
go run github.com/elastic/elastic-package stack up -d --version 9.7.0-SNAPSHOT

# Export stack connection env vars into the current shell
eval $(go run github.com/elastic/elastic-package stack shellinit)
cd ..

# Run compliance tests against spec version 3.7.2
TEST_SPEC_VERSION=3.7.2 make -C compliance test

# Run only specific feature files (comma-separated, paths relative to compliance/)
TEST_SPEC_VERSION=3.7.2 TEST_SPEC_FEATURES=features/basic.feature,features/package-dependencies.feature make -C compliance test

# Stop the stack when done
cd compliance && go run github.com/elastic/elastic-package stack down
```

If you already have a stack running elsewhere, set these env vars manually
before running `make -C compliance test`:

```bash
export ELASTICSEARCH_HOST=https://localhost:9200
export ELASTICSEARCH_USERNAME=elastic
export ELASTICSEARCH_PASSWORD=changeme
export KIBANA_HOST=https://localhost:5601
export CA_CERT=/path/to/ca.crt  # only if needed
TEST_SPEC_VERSION=3.7.2 make -C compliance test
```

CI version combinations (stack version ↔ spec version) are in
`.buildkite/pipeline.trigger.compliance.tests.sh`. The full CI script that
starts a stack and runs tests is `.buildkite/scripts/run-installer-compliance.sh`.

### Step Definitions

Step definitions are implemented in `compliance/compliance_test.go`. Kibana API
calls live in `compliance/kibana.go` and Elasticsearch calls in
`compliance/elasticsearch.go`.

To add a new step:
1. Implement a function in `compliance_test.go` (or a helper file)
2. Register it in `InitializeScenario` with `ctx.Step()`

```go
// 1. Implement
func thereIsAFoo(fooID string) error {
    kibana, err := NewKibanaClient()
    if err != nil {
        return err
    }
    return kibana.MustExistFoo(fooID)
}

// 2. Register in InitializeScenario
ctx.Step(`^there is a foo "([^"]*)"$`, thereIsAFoo)
```

Test packages used by compliance scenarios are looked up first in
`compliance/testdata/packages/`, then in `test/packages/`. Use `compliance/testdata/packages/`
for packages that exist solely for compliance testing (e.g. transforms) and `test/packages/`
for packages that also serve as spec validation examples.

### Transform packages in compliance tests

Transforms that are installed and uninstalled repeatedly across test runs must use non-hidden
destination indices and run with superuser credentials. Otherwise Fleet's uninstall will fail
with a 403 because `kibana_system` lacks `delete_index` on arbitrary indices.

Always set in `transform.yml`:

```yaml
dest:
  index: "metrics-mypackage.my_dest_default"  # no leading dot
_meta:
  managed: true
  run_as_kibana_system: false  # use logged-in user credentials for install/uninstall
```

## Semantic Validators

Semantic validators implement custom validation logic beyond JSON schema constraints. They are located in `code/go/internal/validator/semantic/`.

### Creating Semantic Validators

**Key Patterns**:
* Use `pkgpath.Files()` to read manifests and `file.Values("$.jsonpath")` to query YAML.
* Reuse existing methods in the package if they are useful, even if they are
  defined in the files of other semantic validators.

Example structure:
```go
func ValidateMyRule(fsys fspath.FS) specerrors.ValidationErrors {
	manifest, err := readManifest(fsys)
	if err != nil {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredError(err, specerrors.UnassignedCode)}
	}

	// Validation logic
	return validateMyRule(*manifest)
}

func readManifest(fsys fspath.FS) (*pkgpath.File, error) {
	manifestPath := "manifest.yml"
	f, err := pkgpath.Files(fsys, manifestPath)
	if err != nil {
		return nil, fmt.Errorf("can't locate manifest file: %w", err)
	}
	if len(f) != 1 {
		return nil, fmt.Errorf("single manifest file expected")
	}
	return &f[0], nil
}

func validateMyRule(manifest pkgpath.File) specerrors.ValidationErrors {
	val, err := manifest.Values("$.my.field")
	if err != nil || val == nil {
		return nil
	}
	// Type assertions and validation...
}
```

### Best Practices

1. **Split into helper functions**: Separate file reading/parsing from validation logic
2. **Use pkgpath patterns**:
   - `pkgpath.Files(fsys, "manifest.yml")` - single file
   - `pkgpath.Files(fsys, "data_stream/*/manifest.yml")` - glob pattern
3. **Query with JSONPath**: `file.Values("$.policy_templates[0].name")`
4. **Type assertions**: Query results are `interface{}`, assert to expected types
5. **Error handling**: Return structured errors with file paths and context
6. **Use descriptive variable names**: Avoid abbreviations in validators. Use full names like `packageName` (not `pkgName`), `dataStreamManifests` (not `dsManifests`), `templateIndex` (not `ptIdx`) for better readability.
7. **Use fsys.Path() for error messages**: When creating error messages, use `fsys.Path("relative/path")` to get the full package path, not just the relative path from a file object. This ensures error messages match the test framework's expectations.

   ```go
   // Good - uses fsys.Path() for full package path
   specerrors.NewStructuredErrorf("file \"%s\" is invalid: %s", fsys.Path("_dev/test/config.yml"), err)

   // Bad - uses config.Path() which is relative within fsys
   specerrors.NewStructuredErrorf("file \"%s\" is invalid: %s", config.Path(), err)
   ```

   Also, **never use `%q` for the file path argument**. `%q` adds Go string quoting that double-escapes backslashes (`\` → `\\`), which breaks Windows path matching in test assertions. Always use `\"%s\"` to wrap the path in quotes:

   ```go
   // Good - backslashes are not double-escaped on Windows
   fmt.Errorf("file \"%s\" is invalid: name field %q must equal ...", fullPath, view.Name)

   // Bad - %q double-escapes Windows backslashes in fullPath
   fmt.Errorf("file %q is invalid: name field %q must equal ...", fullPath, view.Name)
   ```

8. **Data stream type constants**: Never use data stream type strings (e.g. `"traces"`, `"profiles"`) as inline literals. Declare them as package-level constants in `code/go/internal/validator/semantic/types.go` alongside the existing `tracesDataStreamType` and `profilesDataStreamType`. The canonical set mirrors the `type` enum in `spec/integration/data_stream/manifest.spec.yml`.

### Testing Semantic Validators

**Use unit tests with t.TempDir() for simple validation rules. For complex scenarios involving multiple files and directories, use test packages in test/packages/ tested via validator_test.go.**

#### Simple Unit Test Pattern

For validators that check a single file or simple structure:

```go
func TestValidateMyRule(t *testing.T) {
	tests := map[string]struct {
		manifest        string
		expectError     bool
		errorContains   string
	}{
		"valid": {
			manifest: `name: test
format_version: 3.7.2`,
			expectError: false,
		},
		"invalid": {
			manifest: `name: test
format_version: 3.7.2
invalid_field: value`,
			expectError: true,
			errorContains: "invalid_field",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			pkgRoot := t.TempDir()
			err := os.WriteFile(filepath.Join(pkgRoot, "manifest.yml"),
				[]byte(tc.manifest), 0644)
			require.NoError(t, err)

			fsys := fspath.DirFS(pkgRoot)
			errs := ValidateMyRule(fsys)

			if tc.expectError {
				require.NotEmpty(t, errs)
				require.Contains(t, errs[0].Error(), tc.errorContains)
			} else {
				require.Empty(t, errs)
			}
		})
	}
}
```

#### Complex Test Package Pattern

For validators that need complete package structures (multiple data streams, pipelines, kibana objects, etc.):

1. Create test package in `test/packages/` using `elastic-package create package`, or add a data
   stream with `elastic-package create data-stream` from the package directory
2. Add test case to `code/go/pkg/validator/validator_test.go`:

```go
tests := map[string]struct {
	invalidPkgFilePath  string
	expectedErrContains []string
}{
	"good_my_feature": {},  // Valid package
	"bad_my_feature": {
		"manifest.yml",
		[]string{`validation error message`},
	},
}
```

**When to use each approach:**
- **Unit tests (t.TempDir)**: Single file validation, simple manifest checks, basic field validation
- **Test packages**: Full package validation, multiple data streams, cross-file dependencies, complex pipeline/kibana object scenarios

### Registering Validators

Every new validator must be added to the `rulesDef` slice in the `rules()` function of
`code/go/internal/validator/spec.go`:

```go
// Applies to all package types and all versions
{fn: semantic.ValidateMyRule},

// Only for spec >= 3.8.0 (match the version that introduces the feature)
{fn: semantic.ValidateMyRule, since: semver.MustParse("3.8.0")},

// Only for some package types
{fn: semantic.ValidateMyRule, types: []string{"integration", "input"}, since: semver.MustParse("3.8.0")},

// Only before 3.0.0, reported as a warning
{fn: warnOn(semantic.ValidateMyRule), until: semver.MustParse("3.0.0")},

// Only when validating built packages
{fn: semantic.ValidateMyRule, modes: []Mode{BuildMode}},
```

- `fn`: required, the validator function
- `since`: optional, minimum spec version (inclusive)
- `until`: optional, maximum spec version (exclusive)
- `types`: optional, package types it applies to; omit for all types
- `modes`: optional, validation modes it runs in (`LegacyMode`, `SourceMode`, `BuildMode`,
  defined in `code/go/internal/validator/modes.go`); omit for all modes
- Use `warnOn()` only for rules being phased in (warnings before becoming errors)

### Reference Examples

- `validate_minimum_kibana_version.go` - Multiple validation functions, pkgpath patterns
- `validate_package_references.go` - Policy templates and data streams validation
- `validate_deprecated_replaced_by_test.go` - Unit testing with t.TempDir()

## Go Style

- Every new `.go` file starts with the Elastic license header (enforced by `make check`;
  `make -C code/go update` adds it):

  ```go
  // Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
  // or more contributor license agreements. Licensed under the Elastic License;
  // you may not use this file except in compliance with the Elastic License.
  ```

- Indent with tabs (`make -C code/go format` runs gofmt).
- No abbreviated names: `packageName`, not `pkgName`. Loop indexes (`i`, `j`) and idiomatic
  short names (`err`, `ok`) are fine. See also the validator naming and error path rules in
  [Best Practices](#best-practices).

## Testing Commands

```bash
# Validate spec files (DO THIS FIRST after any spec changes!)
go test ./code/go/internal

# Run specific test
go test -v -run "TestValidateFile/my_test" ./code/go/pkg/validator/...

# Run semantic validator tests
go test -v ./code/go/internal/validator/semantic -run TestMyValidator

# Run all tests
go test ./code/go/...

# Add license headers to Go files
make -C code/go update

# Format Go files
make -C code/go format

# Linting, required
make check
```

## Changelog Management

Location: `spec/changelog.yml`

```yaml
- version: 3.8.0-next
  changes:
    - description: Brief description of the change.
      type: enhancement|breaking-change|bugfix
      link: https://github.com/elastic/package-spec/pull/NUMBER
```

- Every non-trivial PR adds an entry. Dependabot dependency bumps are the only exception.
- Add new entries at the BOTTOM of the changes list of the in-development version (the one with the `-next` suffix), never under a released version.
- `description` is a complete sentence ending with a period, describing what changed.
- `type` is exactly one of `enhancement`, `bugfix`, or `breaking-change`.
- `link` is the full PR URL, not an issue URL. Use "TBD" only if the PR does not exist yet.

### Pending changes

When a spec feature is complete but blocked on Kibana or elastic-package support, add a `# Pending on <issue-url>` comment above the changelog entry:

```yaml
    # Pending on https://github.com/elastic/kibana/issues/NNNNNN
    - description: Add support for foo.
      type: enhancement
      link: https://github.com/elastic/package-spec/pull/NNN
```

Remove the comment once the blocker is resolved. Also add a corresponding `@skip` tag in the compliance feature file (see below).

## Common Pitfalls

1. **Forgetting version patches**: When optional additions in a shared spec file must be absent for
   older `format_version` values, add remove patches; do not assume every field needs one
2. **Not using shared definitions**: Define common fields once and reference with `$ref`
3. **Wrong patch order**: Remove property references before shared definitions
4. **Missing test package files**: changelog.yml and docs/README.md are required
5. **Invalid pipelines**: Data streams need proper ingest pipelines with on_failure handlers and processor tags
6. **Wrong conditions format**: Use `conditions.kibana.version` not `conditions.kibana:version` for spec 3.0+
7. **Creating test packages manually**: Prefer `elastic-package create package` and
   `elastic-package create data-stream` over copying folders by hand
8. **Using `%q` for file paths in error messages**: `%q` double-escapes backslashes (`\` → `\\`) on Windows paths, causing test assertions to fail on Windows CI. Always use `\"%s\"` for the file path argument in error format strings

## Example: Adding a New Field

1. **Add definition** in `spec/integration/manifest.spec.yml` (if used in multiple places):
   ```yaml
   definitions:
     my_field:
       description: Description
       type: string
   ```

2. **Reference it** where needed:
   ```yaml
   properties:
     my_field:
       $ref: "#/definitions/my_field"  # same file
       # or: $ref: "../integration/manifest.spec.yml#/definitions/my_field"
   ```

3. **Add version patch when needed** (remove references first, then definition)—if older
   `format_version` values must not see this field; otherwise scope the field to the introducing
   version only:
   ```yaml
   versions:
     - before: 3.X.0
       patch:
         - op: remove
           path: "/properties/my_field"
         - op: remove
           path: "/definitions/my_field"
   ```

4. **Check for custom validation** in `code/go/internal/validator/semantic/`

5. **Create test packages**: `elastic-package create package` (and `elastic-package create
   data-stream` when adding streams), then modify manifests as needed

6. **Add test cases** in `validator_test.go`

7. **Update changelog** in `spec/changelog.yml`

8. **Run tests**: `go test ./code/go/internal` then `go test ./code/go/...`

## Key Files

- `spec/integration/manifest.spec.yml` - Main spec with shared definitions
- `spec/changelog.yml` - Spec version changelog
- `code/go/pkg/validator/validator_test.go` - Test case definitions
- `code/go/internal/validator/semantic/` - Custom validation logic
- `test/packages/` - Test package examples

## Notes

- Spec versions with `-next` suffix are in development (currently `3.8.0-next`)
- Use `-count=1` flag to bypass test cache
- Custom validation logic exists beyond JSON schema in `code/go/internal/validator/semantic/`
- For real package examples, see [elastic/integrations](https://github.com/elastic/integrations)
