Feature: Basic package types support
  Basic tests with minimal packages

  @1.0.0
  Scenario: Integration package can be installed
   Given the "basic_integration" package is installed
     And a policy is created with "basic_integration" package
    Then there is an index template "metrics-basic_integration.foo" with pattern "metrics-basic_integration.foo-*"

  @2.6.0
  Scenario: Input package can be installed
   Given the "basic_input" package is installed
     And a policy is created with "basic_input" package, "1.0.0" version, "test" template, "test" input, "logfile" input type and dataset "spec.input_test"
    Then there is an index template "logs-spec.input_test" with pattern "logs-spec.input_test-*"

  @3.5.0
  Scenario: OTel input package can be installed
   Given the "good_input_otel" package is installed
     And a policy is created with "good_input_otel" package, "0.0.1" version, "httpcheckreceiver" template, "httpcheckreceiver" input, "otelcol" input type and dataset "spec.otel_input_test"
    Then there is an index template "metrics-spec.otel_input_test.otel" with pattern "metrics-spec.otel_input_test.otel-*"

  # This is duplicated from above since time_series index_mode requires spec 3.6.0 and kibana 9.4
  # https://github.com/elastic/package-spec/pull/1066
  # https://github.com/elastic/kibana/pull/251205
  @3.6.0
  Scenario: OTel input package can be installed
   Given the "good_input_otel" package is installed
     And a policy is created with "good_input_otel" package, "0.0.1" version, "httpcheckreceiver" template, "httpcheckreceiver" input, "otelcol" input type and dataset "spec.otel_input_test"
    Then there is an index template "metrics-spec.otel_input_test.otel" with pattern "metrics-spec.otel_input_test.otel-*"
     And index template "metrics-spec.otel_input_test.otel" is configured for "time_series index mode"

  @3.3.0
  Scenario: Basic content package can be installed
   Given the detection rule "12cea9e9-5766-474d-a9dc-34ef7c7677c7" is deleted
     And the "basic_content" package is installed
     And prebuilt detection rules are loaded
    Then there is a dashboard "basic_content-dashboard-abc-1"
     And there is a detection rule "12cea9e9-5766-474d-a9dc-34ef7c7677c7"

  @3.6.0
  Scenario: Content package can be installed
   Given the detection rule "12cea9e9-5766-474d-a9dc-34ef7c7677c6" is deleted
     And the "good_content" package is installed
     And prebuilt detection rules are loaded
    Then there is a dashboard "good_content-dashboard-abc-1"
     And there is an SLO template "good_content-slo-abc-1"
     And there is a detection rule "12cea9e9-5766-474d-a9dc-34ef7c7677c6"

  @3.6.0
  Scenario: Integration package with named OTel inputs can be installed
   Given the "good_integration_otel" package is installed
     And a policy is created with "good_integration_otel" package, "0.0.1" version, "otel" template, input effective name "otel_logs", "otel_logs" stream, "otelcol" input type and dataset ""
    Then there is an index template "logs-good_integration_otel.otel_logs.otel" with pattern "logs-good_integration_otel.otel_logs.otel-*"

  @3.7.0
  Scenario: Integration package with use_otel_suffix installs .otel index pattern
   Given the "good_integration_otel_suffix" package is installed
    Then there is an index template "logs-good_integration_otel_suffix.logs.otel" with pattern "logs-good_integration_otel_suffix.logs.otel-*"
  
  @3.6.0
  Scenario: OTel input package with profiles type can be installed
   Given the "good_input_profiles" package is installed
     And a policy is created with "good_input_profiles" package, "0.0.1" version, "profilingreceiver" template, "profilingreceiver" input, "otelcol" input type and dataset "spec.otel_input_test"
     # We omit assertions here because 'profiles' OTel packages should not produce ES assets which is currently handled by an ES plugin. https://github.com/elastic/kibana/pull/254090
