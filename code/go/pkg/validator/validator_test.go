// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package validator

import (
	"archive/zip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	cp "github.com/otiai10/copy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elastic/package-spec/v3/code/go/internal/linkedfiles"
	"github.com/elastic/package-spec/v3/code/go/pkg/specerrors"
)

// Test_ValidateFromPath tests the ValidateFromPath function
// using the legacy specification.
func Test_ValidateFromPath(t *testing.T) {
	// Workaround for error messages that contain OS-dependant base paths.
	osTestBasePath := filepath.Join("..", "..", "..", "..", "test", "packages") + string(filepath.Separator)

	tests := map[string]struct {
		invalidPkgFilePath  string
		expectedErrContains []string
	}{
		"good":                                   {},
		"good_v2":                                {},
		"good_v3":                                {},
		"good_workflow_integration":              {},
		"good_var_groups":                        {},
		"good_var_groups_input":                  {},
		"good_geo_shape":                         {},
		"good_input":                             {},
		"good_input_otel":                        {},
		"good_integration_otel":                  {},
		"good_integration_otel_suffix":           {},
		"good_input_qualifier":                   {},
		"good_input_fleet_reserved_vars":         {},
		"good_integration_fleet_reserved_vars":   {},
		"good_input_dynamic_signal_type":         {},
		"good_input_profiles":                    {},
		"good_input_template_paths":              {},
		"good_integration_template_paths":        {},
		"good_content":                           {},
		"good_content_with_dev":                  {},
		"good_integration_with_dev_tools":        {},
		"good_lookup_index":                      {},
		"good_alert_rule_templates":              {},
		"good_alert_rule_templates_v2":           {},
		"good_requires":                          {},
		"good_package_reference_policy_template": {},
		"good_datastream_categories_match":       {},
		"good_datastream_package_categories":     {},
		"deploy_custom_agent":                    {},
		"deploy_custom_agent_multi_services":     {},
		"deploy_docker":                          {},
		"deploy_terraform":                       {},
		"missing_data_stream":                    {},
		"icons_dark_mode":                        {},
		"ignored_malformed":                      {},
		"custom_ilm_policy":                      {},
		"profiling_symbolizer":                   {},
		"logs_synthetic_mode":                    {},
		"kibana_configuration_links":             {},
		"with_links":                             {},
		"good_provider_permissions":              {},
		"good_provider_permissions_input":        {},
		"good_integration_group":                 {},
		"good_input_group":                       {},
		"bad_integration_group": {
			"manifest.yml",
			[]string{
				"field group: Does not match pattern '^[a-z0-9_]+$'",
			},
		},
		"bad_input_group": {
			"manifest.yml",
			[]string{
				"field group: Does not match pattern '^[a-z0-9_]+$'",
			},
		},
		"bad_integration_schema": {
			"manifest.yml",
			[]string{
				`field schema: schema must be one of the following: "ecs", "otel"`,
			},
		},
		"bad_input_schema": {
			"manifest.yml",
			[]string{
				`field schema: schema must be one of the following: "ecs", "otel"`,
			},
		},
		"bad_duration_vars": {
			"manifest.yml",
			[]string{
				`field vars.1: Must not be present`,
				`field vars.2: Must not be present`,
			},
		},
		"bad_additional_content": {
			"bad-bad",
			[]string{
				"directory name inside package bad_additional_content contains -: bad-bad",
			},
		},
		"bad_deploy_variants": {
			"_dev/deploy/variants.yml",
			[]string{
				"field (root): default is required",
				"field variants: Invalid type. Expected: object, given: array",
			},
		},
		"missing_pipeline_dashes": {
			"data_stream/foo/elasticsearch/ingest_pipeline/default.yml",
			[]string{
				"document dashes are required (start the document with '---')",
			},
		},
		"missing_image_files": {
			"manifest.yml",
			[]string{
				"field screenshots.0.src: relative path is invalid, target doesn't exist or it exceeds the file size limit",
				"field icons.0.src: relative path is invalid, target doesn't exist or it exceeds the file size limit",
			},
		},
		"integration_benchmarks": {},
		"input_template":         {},
		"input_groups":           {},
		"input_groups_bad_data_stream": {
			"manifest.yml",
			[]string{
				"field policy_templates.2.data_streams.1: data stream doesn't exist",
			},
		},
		"bad_github_owner": {
			"manifest.yml",
			[]string{
				"field owner.github: Does not match pattern '^(([a-zA-Z0-9-_]+)|([a-zA-Z0-9-_]+\\/[a-zA-Z0-9-_]+))$'",
			},
		},
		"bad_owner_type": {
			"manifest.yml",
			[]string{
				`field owner.type: owner.type must be one of the following: "elastic", "partner", "community"`,
			},
		},
		"bad_owner_type_missing": {
			"manifest.yml",
			[]string{
				`field owner: type is required`,
			},
		},
		"missing_version": {
			"manifest.yml",
			[]string{
				"package version undefined in the package manifest file",
			},
		},
		"deploy_custom_agent_invalid_property": {
			"_dev/deploy/agent/custom-agent.yml",
			[]string{
				"field services.docker-custom-agent: Must not be present",
			},
		},
		"invalid_field_for_version": {
			"manifest.yml",
			[]string{
				"field (root): Additional property license is not allowed",
			},
		},
		"bad_release_tag": {
			"manifest.yml",
			[]string{
				"field (root): Additional property release is not allowed",
			},
		},
		"bad_datastream_categories_mismatch": {
			"manifest.yml",
			[]string{
				fmt.Sprintf(`data stream "mylogs" manifest categories [security] are missing policy template "mytemplate" categories [observability] (defined in "%sbad_datastream_categories_mismatch/data_stream/mylogs/manifest.yml")`, osTestBasePath),
			},
		},
		"bad_datastream_package_categories": {
			"manifest.yml",
			[]string{
				fmt.Sprintf(`package manifest categories [observability] are missing parent categories [security] from data stream "mylogs" (defined in "%sbad_datastream_package_categories/data_stream/mylogs/manifest.yml")`, osTestBasePath),
			},
		},
		"bad_custom_ilm_policy": {
			"data_stream/test/manifest.yml",
			[]string{
				fmt.Sprintf("field ilm_policy: ILM policy \"logs-bad_custom_ilm_policy.test-notexists\" not found in package, expected definition in \"%sbad_custom_ilm_policy/data_stream/test/elasticsearch/ilm/notexists.json\"", osTestBasePath),
			},
		},
		"bad_select": {
			"data_stream/foo_stream/manifest.yml",
			[]string{
				"field streams.0.vars.1: options is required",
				"field streams.0.vars.3: Must not be present",
			},
		},
		"bad_policy_api_format": {
			"data_stream/foo/_dev/test/system/test-default-config.yml",
			[]string{
				"field policy_api_format: policy_api_format must be one of the following: \"legacy\", \"simplified\"",
			},
		},
		"bad_skip_ignored_fields": {
			"data_stream/foo/_dev/test/system/test-default-config.yml",
			[]string{
				"field skip_ignored_fields: Invalid type. Expected: array, given: boolean",
			},
		},
		"bad_profiling_symbolizer": {
			"data_stream/example/manifest.yml",
			[]string{
				"profiles data type cannot be used in GA packages",
			},
		},
		"bad_secret_vars": {
			"manifest.yml",
			[]string{
				"field vars.0: Additional property secret is not allowed",
			},
		},
		"bad_secret_vars_v3": {
			"manifest.yml",
			[]string{
				"field vars.0: variable identified as possible secret, secret parameter required to be set to true or false",
				"field vars.1: variable identified as possible secret, secret parameter required to be set to true or false",
			},
		},
		"bad_lifecycle": {
			"data_stream/test/lifecycle.yml",
			[]string{
				"field (root): Additional property max_age is not allowed",
			},
		},
		"bad_saved_object_tags": {
			"kibana/tags.yml",
			[]string{
				`field 0.asset_types.11: 0.asset_types.11 must be one of the following: "dashboard", "visualization", "search", "map", "lens", "index_pattern", "security_rule", "csp_rule_template", "alerting_rule_template", "slo_template", "ml_module", "osquery_pack_asset", "osquery_saved_query"`,
				`field 0.asset_types.12: 0.asset_types.12 must be one of the following: "dashboard", "visualization", "search", "map", "lens", "index_pattern", "security_rule", "csp_rule_template", "alerting_rule_template", "slo_template", "ml_module", "osquery_pack_asset", "osquery_saved_query"`,
				`field 1.asset_ids.1: Invalid type. Expected: string, given: integer`,
				`field 2: text is required`,
				`field 3: asset_types is required`,
			},
		},
		"bad_dotted_fields": {
			"manifest.yml",
			[]string{
				"field conditions: Additional property elastic.subscription is not allowed",
				"field conditions: Additional property kibana.version is not allowed",
			},
		},
		"bad_dangling_object_ids": {
			"kibana/dashboard/bad_dangling_object_ids-82273ffe-6acc-4f2f-bbee-c1004abba63d.json",
			[]string{
				`dangling reference found: bad_dangling_object_ids-8287a5d5-1576-4f3a-83c4-444e9058439c (search) (SVR00003)`,
			},
		},
		"kibana_legacy_visualizations": {
			"kibana/dashboard/kibana_legacy_visualizations-c36e9b90-596c-11ee-adef-4fe896364076.json",
			[]string{
				"\"Dashboard with mixed by-value visualizations\" contains legacy visualization: \"TSVB time series\" (timeseries, TSVB)",
				"\"Dashboard with mixed by-value visualizations\" contains legacy visualization: \"TSVB gauge\" (gauge, TSVB)",
				"\"Dashboard with mixed by-value visualizations\" contains legacy visualization: \"Aggs-based table\" (table, Aggs-based)",
				"\"Dashboard with mixed by-value visualizations\" contains legacy visualization: \"Aggs-based tag cloud\" (tagcloud, Aggs-based)",
				"\"Dashboard with mixed by-value visualizations\" contains legacy visualization: \"\" (heatmap, Aggs-based)",
				"\"Dashboard with mixed by-value visualizations\" contains legacy visualization: \"Timelion time series\" (timelion, Timelion)",
			},
		},
		"bad_provider_permissions": {
			"manifest.yml",
			[]string{
				`field provider_permissions.0: provider is required`,
			},
		},
		"bad_provider_permissions_missing_name": {
			"manifest.yml",
			[]string{
				`field provider_permissions.0.permissions.0: name is required`,
			},
		},
		"bad_provider_permissions_extra_field": {
			"manifest.yml",
			[]string{
				`field provider_permissions.0.permissions.0: Additional property resources is not allowed`,
			},
		},
		"bad_deployment_mode": {
			"manifest.yml",
			[]string{
				`field policy_templates.0.deployment_modes: Additional property default is not allowed`,
				`field policy_templates.0.inputs.0.vars.0.hide_in_deployment_modes.0: policy_templates.0.inputs.0.vars.0.hide_in_deployment_modes.0 must be one of the following: "agentless"`,
			},
		},
		"bad_deployment_mode_without_identities": {
			"manifest.yml",
			[]string{
				`field policy_templates.0.deployment_modes.agentless: organization is required`,
				`field policy_templates.0.deployment_modes.agentless: division is required`,
				`field policy_templates.0.deployment_modes.agentless: team is required`,
			},
		},
		"bad_deployment_mode_resources": {
			"manifest.yml",
			[]string{
				`field policy_templates.0.deployment_modes.agentless.resources.requests: Additional property disk is not allowed`,
			},
		},
		"bad_requires": {
			"manifest.yml",
			[]string{
				`field requires.content.0.package: Does not match pattern '^[a-z0-9_]+$'`,
				`field requires.input.0: version is required`,
				`field requires.input.1.version: version "^1.0.0" for package "filelog_otel" must be a valid semantic version, constraints are not allowed`,
			},
		},
		"bad_requires_old_version": {
			"manifest.yml",
			[]string{
				`field (root): Additional property requires is not allowed`,
			},
		},
		"bad_package_field_old_version": {
			"manifest.yml",
			[]string{
				`field policy_templates.0.inputs.0: type is required`,
				`field policy_templates.0.inputs.0: Additional property package is not allowed`,
			},
		},
		"bad_datastream_package_old_version": {
			"data_stream/logs/manifest.yml",
			[]string{
				`field streams.0: input is required`,
				`field streams.0: Additional property package is not allowed`,
			},
		},
		"bad_package_not_in_requires": {
			"manifest.yml",
			[]string{
				`policy_templates[0].inputs[0] references package "missing_package" which is not listed in requires section`,
			},
		},
		"bad_test_requires": {
			"_dev/test/config.yml",
			[]string{
				`policy.requires[0] references package "missing_package" which is not listed in manifest requires section`,
				`system.requires[0] package "sql_input" version "1.5.0" does not satisfy constraint "2.0.0"`,
			},
		},
		"bad_policy_ignore_fields": {
			"_dev/test/config.yml",
			[]string{
				"field system: Additional property ignore_fields is not allowed",
			},
		},
		"bad_input_dataset_vars": {
			"_dev/test/policy/test-vars.yml",
			[]string{
				`field vars.data_stream.dataset: Does not match pattern '^[a-zA-Z0-9]+[a-zA-Z0-9\._]*$'`,
			},
		},
		"bad_integration_dataset_vars": {
			"data_stream/datasets/_dev/test/system/test-vars-config.yml",
			[]string{
				`field vars.data_stream.dataset: Does not match pattern '^[a-zA-Z0-9]+[a-zA-Z0-9\._]*$'`,
				`field data_stream.vars.data_stream.dataset: Does not match pattern '^[a-zA-Z0-9]+[a-zA-Z0-9\._]*$'`,
			},
		},
		"bad_missing_capability_security_rules": {
			"manifest.yml",
			[]string{
				"found security rule assets in package but security capability is missing",
			},
		},
		"bad_policy_template_behavior": {
			"manifest.yml",
			[]string{
				"field policy_templates_behavior: policy_templates_behavior must be one of the following: \"all\"",
			},
		},
		"bad_configuration_links": {
			"manifest.yml",
			[]string{
				"field policy_templates.0.configuration_links: Array must have at least 1 items",
				"field policy_templates.1.configuration_links.0: url is required",
				"field policy_templates.1.configuration_links.1.url: Does not match pattern '^(http(s)?://|kbn:/)'",
				"field policy_templates.1.configuration_links.2.url: Does not match pattern '^(http(s)?://|kbn:/)'",
			},
		},
		"bad_required_vars": {
			"manifest.yml",
			[]string{
				`field policy_templates.0.inputs.0.required_vars.password.1: name is required`,
				`required var "api_key" in optional group is defined as always required`,
				`required var "password" in optional group is not defined`,
			},
		},
		"bad_required_vars_data_streams": {
			"data_stream/test/manifest.yml",
			[]string{
				`field streams.0.required_vars.empty_name.0: name is required`,
				`required var "api_key" in optional group is defined as always required`,
				`required var "password" in optional group is not defined`,
			},
		},
		"bad_var_groups_missing_var": {
			"manifest.yml",
			[]string{
				`var "non_existent_var" referenced in var_group "credential_type" option "direct_access_key" is not defined`,
			},
		},
		"bad_sections_undefined_ref": {
			"manifest.yml",
			[]string{
				`var "secret_access_key" references undefined section "nonexistent_section" in package root`,
			},
		},
		"bad_sections_duplicate_name": {
			"manifest.yml",
			[]string{
				`duplicate section name "auth_section" in package root`,
			},
		},
		"bad_var_groups_duplicate_name": {
			"manifest.yml",
			[]string{
				`duplicate option name "direct_access_key" in var_group "credential_type"`,
			},
		},
		"bad_var_groups_required_var_in_required_group": {
			"manifest.yml",
			[]string{
				`var "access_key_id" in required var_group "credential_type" should not have required: true (requirement is inferred from var_group)`,
			},
		},
		"bad_var_groups_required_var_in_optional_group": {
			"manifest.yml",
			[]string{
				`var "access_key_id" in non-required var_group "credential_type" should not have required: true (var_group is optional)`,
			},
		},
		"bad_agentless_release": {
			"manifest.yml",
			[]string{
				`policy template "test" sets agentless.release but agentless is the only deployment mode; use the package version to indicate maturity instead`,
			},
		},
		"bad_input_deployment_modes": {
			"manifest.yml",
			[]string{
				`field policy_templates.0.inputs.0.deployment_modes.0: policy_templates.0.inputs.0.deployment_modes.0 must be one of the following: "default", "agentless"`,
				`field policy_templates.0.inputs.1.deployment_modes: Array must have at least 1 items`,
				`field policy_templates.0.inputs.2.deployment_modes: array items[0,1] must be unique`,
				`input "test/metrics" in policy template "test" specifies unsupported deployment mode "invalid_mode"`,
				`input "test/system" in policy template "test" specifies unsupported deployment mode "agentless"`,
				`policy template "unsupported_modes" enables deployment mode "default" but no input supports this mode`,
			},
		},
		"bad_discovery_fields": {
			"manifest.yml",
			[]string{
				"field discovery.fields.0.name: Invalid type. Expected: string, given: integer",
				"field discovery.fields.1: name is required",
				"field discovery.fields.2: name is required",
				"field discovery.fields.2: Additional property value is not allowed",
				"field discovery.datasets.0.name: Invalid type. Expected: string, given: integer",
				"field discovery.datasets.1: Additional property foo is not allowed",
			},
		},
		"bad_input_otel_old_version": {
			"manifest.yml",
			[]string{
				"field policy_templates.0.input: Must not be present",
			},
		},
		"bad_input_profiles_non_otel": {
			"manifest.yml",
			[]string{
				"field policy_templates.0.input: policy_templates.0.input must be one of the following: \"otelcol\"",
			},
		},
		"bad_input_dynamic_signal_types_non_otel": {
			"manifest.yml",
			[]string{
				"policy template \"sample\": dynamic_signal_types is only allowed when input is 'otelcol', got 'logfile'",
			},
		},
		"bad_integration_dynamic_signal_types": {
			"manifest.yml",
			[]string{
				"field policy_templates.0: Additional property dynamic_signal_types is not allowed",
			},
		},
		"bad_integration_dynamic_signal_types_non_otel": {
			"manifest.yml",
			[]string{
				"policy template \"sample\": input type \"logfile\": dynamic_signal_types is only allowed when input is 'otelcol'",
			},
		},
		"bad_integration_otel_old_version": {
			"manifest.yml",
			[]string{
				"field policy_templates.0.inputs.0.type: Must not be present",
			},
		},
		"bad_integration_otel_suffix_with_input": {
			"data_stream/logs/manifest.yml",
			[]string{
				`use_otel_suffix is only allowed on data streams without inputs (inputs defined: "logfile"). If this data stream needs an input, use the otelcol input type instead, which already applies the .otel index pattern suffix (SVR00011)`,
			},
		},
		"bad_input_qualifier_ambiguous": {
			"manifest.yml",
			[]string{
				`policy template "nginx": input with type "otelcol" must have a name when multiple inputs of the same type are present (SVR00010)`,
			},
		},
		"bad_input_qualifier_old_version": {
			"manifest.yml",
			[]string{
				"field policy_templates.0.inputs.0.type: Must not be present",
				"field policy_templates.0.inputs.0: Additional property name is not allowed",
			},
		},
		"bad_input_dynamic_signal_types_old_version": {
			"manifest.yml",
			[]string{
				"field policy_templates.0: Additional property dynamic_signal_types is not allowed",
			},
		},
		"bad_input_dynamic_signal_type_with_type": {
			"manifest.yml",
			[]string{
				"policy template \"otel_logs\": type field must not be set when dynamic_signal_types is true",
			},
		},
		"bad_input_fleet_reserved_vars": {
			"manifest.yml",
			[]string{
				"package root vars: variable \"data_stream.dataset\" must only be declared at stream level",
				"policy template \"sample\": variable \"use_apm\" must be type \"bool\", got \"text\"",
				"policy template \"sample\": variable \"data_stream.dataset\" must be type \"text\", got \"bool\"",
			},
		},
		"bad_integration_fleet_reserved_vars": {
			"data_stream/sample/manifest.yml",
			[]string{
				"stream with input type \"otelcol\": variable \"use_apm\" must be type \"bool\", got \"text\"",
				"stream with input type \"otelcol\": variable \"use_apm\" must be \"traces\" data stream type or \"dynamic_signal_types: true\", got \"logs\" data stream type",
				"stream with input type \"logfile\": variable \"use_apm\" must be \"otelcol\" input, got \"logfile\"",
				"stream with input type \"logfile\": variable \"use_apm\" must be \"traces\" data stream type or \"dynamic_signal_types: true\", got \"logs\" data stream type",
				"stream with input type \"logfile\": variable \"data_stream.dataset\" must be type \"text\", got \"yaml\"",
			},
		},
		"bad_input_template_path": {
			"manifest.yml",
			[]string{
				"field policy_templates.0: template_path is required",
				"policy template \"sql_query\" references template_path \"\": template_path is required for input type packages",
			},
		},
		"bad_input_both_template_path": {
			"manifest.yml",
			[]string{
				"field policy_templates.0: Must not be present",
				"policy template \"sample\" references template_path \"input.yml.hbs\": template file not found",
			},
		},
		"bad_agent_version_v3": {
			"manifest.yml",
			[]string{
				"invalid agent.version condition: improper constraint: \"version\"",
			},
		},
		"bad_integration_stream_template_path": {
			"data_stream/datasets/manifest.yml",
			[]string{
				"data stream \"data_stream/datasets\" stream input \"logfile\": template file not found",
			},
		},
		"bad_integration_stream_template_path_default": {
			"data_stream/datasets/manifest.yml",
			[]string{
				"data stream \"data_stream/datasets\" stream input \"logfile\": template file not found",
			},
		},
		"bad_integration_input_template_path": {
			"manifest.yml",
			[]string{
				"policy template \"sample\": failed validation for policy input \"logfile\": template file not found",
			},
		},
		"bad_esql_view_content": {
			"elasticsearch/esql_view/view.yml",
			[]string{"field query: Invalid type. Expected: string, given: null"},
		},
		"bad_esql_view_integration": {
			"elasticsearch/esql_view/view.yml",
			[]string{"field query: Invalid type. Expected: string, given: null"},
		},
		"bad_esql_view_duplicate_name_integration": {
			"elasticsearch/esql_view/second.yml",
			[]string{`ES|QL view name "duplicate_view" is already defined in file "first.yml" (SVR00013)`},
		},
		"bad_esql_view_uppercase_name_integration": {
			"elasticsearch/esql_view/uppercase_name.yml",
			[]string{"field name: Does not match pattern '^[a-z0-9][a-z0-9_\\-]*$'"},
		},
		"bad_esql_view_leading_underscore_integration": {
			"elasticsearch/esql_view/leading_underscore.yml",
			[]string{"field name: Does not match pattern '^[a-z0-9][a-z0-9_\\-]*$'"},
		},
		"bad_esql_view_too_long_name_integration": {
			"elasticsearch/esql_view/too_long_name.yml",
			[]string{"field name: String length must be less than or equal to 255"},
		},
		"bad_esql_view_whitespace_query_integration": {
			"elasticsearch/esql_view/whitespace_query.yml",
			[]string{"query must not be empty or whitespace-only (SVR00013)"},
		},
		"bad_content_duplicate_tags": {
			"kibana/tags.yml",
			[]string{"duplicate tag name 'Tag One' found (SVR00007)"},
		},
		"bad_kibana_tag_duplicate": {
			"kibana/tag/bad_tag-security-solution-default.json",
			[]string{"tag name 'Security Solution' is already defined in tags.yml (SVR00007)"},
		},
		"deprecated_integration":              {},
		"deprecated_input":                    {},
		"deprecated_content":                  {},
		"deprecated_integration_policy_input": {},
		"deprecated_integration_policy":       {},
		"deprecated_integration_stream_var":   {},
		"good_migrate_from":                   {},
		"good_var_migrate_from":               {},
		"bad_migrate_from": {
			"manifest.yml",
			[]string{`field policy_templates.0.inputs.0: Additional property migrate_from is not allowed`},
		},
		"bad_var_migrate_from": {
			"data_stream/logs/manifest.yml",
			[]string{`field streams.0.vars.1: Additional property migrate_from is not allowed`},
		},
		"bad_var_migrate_from_scope": {
			"data_stream/logs/manifest.yml",
			[]string{`field streams.0.vars.1.migrate_from.scope: streams.0.vars.1.migrate_from.scope must be one of the following: "input", "stream"`},
		},
		"bad_deprecation_description": {
			"manifest.yml",
			[]string{"field deprecated.description: Invalid type. Expected: string, given: null"},
		},
		"bad_deprecation_since": {
			"manifest.yml",
			[]string{"field deprecated: since is required"},
		},
		"bad_deprecated_integration_policy_input": {
			"manifest.yml",
			[]string{"all inputs are deprecated but the integration package is not marked as deprecated"},
		},
		"good_deployer_system_benchmark": {},
		"bad_deployer_system_benchmark": {
			"_dev/benchmark/system/alert-benchmark.yml",
			[]string{
				"field deployer: deployer must be one of the following: \"docker\", \"tf\", \"k8s\"",
			},
		},
		"bad_deployer_system_test": {
			"data_stream/foo/_dev/test/system/test-default-config.yml",
			[]string{
				"field deployer: deployer must be one of the following: \"docker\", \"tf\", \"k8s\"",
			},
		},
		"bad_conditions_agent_version_v3_7": {
			"manifest.yml",
			[]string{
				"package-level conditions.agent.version is deprecated and disallowed since spec 3.7.0 (SVR00012)",
			},
		},
	}

	for pkgName, test := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			pkgRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", pkgName)
			errPrefix := fmt.Sprintf("file \"%s/%s\" is invalid: ", pkgRootPath, test.invalidPkgFilePath)

			errs := ValidateFromPath(pkgRootPath)
			if verrs, ok := errs.(specerrors.ValidationErrors); ok {
				filterConfig, err := specerrors.LoadConfigFilter(os.DirFS(pkgRootPath))
				if !errors.Is(err, os.ErrNotExist) {
					filter := specerrors.NewFilter(filterConfig)
					result, err := filter.Run(verrs)
					require.NoError(t, err)
					assert.Empty(t, result.UnusedProcessors, "There are unused exclusion checks in the validation.yml file")
					errs = result.Processed
				}
			}

			if test.expectedErrContains == nil {
				require.NoError(t, errs)
			} else {
				require.Error(t, errs)
				vErrs, ok := errs.(specerrors.ValidationErrors)
				if ok {
					assert.Len(t, errs, len(test.expectedErrContains))
					var errMessages []string
					for _, vErr := range vErrs {
						errMessages = append(errMessages, vErr.Error())
					}

					for _, expectedErrMessage := range test.expectedErrContains {
						expectedErr := errPrefix + expectedErrMessage
						require.Contains(t, errMessages, expectedErr)
					}
					return
				}
				require.Equal(t, errs.Error(), test.expectedErrContains[0])
			}
		})
	}
}

