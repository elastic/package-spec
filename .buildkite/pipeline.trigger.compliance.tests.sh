#!/bin/bash

# Exit immediately on failure, or if an undefined variable is used.
set -eu

# The next elastic-package release should not require
# ELASTIC_PACKAGE_KIBANA_SKIP_UPLOAD_PACKAGE_VALIDATION.
# Related PR: https://github.com/elastic/elastic-package/pull/3995
function compliance_test() {
	local stack_version=$1
	local spec_version=$2

cat <<EOF
      - label: "Elastic Stack ${stack_version} compliance with Spec ${spec_version}"
        command: ".buildkite/scripts/run-installer-compliance.sh ${stack_version} ${spec_version}"
        artifact_paths:
          - compliance/report-*.xml
        env:
          ELASTIC_PACKAGE_CHECK_UPDATE_DISABLED: "true"
          ELASTIC_PACKAGE_KIBANA_SKIP_UPLOAD_PACKAGE_VALIDATION: "true"
        agents:
          provider: "gcp"
EOF
}

# Begin the pipeline.yml file.
cat <<EOF
steps:
  - group: ":terminal: Compliance test suites"
    key: "compliance-tests"
    steps:
EOF

# Generate each test we want to do.
compliance_test 9.7.0-SNAPSHOT 3.7.2
compliance_test 9.6.1-SNAPSHOT 3.7.1
compliance_test 9.5.8-SNAPSHOT 3.6.7
compliance_test 9.4.11-SNAPSHOT 3.6.7
compliance_test 9.3.8 3.5.8
compliance_test 8.19.26 3.4.2
compliance_test 9.0.6 3.3.5
compliance_test 8.14.0 3.1.5
compliance_test 8.9.0 2.7.0

# Annotate junit results.
cat <<EOF
      - wait: ~
        continue_on_failure: true
      - label: ":junit: Annotate compliance test results"
        agents:
          # requires at least "bash", "curl" and "git"
          image: "docker.elastic.co/ci-agent-images/buildkite-junit-annotate:1.0"
        plugins:
          - junit-annotate#v2.7.0:
              artifacts: "compliance/report-*.xml"
              context: "compliance"
              report-skipped: true
              always-annotate: true
              run-in-docker: false
EOF
