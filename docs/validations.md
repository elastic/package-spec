# Validation Codes

| Validation          | Short description                     |
|---------------------|---------------------------------------|
| **[JSE][JSE00001]** | **JSON Schema Errors**                |
| [JSE00001]          | Rename message to event.original      |
| **[PSR][PSR00001]** | **Package Spec Rule**                 |
| [PSR00001]          | Non GA spec used in GA package        |
| [PSR00002]          | Prerelease feature used in GA package |
| **[SVR][SVR00001]** | **Semantic Validation Rules**         |
| [SVR00001]          | Dashboard with query but no filter    |
| [SVR00002]          | Dashboard without filter              |
| [SVR00003]          | Dangling object IDs                   |
| [SVR00004]          | Visualization by value                |
| [SVR00005]          | Minimum Kibana version                |
| [SVR00006]          | Processor tag is required             |
| [SVR00007]          | Kibana tag is duplicate               |
| [SVR00008]          | Pipeline failure handler must set event.kind    |
| [SVR00009]          | Pipeline failure handler must set error.message |
| [SVR00010]          | Integration input qualifier required            |
| [SVR00011]          | use_otel_suffix with an input defined |
| [SVR00012]          | Package-level agent.version condition           |
| [SVR00013]          | ES\|QL view definition is invalid               |
| [SVR00014]          | Alerting v2 rule template structure is invalid   |
| [SVR00015]          | Custom index.sort without @timestamp             |
| [SVR00016]          | Mapping ignored in columnar index modes          |

## JSE00001 - Rename message to event.original

[JSE00001]: #jse00001---rename-message-to-eventoriginal