// Test_ValidateFromPath_badAlertRuleTemplatesV2 needs its own test because
// Test_ValidateFromPath expects every error in a package to come from one file,
// and this fixture has one invalid template per file.
func Test_ValidateFromPath_badAlertRuleTemplatesV2(t *testing.T) {
	pkgRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", "bad_alert_rule_templates_v2")
	expected := map[string]string{
		"invalid-kind.json":            "rule.kind must be alert or signal",
		"alert-without-lifecycle.json": "alert rules require recovery; alert rules require no_data",
		"signal-with-recovery.json":    "signal rules cannot set recovery or no_data",
		"v1-query-format.json":         "rule.query.format is not part of Alerting v2",
		"schedule-too-frequent.json":   "rule.schedule.every must be a duration from 5s to 365d",
		"unsupported-engine.json":      `unsupported alert template engine "v3"`,
	}
	requireTemplateErrors := func(t *testing.T, err error) {
		t.Helper()
		verrs, ok := err.(specerrors.ValidationErrors)
		require.True(t, ok, "expected validation errors, got %v", err)
		var messages []string
		for _, verr := range verrs {
			messages = append(messages, verr.Error())
			if strings.Contains(verr.Error(), "unsupported-engine.json") {
				require.Empty(t, verr.Code(), "unsupported engines must not be excludable")
			} else {
				require.Equal(t, specerrors.CodeAlertRuleTemplateValidation, verr.Code())
			}
		}
		require.Len(t, messages, len(expected), "one error per template: %v", messages)
		for file, want := range expected {
			found := false
			for _, message := range messages {
				if strings.Contains(message, file+`" is invalid: `) && strings.Contains(message, want) {
					found = true
				}
			}
			assert.True(t, found, "no error for %s containing %q in %v", file, want, messages)
		}
		filtered, err := specerrors.NewExcludeCheck(specerrors.CodeAlertRuleTemplateValidation).Process(verrs)
		require.NoError(t, err)
		require.Len(t, filtered.Processed, 1)
		assert.ErrorContains(t, filtered.Processed[0], `unsupported alert template engine "v3"`)
		assert.Len(t, filtered.Removed, len(expected)-1)
	}

	for _, mode := range []Mode{LegacyMode, SourceMode, BuildMode} {
		t.Run(string(mode), func(t *testing.T) {
			validator, err := New(mode)
			require.NoError(t, err)
			requireTemplateErrors(t, validator.ValidateFromPath(pkgRootPath))
		})
	}
	t.Run("zip", func(t *testing.T) {
		validator, err := New(LegacyMode)
		require.NoError(t, err)
		requireTemplateErrors(t, validator.ValidateFromZip(writePackageZip(t, pkgRootPath, "bad_alert_rule_templates_v2")))
	})
}

// Test_ValidateFromPath_alertRuleTemplatesV2FormatVersion checks that Alerting
// v2 templates are rejected before format_version 3.7.0, while classic
// templates in the same package are not.
func Test_ValidateFromPath_alertRuleTemplatesV2FormatVersion(t *testing.T) {
	pkgRootPath := filepath.Join(t.TempDir(), "good_alert_rule_templates_v2")
	require.NoError(t, os.CopyFS(pkgRootPath, os.DirFS(filepath.Join("..", "..", "..", "..", "test", "packages", "good_alert_rule_templates_v2"))))
	manifestPath := filepath.Join(pkgRootPath, "manifest.yml")
	manifest, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	manifest = []byte(strings.Replace(string(manifest), "format_version: 3.7.0", "format_version: 3.6.0", 1))
	require.NoError(t, os.WriteFile(manifestPath, manifest, 0o644))

	validator, err := New(LegacyMode)
	require.NoError(t, err)
	verrs, ok := validator.ValidateFromPath(pkgRootPath).(specerrors.ValidationErrors)
	require.True(t, ok)
	var messages []string
	for _, verr := range verrs {
		require.Empty(t, verr.Code())
		messages = append(messages, verr.Error())
	}
	require.Len(t, messages, 2, messages)
	filtered, err := specerrors.NewExcludeCheck(specerrors.CodeAlertRuleTemplateValidation).Process(verrs)
	require.NoError(t, err)
	assert.Len(t, filtered.Processed, len(verrs))
	for _, file := range []string{"alert-rule.json", "signal-rule.json"} {
		assert.True(t, slices.ContainsFunc(messages, func(message string) bool {
			return strings.Contains(message, file+`" is invalid: Alerting v2 rule templates (engine v2) require format_version 3.7.0 or later`)
		}), "no format_version error for %s in %v", file, messages)
	}
}