**Available since [3.1.0](https://github.com/elastic/package-spec/releases/tag/v3.1.0)**

## PSR00001 - Non GA spec used in GA package

[PSR00001]: #psr00001---non-ga-spec-used-in-ga-package

**Available since [3.0.1](https://github.com/elastic/package-spec/releases/tag/v3.0.1)**

## PSR00002 - Prerelease feature used in GA package

[PSR00002]: #psr00002---prerelease-feature-used-in-ga-package

**Available since [3.0.0](https://github.com/elastic/package-spec/releases/tag/v3.0.0)**

## SVR00001 - Dashboard with query but no filter

[SVR00001]: #svr00001---dashboard-with-query-but-no-filter

**Available since [2.13.0](https://github.com/elastic/package-spec/releases/tag/v2.13.0)**

## SVR00002 - Dashboard without filter

[SVR00002]: #svr00002---dashboard-without-filter

**Available since [2.13.0](https://github.com/elastic/package-spec/releases/tag/v2.13.0)**

## SVR00003 - Dangling object IDs

[SVR00003]: #svr00003---dangling-object-ids

**Available since [2.13.0](https://github.com/elastic/package-spec/releases/tag/v2.13.0)**

## SVR00004 - Visualization by value

[SVR00004]: #svr00004---visualization-by-value

**Available since [3.0.0](https://github.com/elastic/package-spec/releases/tag/v3.0.0)**

## SVR00005 - Minimum Kibana version

[SVR00005]: #svr00005---minimum-kibana-version

**Available since [3.0.0](https://github.com/elastic/package-spec/releases/tag/v3.0.0)**

## SVR00006 - Processor tag is required

[SVR00006]: #svr00006---processor-tag-is-required

**Available since [3.6.0](https://github.com/elastic/package-spec/releases/tag/v3.6.0)**

Every processor in an ingest pipeline must include a unique tag, which is used to
annotate the processor in metrics and logs. Processors in the global pipeline
on_failure handler are excluded from this check.

```yaml
set:
  tag: set_event_category
  field: event.category
  value: [network]
```

## SVR00007 - Kibana tag is duplicate

[SVR00007]: #svr00007---kibana-tag-is-duplicate

**Available since [3.5.5](https://github.com/elastic/package-spec/releases/tag/v3.5.5)**

Kibana tags declared under `kibana/tags.yml` are duplicated or package tags under `kibana/tag` directory are sharing the same id.

## SVR00008 - Pipeline failure handler must set event.kind

[SVR00008]: #svr00008---pipeline-failure-handler-must-set-eventkind

**Available since [3.6.0](https://github.com/elastic/package-spec/releases/tag/v3.6.0)**

The global on_failure handler for an ingest pipeline must set `event.kind` to
`pipeline_error`. This value indicates that an error occurred during the
ingestion of this event, and that event data may be missing, inconsistent,
or incorrect.

```yaml
on_failure:
  - set:
      field: event.kind
      value: pipeline_error
```

## SVR00009 - Pipeline failure handler must set error.message

[SVR00009]: #svr00009---pipeline-failure-handler-must-set-errormessage

**Available since [3.6.0](https://github.com/elastic/package-spec/releases/tag/v3.6.0)**

The global on_failure handler for an ingest pipeline must set or append to
`error.message` and the value must include the following:

- `_ingest.on_failure_processor_type`
- `_ingest.on_failure_processor_tag`
- `_ingest.on_failure_message`
- `_ingest.pipeline`

In cases where more than one `error.message` value is expected or could occur,
the `append` processor should be used.

```yaml
on_failure:
  - append:
      field: error.message
      value: >-
        Processor '{{{ _ingest.on_failure_processor_type }}}'
        with tag '{{{ _ingest.on_failure_processor_tag }}}'
        in pipeline '{{{ _ingest.pipeline }}}'
        failed with message '{{{ _ingest.on_failure_message }}}'
```

```yaml
on_failure:
  - set:
      field: error.message
      value: >-
        Processor '{{{ _ingest.on_failure_processor_type }}}'
        with tag '{{{ _ingest.on_failure_processor_tag }}}'
        in pipeline '{{{ _ingest.pipeline }}}'
        failed with message '{{{ _ingest.on_failure_message }}}'
```

## SVR00010 - Inputs of the same type must be named

[SVR00010]: #svr00010---inputs-of-the-same-type-must-be-named

**Available since [3.6.1](https://github.com/elastic/package-spec/releases/tag/v3.6.1)**

When a policy template declares more than one input of the same `type`, every one of
them must have a `name`. Data streams refer to inputs by type, so without names Fleet
cannot tell which of the inputs a stream belongs to. This is common with `otelcol`.

```yaml
policy_templates:
  - name: nginx
    inputs:
      - type: otelcol
        name: nginx_metrics
        title: Nginx metrics
      - type: otelcol
        name: nginx_logs
        title: Nginx logs
```

## SVR00011 - use_otel_suffix with an input defined

[SVR00011]: #svr00011---use_otel_suffix-with-an-input-defined

**Available since [3.7.0](https://github.com/elastic/package-spec/releases/tag/v3.7.0)**

This check is not limited to `format_version` 3.7.0.

`use_otel_suffix` may be set to true only on a data stream that does not define
stream inputs. Data streams that need an agent input should use the `otelcol`
input type, which already applies the `.otel` index pattern suffix.

## SVR00012 - Package-level agent.version condition

[SVR00012]: #svr00012---package-level-agentversion-condition

**Available since [3.6.7](https://github.com/elastic/package-spec/releases/tag/v3.6.7)** (warning)
**Promoted to error since [3.7.0](https://github.com/elastic/package-spec/releases/tag/v3.7.0)**

A package declared `conditions.agent.version` at the package level. This field is deprecated.

Unlike `conditions.kibana.version`, which gates stack installation, `conditions.agent.version`
feeds Fleet's version-specific policies. Agents below the specified constraint receive a rendered
policy with the integration configuration omitted, which silently breaks rolling upgrades and
rollbacks where a single policy must work across multiple agent versions simultaneously.

Instead, keep a single package version that is compatible with all supported agent versions. When a
feature requires a minimum agent version, gate it inside the input template with a fallback path for
older agents:

```yaml
# Before: exclude old agents at the package level
conditions:
  agent:
    version: "^9.5.0"
```

```yaml
# After: gate version-specific config inside the template with a fallback
{{#semverSatisfies _meta.agent.version "^9.5.0"}}
use_cloud_connectors: true
{{else}}
# fallback configuration compatible with older agents
access_key_id: {{access_key_id}}
secret_access_key: {{secret_access_key}}
{{/semverSatisfies}}
```

Add policy tests that render valid runnable configuration for both the minimum supported and the
current agent version to confirm the fallback path is correct.

To suppress this check during the migration window, add to the package's `validation.yml`:

```yaml
errors:
  exclude_checks:
    - SVR00012
```

## SVR00013 - ES|QL view definition is invalid

[SVR00013]: #svr00013---esql-view-definition-is-invalid

The following semantic rule is enforced for the files in the `elasticsearch/esql_view/` folder:

**`name` must be unique**

Each ES|QL view in a package must declare a different `name`. Two files defining
a view with the same name are rejected.

**`query` must be non-empty after trimming whitespace**

A query consisting only of whitespace characters passes `minLength: 1` in the JSON
Schema but is rejected by Elasticsearch.

## SVR00014 - Alerting v2 rule template structure is invalid

[SVR00014]: #svr00014---alerting-v2-rule-template-structure-is-invalid

**Applies to `format_version` 3.7.0 and later.**

Checks templates in `kibana/alerting_rule_template/` that set `attributes.engine` to
`"v2"`, in integration and content packages.

V2 templates require `format_version` 3.7.0 or later. An earlier format produces an
error that cannot be excluded. Kibana 9.6.0 is the first version that installs v2
templates and supports format 3.7.0. Requiring this format keeps the package registry
from offering these packages to older Kibana versions.

Other templates are handled as follows:

- Classic templates are skipped by this rule: `engine` is missing, `null`, not a
  string, `""`, or `"v1"`. package-spec has no structural schema for classic templates.
- Unsupported string engines, such as `"V2"` or `"v3"`, always produce an error that
  cannot be excluded, regardless of `format_version`.
- Invalid JSON is reported by the existing Kibana object checks.

The v2 checks cover:

- `rule.kind`, metadata (including `tags`, `routing_tags`, and `builder`), schedule,
  time field, and query structure, with Kibana's length and count limits.
- Lifecycle settings: alerts require `recovery` and `no_data`; signals cannot set
  `recovery`, `no_data`, `state_transition`, or `metadata.routing_tags`.
- State transitions, grouping, and artifacts, including artifact `id`, `type`, and
  `data` limits.

String lengths use UTF-16 code units, whitespace checks follow JavaScript's `trim()`,
and artifact data size uses `JSON.stringify(data).length`.

These checks follow Kibana's
[`alerting-v2-schemas`](https://github.com/elastic/kibana/tree/600a8067f05e21388a63ffcc22cf602a3ffb1aa3/x-pack/platform/packages/shared/response-ops/alerting-v2-schemas/src).
ES|QL syntax is not checked, so test queries against the target stack. Unknown fields
are allowed for compatibility with later Kibana versions, so misspelled fields can
also pass. Fleet does not validate the v2 rule body on package installation; Kibana
validates it when a user creates a rule from the template.

To exclude v2 structural errors during a migration, add to `validation.yml`:

```yaml
errors:
  exclude_checks:
    - SVR00014
```

This does not exclude unsupported-engine errors, malformed JSON errors, or errors
for v2 templates using a format earlier than 3.7.0.

## SVR00015 - Custom index.sort without @timestamp

[SVR00015]: #svr00015---custom-indexsort-without-timestamp

**Applies to `format_version` 3.0.0 and later when `elasticsearch.logsdb_columnar` is `opt_in` or `default`.**

Checks `elasticsearch.index_template.settings.index.sort` in `logs` data streams of
integration packages whose effective `elasticsearch.logsdb_columnar` readiness is
`opt_in` or `default`.

Elasticsearch accepts a custom `index.sort` that omits `@timestamp`, so this check is
filterable. However, most log queries filter on a time range; keeping `@timestamp` in
`index.sort` (typically as the trailing tiebreaker after high-cardinality routing or
tenant keys) preserves block-level min/max time-range pruning in `logsdb` and
`logsdb_columnar` segments.

If a data stream intentionally sorts without `@timestamp`, exclude the check in
`validation.yml`:

```yaml
errors:
  exclude_checks:
    - SVR00015
```

Other `logsdb_columnar` compatibility checks (such as `copy_to`, `store: true`,
custom keyword normalizers, `dynamic: runtime`, mapping-level runtime fields,
multi-level `nested` fields, `include_in_parent` / `include_in_root`, and undefined or
unsortable `index.sort` fields) correspond to configurations that Elasticsearch rejects
in columnar index modes and cannot be excluded. `enabled: false` and `dynamic: false`
are reported under [SVR00016].

## SVR00016 - Mapping ignored in columnar index modes

[SVR00016]: #svr00016---mapping-ignored-in-columnar-index-modes

**Applies to `format_version` 3.0.0 and later when `elasticsearch.logsdb_columnar` is `opt_in` or `default`.**

Checks the fields and `elasticsearch.index_template.mappings` of `logs` data streams of
integration packages whose effective `elasticsearch.logsdb_columnar` readiness is `opt_in`
or `default`, for objects that set `enabled: false` or `dynamic: false`.

Elasticsearch accepts these settings in the `logsdb_columnar` index mode but ignores them:
it has no stored `_source` to keep unmapped values in, so it maps the subfields
dynamically instead. No data is lost, but fields the package meant to leave unmapped
become mapped fields, which count toward `index.mapping.total_fields.limit` and can
conflict in type between documents.

Prefer mapping the expected subfields, using `flattened` for open-ended objects, or
dropping the values in an ingest pipeline. If the extra mapped fields are acceptable,
exclude the check in `validation.yml`:

```yaml
errors:
  exclude_checks:
    - SVR00016
```