func Test_ValidateFromPath_alertRuleTemplateInvalidJSON(t *testing.T) {
	packageRoot := filepath.Join(t.TempDir(), "good_alert_rule_templates_v2")
	require.NoError(t, os.CopyFS(packageRoot, os.DirFS(filepath.Join("..", "..", "..", "..", "test", "packages", "good_alert_rule_templates_v2"))))
	templatePath := filepath.Join(packageRoot, "kibana", "alerting_rule_template", "alert-rule.json")
	require.NoError(t, os.WriteFile(templatePath, []byte(`{"id":"alert-rule",`), 0o644))

	requireJSONErrors := func(t *testing.T, err error) {
		t.Helper()
		validationErrors, ok := err.(specerrors.ValidationErrors)
		require.True(t, ok, "expected validation errors, got %v", err)
		require.NotEmpty(t, validationErrors)
		for _, validationError := range validationErrors {
			assert.Empty(t, validationError.Code())
			assert.ErrorContains(t, validationError, "unmarshalling JSON file failed")
			assert.ErrorContains(t, validationError, "alert-rule.json")
		}
		filtered, err := specerrors.NewExcludeCheck(specerrors.CodeAlertRuleTemplateValidation).Process(validationErrors)
		require.NoError(t, err)
		assert.Len(t, filtered.Processed, len(validationErrors))
		assert.Empty(t, filtered.Removed)
	}
	for _, mode := range []Mode{LegacyMode, SourceMode, BuildMode} {
		t.Run(string(mode), func(t *testing.T) {
			validator, err := New(mode)
			require.NoError(t, err)
			requireJSONErrors(t, validator.ValidateFromPath(packageRoot))
		})
	}
	t.Run("zip", func(t *testing.T) {
		validator, err := New(LegacyMode)
		require.NoError(t, err)
		requireJSONErrors(t, validator.ValidateFromZip(writePackageZip(t, packageRoot, "good_alert_rule_templates_v2")))
	})
}

func TestValidateItemNotAllowed(t *testing.T) {
	tests := map[string]map[string][]string{
		"wrong_kibana_filename": {
			"kibana/dashboard": []string{
				"b7e55b73-97cc-44fd-8555-d01b7e13e70d.json",
				"bad-ecs.json",
				"bad-foobar-ecs.json",
				"bad-Foobaz-ECS.json",
			},
			"kibana/map": []string{
				"06149856-cbc1-4988-a93a-815915c4408e.json",
				"another-package-map.json",
			},
			"kibana/search": []string{
				"691240b5-7ec9-4fd7-8750-4ef97944f960.json",
				"another-package-search.json",
			},
			"kibana/visualization": []string{
				"defa1bcc-1ab6-4069-adec-8c997b069a5e.json",
				"another-package-visualization.json",
			},
		},
		"bad_nested_knowledge_base": {
			"docs/knowledge_base": []string{
				"nested_dir",
				"file.txt",
			},
		},
		"bad_alert_rule_templates": {
			"kibana": []string{
				"alerting_rule_template",
			},
		},
		"bad_content_dev_deploy_variants": {
			"_dev": []string{
				"deploy",
			},
		},
	}

	for pkgName, invalidItemsPerFolder := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			requireErrorMessage(t, pkgName, invalidItemsPerFolder, "item [%s] is not allowed in folder [%s/%s]")
		})
	}
}

func TestValidateItemNotExpected(t *testing.T) {
	tests := map[string]map[string][]string{
		"docs_extra_files": {
			"docs": []string{
				".missing",
			},
		},
	}

	for pkgName, invalidItemsPerFolder := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			requireErrorMessage(t, pkgName, invalidItemsPerFolder, "item [%s] is not allowed in folder [%s/%s]")
		})
	}
}

func TestValidateBadKibanaIDs(t *testing.T) {
	tests := map[string]map[string][]string{
		"bad_kibana_ids": {
			"kibana/dashboard": []string{
				"bad_kibana_ids-bar-baz.json",
			},
			"kibana/security_rule": []string{
				"bad_kibana_ids-bar-baz.json",
			},
		},
	}

	for pkgName, invalidItemsPerFolder := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			pkgRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", pkgName)

			errs := ValidateFromPath(pkgRootPath)
			require.Error(t, errs)
			vErrs, ok := errs.(specerrors.ValidationErrors)
			require.True(t, ok)

			var errMessages []string
			for _, vErr := range vErrs {
				errMessages = append(errMessages, vErr.Error())
			}

			var c int
			for itemFolder, invalidItems := range invalidItemsPerFolder {
				for _, invalidItem := range invalidItems {
					objectFilePath := path.Join(pkgRootPath, itemFolder, invalidItem)
					expected := fmt.Sprintf("kibana object file [%s] defines non-matching ID", objectFilePath)

					var found bool
					for _, e := range errMessages {
						if strings.HasPrefix(e, expected) {
							found = true
						}
					}
					require.True(t, found, "Missing item: "+expected)
					c++
				}
			}
			require.Equal(t, c, len(errMessages))
		})
	}
}

func TestValidateBadRuleIDs(t *testing.T) {
	tests := map[string]string{
		"bad_rule_ids": "kibana object ID [saved_object_id] should start with rule ID [rule_id]",
	}

	for pkgName, expectedError := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			errs := ValidateFromPath(filepath.Join("..", "..", "..", "..", "test", "packages", pkgName))
			require.Error(t, errs)
			vErrs, ok := errs.(specerrors.ValidationErrors)
			require.True(t, ok)

			var errMessages []string
			for _, vErr := range vErrs {
				errMessages = append(errMessages, vErr.Error())
			}
			require.Contains(t, errMessages, expectedError)
		})
	}
}

func TestValidateMissingRequiredFields(t *testing.T) {
	tests := map[string][]string{
		"good":       {},
		"good_v2":    {},
		"good_input": {},
		"missing_required_fields": {
			`expected type "constant_keyword" for required field "data_stream.dataset", found "keyword" in "../../../../test/packages/missing_required_fields/data_stream/foo/fields/base-fields.yml"`,
			`expected field "data_stream.type" with type "constant_keyword" not found in datastream "foo"`,
			// `expected field "data_stream.namespace" with type "constant_keyword" not found in transform "good_example_abc_1"`,
			// `expected type "date" for required field "@timestamp", found "long" in "../../../../test/packages/missing_required_fields/elasticsearch/transform/good_example_abc_1/fields/base-fields.yml"`,
		},
		"missing_required_fields_input": {
			`expected type "constant_keyword" for required field "data_stream.dataset", found "keyword" in "../../../../test/packages/missing_required_fields_input/fields/base-fields.yml"`,
			`expected field "data_stream.type" with type "constant_keyword" not found`,
		},
	}

	for pkgName, expectedErrors := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			pkgRootPath := path.Join("..", "..", "..", "..", "test", "packages", pkgName)
			err := ValidateFromPath(pkgRootPath)
			if len(expectedErrors) == 0 {
				assert.NoError(t, err)
				return
			}
			assert.Error(t, err)

			errs, ok := err.(specerrors.ValidationErrors)
			require.True(t, ok)
			assert.Len(t, errs, len(expectedErrors))

			for _, expectedError := range expectedErrors {
				found := false
				for _, foundError := range errs {
					if foundError.Error() == expectedError {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error: %q (%v)", expectedError, errs)
				}
			}
		})
	}
}

func TestValidateVersionIntegrity(t *testing.T) {
	tests := map[string]string{
		"inconsistent_version": "current manifest version doesn't have changelog entry",
		"same_version_twice":   "versions in changelog must be unique, found at least two same versions (0.0.2)",
	}

	for pkgName, expectedErrorMessage := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			errs := ValidateFromPath(filepath.Join("..", "..", "..", "..", "test", "packages", pkgName))
			require.Error(t, errs)
			vErrs, ok := errs.(specerrors.ValidationErrors)
			require.True(t, ok)

			var errMessages []string
			for _, vErr := range vErrs {
				errMessages = append(errMessages, vErr.Error())
			}
			require.Contains(t, errMessages, expectedErrorMessage)
		})
	}
}

func TestValidateDuplicatedFields(t *testing.T) {
	tests := map[string][]string{
		"good":       {},
		"good_v2":    {},
		"good_input": {},
		"bad_duplicated_fields": {
			"field \"event.dataset\" is defined multiple times for data stream \"wrong\", found in: ../../../../test/packages/bad_duplicated_fields/data_stream/wrong/fields/base-fields.yml, ../../../../test/packages/bad_duplicated_fields/data_stream/wrong/fields/ecs.yml",
			"field \"field1\" is defined multiple times for transform \"good_example_abc_1\", found in: ../../../../test/packages/bad_duplicated_fields/elasticsearch/transform/good_example_abc_1/fields/fields.yml, ../../../../test/packages/bad_duplicated_fields/elasticsearch/transform/good_example_abc_1/fields/more-fields.yml",
		},
		"bad_duplicated_fields_input": {
			"field \"event.dataset\" is defined multiple times, found in: ../../../../test/packages/bad_duplicated_fields_input/fields/base-fields.yml, ../../../../test/packages/bad_duplicated_fields_input/fields/ecs.yml",
		},
	}

	for pkgName, expectedErrorMessages := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			errs := ValidateFromPath(path.Join("..", "..", "..", "..", "test", "packages", pkgName))
			if len(expectedErrorMessages) == 0 {
				assert.NoError(t, errs)
				return
			}
			require.Error(t, errs)
			vErrs, ok := errs.(specerrors.ValidationErrors)
			require.True(t, ok)

			assert.Len(t, vErrs, len(expectedErrorMessages))

			for _, expectedError := range expectedErrorMessages {
				found := false
				for _, foundError := range vErrs {
					if foundError.Error() == expectedError {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error: %q (%v)", expectedError, errs)
				}
			}
		})
	}
}

func TestValidateMinimumKibanaVersions(t *testing.T) {
	tests := map[string][]string{
		"good":       {},
		"good_input": {},
		"good_v2":    {},
		"custom_logs": {
			"conditions.kibana.version must be ^8.8.0 or greater for non experimental input packages (version > 1.0.0)",
		},
		"httpjson_input": {
			"conditions.kibana.version must be ^8.8.0 or greater for non experimental input packages (version > 1.0.0)",
		},
		"sql_input": {
			"conditions.kibana.version must be ^8.8.0 or greater for non experimental input packages (version > 1.0.0)",
		},
		"bad_runtime_kibana_version": {
			"conditions.kibana.version must be ^8.10.0 or greater to include runtime fields",
		},
	}

	for pkgName, expectedErrorMessages := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			err := ValidateFromPath(path.Join("..", "..", "..", "..", "test", "packages", pkgName))
			if len(expectedErrorMessages) == 0 {
				assert.NoError(t, err)
				return
			}
			assert.Error(t, err)

			errs, ok := err.(specerrors.ValidationErrors)
			require.True(t, ok)
			assert.Len(t, errs, len(expectedErrorMessages))

			for _, expectedError := range expectedErrorMessages {
				found := false
				for _, foundError := range errs {
					if foundError.Error() == expectedError {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error: %q, found: %q", expectedError, errs)
				}
			}
		})
	}
}

func TestValidateWarnings(t *testing.T) {
	t.Setenv("PACKAGE_SPEC_WARNINGS_AS_ERRORS", "true")

	tests := map[string][]string{
		"good":    {},
		"good_v2": {},
		"good_v3": {},
		"warn_conditions_agent_version": {
			"package-level conditions.agent.version is deprecated and disallowed since spec 3.7.0 (SVR00012)",
		},
		"visualizations_by_reference": {
			"references found in dashboard kibana/dashboard/visualizations_by_reference-82273ffe-6acc-4f2f-bbee-c1004abba63d.json: visualizations_by_reference-5e1a01ff-6f9a-41c1-b7ad-326472db42b6 (visualization), visualizations_by_reference-8287a5d5-1576-4f3a-83c4-444e9058439b (lens) (SVR00004)",
		},
		"bad_saved_object_tags_kibana_version": {
			"conditions.kibana.version must be ^8.10.0 or greater to include saved object tags file: kibana/tags.yml (SVR00005)",
		},
		"bad_readme_structure": {
			"missing required section 'Overview' in file 'README_part1.md'\nmissing required section 'How do I deploy this integration?' in file 'README_part2.md'",
		},
		"good_readme_structure": {},
	}

	for pkgName, expectedWarnContains := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			pkgRootPath := path.Join("..", "..", "..", "..", "test", "packages", pkgName)

			errs := ValidateFromFS(pkgRootPath, linkedfiles.NewFS(pkgRootPath, os.DirFS(pkgRootPath)))
			if len(expectedWarnContains) == 0 {
				require.NoError(t, errs)
			} else {
				require.Error(t, errs)
				vErrs, ok := errs.(specerrors.ValidationErrors)
				if ok {
					require.Len(t, errs, len(expectedWarnContains))
					var warnMessages []string
					for _, vErr := range vErrs {
						warnMessages = append(warnMessages, vErr.Error())
					}

					for _, expectedWarnMessage := range expectedWarnContains {
						require.Contains(t, warnMessages, expectedWarnMessage)
					}
					return
				}
				require.Equal(t, errs.Error(), expectedWarnContains[0])
			}
		})
	}
}

func TestValidateExternalFieldsWithoutDevFolder(t *testing.T) {
	pkgName := "bad_external_without_dev_build"
	tests := []struct {
		title               string
		invalidPkgFilePath  string
		buildFileContents   string
		expectedErrContains []string
	}{
		{
			"valid definition",
			"data_stream/foo/fields/ecs.yml",
			"dependencies:\n  ecs:\n    reference: git@v8.6.0\n",
			[]string{},
		},
		{
			"build file not exist",
			"data_stream/foo/fields/ecs.yml",
			"",
			[]string{
				"field container.id with external key defined (\"ecs\") but no _dev/build/build.yml found",
			},
		},
		{
			"ecs not defined",
			"data_stream/foo/fields/ecs.yml",
			"dependencies: {}\n",
			[]string{
				"field container.id with external key defined (\"ecs\") but no definition found for it (_dev/build/build.yml)",
			},
		},
	}

	pkgRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", pkgName)

	for _, test := range tests {
		t.Run(test.title, func(t *testing.T) {
			t.Parallel()
			tempDir := t.TempDir()

			devFolderPath := filepath.Join(tempDir, "_dev")
			buildFolderPath := filepath.Join(devFolderPath, "build")
			buildFilePath := filepath.Join(buildFolderPath, "build.yml")

			errPrefix := fmt.Sprintf("file \"%s/%s\" is invalid: ", tempDir, test.invalidPkgFilePath)

			err := cp.Copy(pkgRootPath, tempDir)
			require.NoError(t, err)

			err = os.RemoveAll(devFolderPath)
			require.NoError(t, err)

			if test.buildFileContents != "" {
				err := os.MkdirAll(buildFolderPath, 0755)
				require.NoError(t, err)

				err = os.WriteFile(buildFilePath, []byte(test.buildFileContents), 0644)
				require.NoError(t, err)
			}

			errs := ValidateFromPath(tempDir)
			if len(test.expectedErrContains) == 0 {
				require.NoError(t, errs)
			} else {
				require.Error(t, errs)
				vErrs, ok := errs.(specerrors.ValidationErrors)
				if ok {
					require.Len(t, errs, len(test.expectedErrContains))
					var errMessages []string
					for _, vErr := range vErrs {
						errMessages = append(errMessages, vErr.Error())
					}

					for _, expectedErrMessage := range test.expectedErrContains {
						expectedErr := errPrefix + expectedErrMessage
						require.Contains(t, errMessages, expectedErr)
					}
					return
				}
				require.Equal(t, errs.Error(), test.expectedErrContains[0])
			}
		})
	}
}

func TestValidateRoutingRules(t *testing.T) {
	tests := map[string][]string{
		"good":    {},
		"good_v2": {},
		"bad_routing_rules": {
			`routing rules defined in data stream "rules" but dataset field is missing: dataset field is required in manifest for data stream "rules"`,
		},
		"bad_routing_rules_wrong_spec": {
			`item [routing_rules.yml] is not allowed in folder [../../../../test/packages/bad_routing_rules_wrong_spec/data_stream/rules]`,
		},
		"bad_routing_rules_missing_if": {
			`file "../../../../test/packages/bad_routing_rules_missing_if/data_stream/rules/routing_rules.yml" is invalid: field 0.rules.0: if is required`,
		},
		"bad_routing_rules_missing_target_dataset": {
			`file "../../../../test/packages/bad_routing_rules_missing_target_dataset/data_stream/rules/routing_rules.yml" is invalid: field 0.rules.0: target_dataset is required`,
		},
	}

	for pkgName, expectedErrorMessages := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			err := ValidateFromPath(path.Join("..", "..", "..", "..", "test", "packages", pkgName))
			if len(expectedErrorMessages) == 0 {
				assert.NoError(t, err)
				return
			}
			assert.Error(t, err)

			errs, ok := err.(specerrors.ValidationErrors)
			require.True(t, ok)
			assert.Len(t, errs, len(expectedErrorMessages))

			for _, foundError := range errs {
				require.Contains(t, expectedErrorMessages, foundError.Error())
			}
		})
	}
}

func TestValidateIngestPipelines(t *testing.T) {
	tests := map[string]map[string][]string{
		"good_v3":                         {},
		"skip_pipeline_rename_validation": {},
		"bad_ingest_pipeline": {
			"test": []string{
				"field processors.1: Additional property reroute is not allowed",
				"field processors.2.foreach.processor: Additional property paint is not allowed",
			},
			"bad_rename_message": []string{
				"field processors.1.rename: rename \"message\" to \"event.original\" processor requires if: 'ctx.event?.original == null' (JSE00001)",
				"field processors.0: rename \"message\" to \"event.original\" processor requires remove \"message\" processor (JSE00001)",
			},
			"bad_rename_message_2": []string{
				"field processors.2.remove.field: rename \"message\" to \"event.original\" processor requires remove \"message\" processor (JSE00001)",
				"field processors.2.remove.if: rename \"message\" to \"event.original\" processor requires remove \"message\" processor with if: 'ctx.event?.original != null' (JSE00001)",
			},
		},
		"bad_pipeline_tags": {
			"example": []string{
				"set processor at line 4 missing required tag (SVR00006)",
				"set processor at line 15 has duplicate tag value: \"set_sample_field\"",
			},
		},
		"bad_pipeline_on_failure": {
			"missing": []string{
				`pipeline on_failure handler must set event.kind to "pipeline_error" (SVR00008)`,
				`pipeline on_failure handler must set error.message (SVR00009)`,
			},
			"incorrect": []string{
				`pipeline on_failure handler must set event.kind to "pipeline_error" (SVR00008)`,
				`pipeline on_failure error.message must include "_ingest.on_failure_processor_type" (SVR00009)`,
				`pipeline on_failure error.message must include "_ingest.on_failure_processor_tag" (SVR00009)`,
				`pipeline on_failure error.message must include "_ingest.on_failure_message" (SVR00009)`,
				`pipeline on_failure error.message must include "_ingest.pipeline" (SVR00009)`,
			},
		},
	}

	for pkgName, pipelines := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			pkgRootPath := path.Join("..", "..", "..", "..", "test", "packages", pkgName)
			var allErrorMessages []string
			for pipeline, expectedErrorMessages := range pipelines {
				pipelineFilePath := path.Join(pkgRootPath, "data_stream", pipeline, "elasticsearch", "ingest_pipeline", "default.yml")
				errPrefix := fmt.Sprintf("file \"%s\" is invalid: ", pipelineFilePath)
				for _, errMsg := range expectedErrorMessages {
					allErrorMessages = append(allErrorMessages, errPrefix+errMsg)
				}
			}

			errs := ValidateFromPath(pkgRootPath)

			if verrs, ok := errs.(specerrors.ValidationErrors); ok {
				filterConfig, err := specerrors.LoadConfigFilter(os.DirFS(pkgRootPath))
				if !errors.Is(err, os.ErrNotExist) {
					filter := specerrors.NewFilter(filterConfig)
					result, err := filter.Run(verrs)
					require.NoError(t, err)
					errs = result.Processed
				}
			}

			if len(allErrorMessages) == 0 {
				require.NoError(t, errs)
			} else {
				require.Error(t, errs)
				vErrs, ok := errs.(specerrors.ValidationErrors)
				if ok {
					var errMessages []string
					for _, vErr := range vErrs {
						errMessages = append(errMessages, vErr.Error())
					}
					assert.Len(t, errs, len(allErrorMessages))
					for _, expectedErrMessage := range allErrorMessages {
						require.Contains(t, errMessages, expectedErrMessage)
					}
				}
			}
		})
	}
}

func TestValidateLogsDBColumnar(t *testing.T) {
	// Expected errors per package, keyed by the file they are reported against.
	tests := map[string]map[string][]string{
		"good_logsdb_columnar_opt_in":          {},
		"good_logsdb_columnar_stream_override": {},
		"good_logsdb_columnar_metrics_ignored": {},
		"bad_logsdb_columnar": {
			"data_stream/copy_to/fields/base-fields.yml": {
				`field "short_message": copy_to is not supported in columnar index modes, it prevents synthetic source reconstruction; use an ingest pipeline to copy the value instead`,
			},
			"data_stream/normalizer/fields/base-fields.yml": {
				`field "status": keyword normalizers other than lowercase are not supported in columnar index modes, they prevent synthetic source reconstruction; remove the normalizer or apply the transformation in an ingest pipeline`,
			},
			"data_stream/dynamic/fields/base-fields.yml": {
				`field "metadata": enabled: false is ignored in columnar index modes, which map the object's subfields dynamically; map the expected subfields, use flattened, or drop them in an ingest pipeline (SVR00016)`,
				`field "extra": dynamic: false is ignored in columnar index modes, which map unmapped subfields dynamically; map open-ended objects as flattened or enumerate their fields (SVR00016)`,
				`field "computed": dynamic: runtime is not supported in columnar index modes, which have no stored _source to load runtime fields from`,
			},
			"data_stream/runtime_field/fields/base-fields.yml": {
				`field "computed": mapping-level runtime fields are not supported in columnar index modes; compute the field in an ingest pipeline or use a search-request runtime field instead`,
			},
			"data_stream/store_true/fields/base-fields.yml": {
				`field "message": store: true is not supported in columnar index modes, which read every field from doc values`,
				`field "message.raw": store: true is not supported in columnar index modes, which read every field from doc values`,
			},
			"data_stream/nested_in_nested/fields/base-fields.yml": {
				`field "events.inner" is inside nested field "events": columnar index modes support only a single level of nesting`,
				`field "attributes.items" is inside nested field "attributes": columnar index modes support only a single level of nesting`,
				`field "links": include_in_parent and include_in_root are not supported in columnar index modes; query the nested fields with a nested query instead`,
				`field "hops": include_in_parent and include_in_root are not supported in columnar index modes; query the nested fields with a nested query instead`,
			},
			"data_stream/index_sort/manifest.yml": {
				`index.sort field "message": field type is not supported in index.sort (type "text")`,
				`index.sort field "host.name": index sort fields must be defined in the data stream fields`,
				`index.sort does not include @timestamp; most queries filter on a time range, so sorting on it keeps time-range pruning effective (SVR00015)`,
			},
			"data_stream/index_mode/manifest.yml": {
				`elasticsearch.index_mode and elasticsearch.logsdb_columnar cannot both be set; logsdb_columnar only applies when index_mode is unset`,
			},
			"data_stream/non_logs/manifest.yml": {
				`elasticsearch.logsdb_columnar is only supported on logs data streams (data stream type is "metrics")`,
			},
		},
	}

	for pkgName, files := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			pkgRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", pkgName)
			var expectedErrMessages []string
			for file, messages := range files {
				errPrefix := fmt.Sprintf("file \"%s/%s\" is invalid: ", pkgRootPath, file)
				for _, message := range messages {
					expectedErrMessages = append(expectedErrMessages, errPrefix+message)
				}
			}

			errs := ValidateFromPath(pkgRootPath)
			if len(expectedErrMessages) == 0 {
				require.NoError(t, errs)
				return
			}
			require.Error(t, errs)
			vErrs, ok := errs.(specerrors.ValidationErrors)
			require.True(t, ok)

			var errMessages []string
			for _, vErr := range vErrs {
				errMessages = append(errMessages, vErr.Error())
			}
			assert.ElementsMatch(t, expectedErrMessages, errMessages)
		})
	}

	t.Run("SVR00016_can_be_excluded_via_validation_config", func(t *testing.T) {
		packageRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", "bad_logsdb_columnar")
		errs := ValidateFromPath(packageRootPath)
		validationErrs, ok := errs.(specerrors.ValidationErrors)
		require.True(t, ok)

		filter := specerrors.NewFilter(&specerrors.ConfigFilter{
			Errors: specerrors.Processors{
				ExcludeChecks: []string{"SVR00016"},
			},
		})
		result, err := filter.Run(validationErrs)
		require.NoError(t, err)
		assert.Empty(t, result.UnusedProcessors)
		require.Error(t, result.Removed)
		assert.Contains(t, result.Removed.Error(), "(SVR00016)")
		assert.NotContains(t, result.Processed.Error(), "(SVR00016)")
		// dynamic: runtime is rejected by Elasticsearch and stays a hard error.
		assert.Contains(t, result.Processed.Error(), "dynamic: runtime is not supported")
	})

	t.Run("SVR00015_can_be_excluded_via_validation_config", func(t *testing.T) {
		packageRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", "bad_logsdb_columnar")
		errs := ValidateFromPath(packageRootPath)
		validationErrs, ok := errs.(specerrors.ValidationErrors)
		require.True(t, ok)

		filter := specerrors.NewFilter(&specerrors.ConfigFilter{
			Errors: specerrors.Processors{
				ExcludeChecks: []string{"SVR00015"},
			},
		})
		result, err := filter.Run(validationErrs)
		require.NoError(t, err)
		assert.Empty(t, result.UnusedProcessors)
		require.Error(t, result.Removed)
		assert.Contains(t, result.Removed.Error(), "(SVR00015)")
		assert.NotContains(t, result.Processed.Error(), "(SVR00015)")
	})
}

func TestValidateWorkflows(t *testing.T) {
	pkgRootPath := path.Join("..", "..", "..", "..", "test", "packages", "bad_workflow_integration")
	workflowsPath := path.Join(pkgRootPath, "kibana", "workflow")

	invalidWorkflows := map[string][]string{
		"bad_workflow_integration-missing-steps.yml": {
			"field (root): steps is required",
		},
		"bad_workflow_integration-empty-steps.yml": {
			"field steps: Array must have at least 1 items",
		},
		"bad_workflow_integration-invalid-step.yml": {
			"field steps.0: type is required",
		},
		"bad_workflow_integration-invalid-trigger.yml": {
			"field triggers.0: type is required",
		},
		"bad_workflow_integration-missing-enabled.yml": {
			"field (root): enabled is required",
		},
		"bad_workflow_integration-enabled.yml": {
			"field enabled: enabled must be one of the following: false",
		},
		"bad_workflow_integration-non-ascii-name.yml": {
			"field name: Does not match pattern '[A-Za-z0-9]'",
		},
	}

	expectedErrors := []string{
		fmt.Sprintf("item [bad_workflow_integration-invalid_filename.yml] is not allowed in folder [%s]", workflowsPath),
	}
	for file, errMsgs := range invalidWorkflows {
		errPrefix := fmt.Sprintf("file \"%s\" is invalid: ", path.Join(workflowsPath, file))
		for _, errMsg := range errMsgs {
			expectedErrors = append(expectedErrors, errPrefix+errMsg)
		}
	}

	errs := ValidateFromPath(pkgRootPath)
	require.Error(t, errs)
	vErrs, ok := errs.(specerrors.ValidationErrors)
	require.True(t, ok)

	var errMessages []string
	for _, vErr := range vErrs {
		errMessages = append(errMessages, vErr.Error())
	}
	for _, expectedErr := range expectedErrors {
		assert.Contains(t, errMessages, expectedErr)
	}
	assert.Len(t, errMessages, len(expectedErrors))
}

func TestValidateForbiddenDataStreamName(t *testing.T) {
	testPackagesPath := path.Join("..", "..", "..", "..", "test", "packages")
	pkgPath := path.Join(testPackagesPath, "bad_data_stream_name")
	err := ValidateFromPath(pkgPath)
	require.Error(t, err)

	expectedErrorMessages := []string{
		fmt.Sprintf(`item [integration] is not allowed in folder [%s]`, path.Join(pkgPath, "data_stream")),
	}
	errs, ok := err.(specerrors.ValidationErrors)
	require.True(t, ok)
	assert.Len(t, errs, len(expectedErrorMessages))

	for _, foundError := range errs {
		assert.Contains(t, expectedErrorMessages, foundError.Error())
	}
}

func TestLinksAreBlocked(t *testing.T) {
	err := ValidateFromFS("test-package", newMockFS().WithLink())
	errs, ok := err.(specerrors.ValidationErrors)
	require.True(t, ok)
	for _, err := range errs {
		// we want at least one error indicating links are blocked
		if errors.Is(err, linkedfiles.ErrUnsupportedLinkFile) {
			return
		}
	}
	t.Error("links should not be allowed in package")
}

func TestValidateHandlebarsFiles(t *testing.T) {
	tests := map[string]string{
		"bad_input_hbs":                    "invalid handlebars template: error validating agent/input/input.yml.hbs: Parse error on line 10:\nExpecting OpenEndBlock, got: 'EOF'",
		"bad_integration_hbs":              "invalid handlebars template: error validating data_stream/foo/agent/stream/filestream.yml.hbs: Parse error on line 43:\nExpecting OpenEndBlock, got: 'EOF'",
		"bad_integration_hbs_linked":       "invalid handlebars template: error validating ../bad_integration_hbs/data_stream/foo/agent/stream/filestream.yml.hbs: Parse error on line 43:\nExpecting OpenEndBlock, got: 'EOF'",
		"bad_integration_hbs_semver_patch": `invalid semverSatisfies condition: error validating data_stream/foo/agent/stream/filestream.yml.hbs: line 5: version constraint "^9.4.4" uses a patch-level version (9.4.4); Fleet evaluates _meta.agent.version as <major>.<minor>.0, so use a major.minor boundary (e.g. ">=9.5.0" instead of ">=9.4.4")`,
	}

	for pkgName, expectedErrorMessage := range tests {
		t.Run(pkgName, func(t *testing.T) {
			t.Parallel()
			errs := ValidateFromPath(path.Join("..", "..", "..", "..", "test", "packages", pkgName))
			require.Error(t, errs)
			vErrs, ok := errs.(specerrors.ValidationErrors)
			require.True(t, ok)

			var errMessages []string
			for _, vErr := range vErrs {
				errMessages = append(errMessages, vErr.Error())
			}
			require.Contains(t, errMessages, expectedErrorMessage)
		})
	}
}

// requireErrorMessage is a helper function to validate the error messages
// for the given package name and invalid items per folder.
// It uses the legacy specification.
func requireErrorMessage(t *testing.T, pkgName string, invalidItemsPerFolder map[string][]string, expectedErrorMessage string) {
	pkgRootPath := filepath.Join("..", "..", "..", "..", "test", "packages", pkgName)

	errs := ValidateFromPath(pkgRootPath)
	require.Error(t, errs)
	vErrs, ok := errs.(specerrors.ValidationErrors)
	require.True(t, ok)

	var errMessages []string
	for _, vErr := range vErrs {
		errMessages = append(errMessages, vErr.Error())
	}

	var c int
	for itemFolder, invalidItems := range invalidItemsPerFolder {
		for _, invalidItem := range invalidItems {
			c++
			expected := fmt.Sprintf(expectedErrorMessage, invalidItem, pkgRootPath, itemFolder)
			require.Contains(t, errMessages, expected)
		}
	}
	require.Len(t, errs, c)
}

func TestLinksBehaviorAcrossModes(t *testing.T) {
	withLinks := path.Join("..", "..", "..", "..", "test", "packages", "with_links")

	t.Run("build_rejects_link_files", func(t *testing.T) {
		t.Parallel()

		v, err := New(BuildMode)
		require.NoError(t, err)
		err = v.ValidateFromPath(withLinks)
		require.Error(t, err)
		errs, ok := err.(specerrors.ValidationErrors)
		require.True(t, ok)
		require.ErrorContains(t, errs, ".link files are not allowed in built packages")
	})

	t.Run("source_accepts_link_files", func(t *testing.T) {
		t.Parallel()
		v, err := New(SourceMode)
		require.NoError(t, err)
		err = v.ValidateFromPath(withLinks)
		require.NoError(t, err)
	})

	t.Run("legacy_accepts_link_files", func(t *testing.T) {
		t.Parallel()
		v, err := New(LegacyMode)
		require.NoError(t, err)
		err = v.ValidateFromPath(withLinks)
		require.NoError(t, err)
	})

}

func TestNewValidator_RejectsInvalidMode(t *testing.T) {
	_, err := New(Mode("invalid"))
	require.Error(t, err)
}

func TestValidateFromFS_rejectsIncompatibleFS(t *testing.T) {
	withLinks := filepath.Join("..", "..", "..", "..", "test", "packages", "with_links")
	inner := os.DirFS(withLinks)

	t.Run("build_with_linked_fs", func(t *testing.T) {
		t.Parallel()
		v, err := New(BuildMode)
		require.NoError(t, err)
		err = v.ValidateFromFS(withLinks, linkedfiles.NewFS(withLinks, inner))
		require.Error(t, err)
		require.ErrorContains(t, err, "linked files are not supported in BuildMode")
	})

	t.Run("source_with_block_fs", func(t *testing.T) {
		t.Parallel()
		v, err := New(SourceMode)
		require.NoError(t, err)
		err = v.ValidateFromFS(withLinks, linkedfiles.NewBlockFS(inner))
		require.Error(t, err)
		require.ErrorContains(t, err, "block linked files are not supported in SourceMode")
	})

	t.Run("source_with_linked_fs", func(t *testing.T) {
		t.Parallel()
		v, err := New(SourceMode)
		require.NoError(t, err)
		err = v.ValidateFromFS(withLinks, linkedfiles.NewFS(withLinks, inner))
		require.NoError(t, err)
	})

	t.Run("build_with_block_fs", func(t *testing.T) {
		t.Parallel()
		v, err := New(BuildMode)
		require.NoError(t, err)
		err = v.ValidateFromFS("test-package", linkedfiles.NewBlockFS(newMockFS().Good()))
		if err != nil {
			require.NotContains(t, err.Error(), "linked files are not supported in BuildMode")
			require.NotContains(t, err.Error(), "block linked files are not supported in SourceMode")
		}
	})
}

func TestValidateFromFS_legacyPlainFSBlocksLinks(t *testing.T) {
	withLinks := filepath.Join("..", "..", "..", "..", "test", "packages", "with_links")

	t.Run("legacy_plain_fs_blocks_links", func(t *testing.T) {
		t.Parallel()
		v, err := New(LegacyMode)
		require.NoError(t, err)
		err = v.ValidateFromFS("test-package", newMockFS().WithLink())
		require.Error(t, err)
		errs, ok := err.(specerrors.ValidationErrors)
		require.True(t, ok)
		for _, e := range errs {
			if errors.Is(e, linkedfiles.ErrUnsupportedLinkFile) {
				return
			}
		}
		t.Error("links should not be allowed in package")
	})

	t.Run("legacy_linked_fs_accepts_links", func(t *testing.T) {
		t.Parallel()
		v, err := New(LegacyMode)
		require.NoError(t, err)
		err = v.ValidateFromFS(withLinks, linkedfiles.NewFS(withLinks, os.DirFS(withLinks)))
		require.NoError(t, err)
	})
}

func writePackageZip(t *testing.T, pkgDir, rootName string) string {
	t.Helper()

	zipPath := filepath.Join(t.TempDir(), rootName+".zip")
	f, err := os.Create(zipPath)
	require.NoError(t, err)

	zw := zip.NewWriter(f)
	err = filepath.WalkDir(pkgDir, func(walkPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(pkgDir, walkPath)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		name := filepath.ToSlash(filepath.Join(rootName, rel))
		if d.IsDir() {
			_, err = zw.Create(name + "/")
			return err
		}

		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(walkPath)
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	})
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	require.NoError(t, f.Close())
	return zipPath
}

func writeMalformedPackageZip(t *testing.T, rootNames ...string) string {
	t.Helper()

	zipPath := filepath.Join(t.TempDir(), "malformed.zip")
	f, err := os.Create(zipPath)
	require.NoError(t, err)

	zw := zip.NewWriter(f)
	for _, rootName := range rootNames {
		_, err = zw.Create(rootName + "/manifest.yml")
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	require.NoError(t, f.Close())
	return zipPath
}

func TestValidateFromZip_modeRestrictions(t *testing.T) {
	goodPkg := filepath.Join("..", "..", "..", "..", "test", "packages", "good")
	zipPath := writePackageZip(t, goodPkg, "good")

	t.Run("source_rejected", func(t *testing.T) {
		t.Parallel()
		v, err := New(SourceMode)
		require.NoError(t, err)
		err = v.ValidateFromZip(zipPath)
		require.Error(t, err)
		require.ErrorContains(t, err, "zip files are only supported in LegacyMode or BuildMode")
	})

	t.Run("legacy_allowed", func(t *testing.T) {
		t.Parallel()
		v, err := New(LegacyMode)
		require.NoError(t, err)
		err = v.ValidateFromZip(zipPath)
		require.NoError(t, err)
	})

	t.Run("build_allowed", func(t *testing.T) {
		t.Parallel()
		// Use the built fixture: source packages have _dev/ and external:ecs which
		// build mode rejects. good_built is the correct built-package counterpart.
		builtPkg := filepath.Join("..", "..", "..", "..", "test", "built_packages", "good_built")
		builtZipPath := writePackageZip(t, builtPkg, "good_built")
		v, err := New(BuildMode)
		require.NoError(t, err)
		err = v.ValidateFromZip(builtZipPath)
		require.NoError(t, err)
	})
}

func TestValidateFromZip_validatesPackage(t *testing.T) {
	goodPkg := filepath.Join("..", "..", "..", "..", "test", "packages", "good")

	t.Run("valid_zip", func(t *testing.T) {
		t.Parallel()
		zipPath := writePackageZip(t, goodPkg, "good")
		v, err := New(LegacyMode)
		require.NoError(t, err)
		require.NoError(t, v.ValidateFromZip(zipPath))
	})

	t.Run("no_root_directory", func(t *testing.T) {
		t.Parallel()
		zipPath := writeMalformedPackageZip(t)
		v, err := New(LegacyMode)
		require.NoError(t, err)
		err = v.ValidateFromZip(zipPath)
		require.Error(t, err)
		require.ErrorContains(t, err, "a single directory is expected in zip file, 0 found")
	})

	t.Run("multiple_root_directories", func(t *testing.T) {
		t.Parallel()
		zipPath := writeMalformedPackageZip(t, "pkg-a", "pkg-b")
		v, err := New(LegacyMode)
		require.NoError(t, err)
		err = v.ValidateFromZip(zipPath)
		require.Error(t, err)
		require.ErrorContains(t, err, "a single directory is expected in zip file, 2 found")
	})
}

func TestDeprecatedValidateFromZip(t *testing.T) {
	goodPkg := filepath.Join("..", "..", "..", "..", "test", "packages", "good")
	zipPath := writePackageZip(t, goodPkg, "good")

	err := ValidateFromZip(zipPath)
	require.NoError(t, err)
}

func TestWithWarningsAsErrors_option(t *testing.T) {
	pkgRootPath := path.Join("..", "..", "..", "..", "test", "packages", "visualizations_by_reference")
	fsys := linkedfiles.NewFS(pkgRootPath, os.DirFS(pkgRootPath))

	t.Run("option_overrides_env_false", func(t *testing.T) {
		t.Setenv("PACKAGE_SPEC_WARNINGS_AS_ERRORS", "false")
		v, err := New(LegacyMode, WithWarningsAsErrors(true))
		require.NoError(t, err)
		err = v.ValidateFromFS(pkgRootPath, fsys)
		require.Error(t, err)
		require.ErrorContains(t, err, "SVR00004")
	})

	t.Run("option_overrides_env_true", func(t *testing.T) {
		t.Setenv("PACKAGE_SPEC_WARNINGS_AS_ERRORS", "true")
		v, err := New(LegacyMode, WithWarningsAsErrors(false))
		require.NoError(t, err)
		err = v.ValidateFromFS(pkgRootPath, fsys)
		require.NoError(t, err)
	})
}

func TestBuildModeValidation(t *testing.T) {
	basePath := filepath.Join("..", "..", "..", "..", "test", "built_packages")
	tests := map[string]struct {
		expectedErrContains []string
	}{
		"good_built": {},
		"bad_built_external_ecs": {
			expectedErrContains: []string{"has external: ecs reference"},
		},
		"bad_built_missing_input": {
			// Caught by schema oneOf (input|package), not the semantic layer.
			expectedErrContains: []string{"streams.0: input is required"},
		},
		"bad_built_stream_package": {
			expectedErrContains: []string{"stream[0] has 'package:' which is source-only"},
		},
		"bad_built_policy_template_package": {
			expectedErrContains: []string{"input[0] has 'package:' which is source-only"},
		},
		"bad_built_fs_artifacts": {
			expectedErrContains: []string{
				"source-only folder is not allowed in build packages",
				".link files are not allowed in built packages",
			},
		},
	}

	for packageName, testCase := range tests {
		t.Run(packageName, func(t *testing.T) {
			t.Parallel()
			v, err := New(BuildMode)
			require.NoError(t, err)
			err = v.ValidateFromPath(filepath.Join(basePath, packageName))
			if len(testCase.expectedErrContains) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, expectedError := range testCase.expectedErrContains {
				require.ErrorContains(t, err, expectedError)
			}
		})
	}
}

// TestGroupFile verifies the group.yml definition added to integration, input and
// content packages. The fixtures are built packages: group.yml only exists once
// elastic-package has copied it from the parent group directory into each member
// package, which is why the file is declared with validationMode: build.
//
// Build mode checks the contents of the file and the build-only semantic rules.
// The source and legacy cases only cover how the build-only gate behaves.
func TestGroupFile(t *testing.T) {
	basePath := filepath.Join("..", "..", "..", "..", "test", "built_packages")

	assertValidation := func(t *testing.T, mode Mode, packageName string, expectedErrContains []string) {
		t.Helper()
		v, err := New(mode)
		require.NoError(t, err)
		err = v.ValidateFromPath(filepath.Join(basePath, packageName))
		if len(expectedErrContains) == 0 {
			require.NoError(t, err)
			return
		}
		require.Error(t, err)
		for _, expectedError := range expectedErrContains {
			require.ErrorContains(t, err, expectedError)
		}
	}

	buildTests := map[string][]string{
		// A valid group.yml in a built package of each type.
		"good_built_group":         nil,
		"good_built_input_group":   nil,
		"good_built_content_group": nil,
		// Each type gets a negative case too: the "good" fixtures alone would still
		// pass for integration and input, which allow additional contents.
		"bad_built_group": {
			"title is required",
			"Additional property unknown_key is not allowed",
			// The icon file exists, so only the img folder pattern can reject it.
			`field icons.0.src: Does not match pattern '^/img/[^/]+\.(png|svg|jpg|jpeg)$'`,
			`field icons.1: src is required`,
		},
		"bad_built_input_group": {
			"title is required",
			"Additional property unknown_key is not allowed",
			// The icon points at an existing directory under img. format
			// relative-path only checks that the target exists, so the image
			// extension in the pattern is what rejects it.
			`field icons.0.src: Does not match pattern '^/img/[^/]+\.(png|svg|jpg|jpeg)$'`,
			// The second icon matches the pattern but does not exist.
			`field icons.1.src: relative path is invalid, target doesn't exist`,
		},
		"bad_built_content_group": {
			"title is required",
			"Additional property unknown_key is not allowed",
			// Icons reuse the manifest icon definition, which rejects unknown keys.
			"field icons.0: Additional property unknown_icon_key is not allowed",
			// The fixture carries a group.yml without declaring a group, which
			// ValidateGroupFileRequiresGroupField rejects.
			`does not define the group it belongs to in the manifest`,
		},
	}
	for packageName, expectedErrContains := range buildTests {
		t.Run(packageName+"/"+string(BuildMode), func(t *testing.T) {
			t.Parallel()
			assertValidation(t, BuildMode, packageName, expectedErrContains)
		})
	}

	// A built package linted as if it were source must have its group.yml rejected.
	// Each package type declares group.yml in its own spec.yml, hence one case per
	// type. The gate rejects the file before reading it, so the bad fixtures would
	// only repeat the same error.
	sourceErrContains := []string{`group.yml": build-only file is not allowed in source packages`}
	for _, packageName := range []string{"good_built_group", "good_built_input_group", "good_built_content_group"} {
		t.Run(packageName+"/"+string(SourceMode), func(t *testing.T) {
			t.Parallel()
			assertValidation(t, SourceMode, packageName, sourceErrContains)
		})
	}

	// Legacy mode is never mode-gated, so it accepts group.yml whether or not the
	// package is built. That is the gap legacy leaves, not the wanted behaviour;
	// this case only records it.
	t.Run("good_built_group/"+string(LegacyMode), func(t *testing.T) {
		t.Parallel()
		assertValidation(t, LegacyMode, "good_built_group", nil)
	})
}

// TestSourceMode_BadEmbeddedEcs verifies that ValidateNoEmbeddedEcsInDynamicTemplates
// rejects the bad_embedded_ecs fixture when the validator runs in source mode.
// See test/packages/bad_embedded_ecs/data_stream/logs/manifest.yml for fixture details.
func TestSourceMode_BadEmbeddedEcs(t *testing.T) {
	pkgPath := filepath.Join("..", "..", "..", "..", "test", "packages", "bad_embedded_ecs")
	v, err := New(SourceMode)
	require.NoError(t, err)
	err = v.ValidateFromPath(pkgPath)
	require.Error(t, err)
	require.ErrorContains(t, err, "_embedded_ecs")
}

// TestLegacyPreservation_FromPath verifies that the bad_embedded_ecs fixture passes
// in legacy mode: the spec schema permits _embedded_ecs keys in dynamic_templates for
// built packages, and legacy mode does not run source-only semantic rules.
// See test/packages/bad_embedded_ecs/data_stream/logs/manifest.yml for fixture details.
func TestLegacyPreservation_FromPath(t *testing.T) {
	pkgPath := filepath.Join("..", "..", "..", "..", "test", "packages", "bad_embedded_ecs")
	v, err := New(LegacyMode)
	require.NoError(t, err)
	err = v.ValidateFromPath(pkgPath)
	require.NoError(t, err)
}

// TestLogsDBColumnarDynamicTemplateStore verifies that the 3.0.0+ JSON Schema forbids
// setting store in dynamic_templates across regular templates, _embedded_ecs templates,
// and multi-fields. BuildMode is used because _embedded_ecs keys are build-only.
func TestLogsDBColumnarDynamicTemplateStore(t *testing.T) {
	pkg := "good_logsdb_columnar_stream_override"
	root := filepath.Join(t.TempDir(), pkg)
	require.NoError(t, cp.Copy(filepath.Join("..", "..", "..", "..", "test", "packages", pkg), root))
	manifest := filepath.Join(root, "data_stream", "logs", "manifest.yml")
	data, err := os.ReadFile(manifest)
	require.NoError(t, err)
	require.NotRegexp(t, "(?m)^elasticsearch:", string(data))
	data = append(data, []byte(`
elasticsearch:
  index_template:
    mappings:
      dynamic_templates:
        - strings_as_keyword:
            match_mapping_type: string
            mapping:
              type: keyword
              store: true
        - _embedded_ecs-event_original:
            path_match: event.original
            mapping:
              type: keyword
              store: true
              fields:
                text:
                  type: match_only_text
                  store: true
`)...)
	require.NoError(t, os.WriteFile(manifest, data, 0644))

	v, err := New(BuildMode)
	require.NoError(t, err)
	err = v.ValidateFromPath(root)
	var errs specerrors.ValidationErrors
	require.ErrorAs(t, err, &errs)
	require.Len(t, errs, 3)
	require.ErrorContains(t, err, "dynamic_templates.0.strings_as_keyword.mapping: Additional property store is not allowed")
	require.ErrorContains(t, err, "dynamic_templates.1._embedded_ecs-event_original.mapping: Additional property store is not allowed")
	require.ErrorContains(t, err, "dynamic_templates.1._embedded_ecs-event_original.mapping.fields.text: Additional property store is not allowed")
}

func TestLogsDBColumnarFormatVersions(t *testing.T) {
	v, err := New(SourceMode)
	require.NoError(t, err)

	for _, pkg := range []string{"good_logsdb_columnar_opt_in", "good_logsdb_columnar_stream_override"} {
		for _, fv := range []string{"3.0.0", "3.0.2", "3.1.5", "3.4.0", "3.6.0", "3.7.2", "3.8.0"} {
			t.Run(pkg+"_fv_"+fv, func(t *testing.T) {
				root := filepath.Join(t.TempDir(), pkg)
				require.NoError(t, cp.Copy(filepath.Join("..", "..", "..", "..", "test", "packages", pkg), root))
				mfPath := filepath.Join(root, "manifest.yml")
				raw, readErr := os.ReadFile(mfPath)
				require.NoError(t, readErr)
				updated := strings.Replace(string(raw), "format_version: 3.7.2", "format_version: "+fv, 1)
				if fv != "3.7.2" {
					require.NotEqual(t, string(raw), updated)
				}
				require.NoError(t, os.WriteFile(mfPath, []byte(updated), 0644))
				require.NoError(t, v.ValidateFromPath(root))
			})
		}
	}

	for _, fv := range []string{"3.0.0", "3.0.2", "3.4.0"} {
		t.Run("rejects_columnar_violations_at_fv_"+fv, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "bad_old_fv")
			require.NoError(t, cp.Copy(filepath.Join("..", "..", "..", "..", "test", "packages", "good_logsdb_columnar_opt_in"), root))
			mfPath := filepath.Join(root, "manifest.yml")
			raw, readErr := os.ReadFile(mfPath)
			require.NoError(t, readErr)
			require.NoError(t, os.WriteFile(mfPath, []byte(strings.Replace(string(raw), "format_version: 3.7.2", "format_version: "+fv, 1)), 0644))

			fieldsDir := filepath.Join(root, "data_stream", "logs", "fields")
			require.NoError(t, os.MkdirAll(fieldsDir, 0755))
			fieldsPath := filepath.Join(fieldsDir, "fields.yml")
			fieldsBad := []byte("- name: bad_obj\n  type: object\n  enabled: false\n  description: bad\n")
			require.NoError(t, os.WriteFile(fieldsPath, fieldsBad, 0644))

			valErr := v.ValidateFromPath(root)
			var errs specerrors.ValidationErrors
			require.ErrorAs(t, valErr, &errs)
			require.ErrorContains(t, valErr, "enabled: false is ignored in columnar index modes")
		})
	}

	t.Run("rejects_logsdb_columnar_before_3.0.0", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "fv_2_9_0")
		require.NoError(t, cp.Copy(filepath.Join("..", "..", "..", "..", "test", "packages", "good_logsdb_columnar_stream_override"), root))
		mfPath := filepath.Join(root, "manifest.yml")
		raw, readErr := os.ReadFile(mfPath)
		require.NoError(t, readErr)
		updated := strings.Replace(string(raw), "format_version: 3.7.2", "format_version: 2.9.0", 1)
		updated = strings.Replace(updated, "elasticsearch:\n  logsdb_columnar: default", "elasticsearch.logsdb_columnar: default", 1)
		require.NoError(t, os.WriteFile(mfPath, []byte(updated), 0644))

		valErr := v.ValidateFromPath(root)
		var errs specerrors.ValidationErrors
		require.ErrorAs(t, valErr, &errs)
		require.Len(t, errs, 2)
		require.ErrorContains(t, errs[0], "field elasticsearch: Additional property logsdb_columnar is not allowed")
		require.ErrorContains(t, errs[1], "field elasticsearch: Additional property logsdb_columnar is not allowed")
	})
}
