Feature: LogsDB columnar readiness

  @3.8.0
  @skip
  # Pending Fleet support: https://github.com/elastic/kibana/issues/296252
  Scenario: Package-level columnar readiness ignores metrics data streams
   Given the "good_logsdb_columnar_metrics_ignored" package is installed
    Then index template "metrics-good_logsdb_columnar_metrics_ignored.metrics" is configured for "time_series index mode"

  @3.8.0
  @skip
  # Pending Fleet support: https://github.com/elastic/kibana/issues/296252
  Scenario: An unsupported logs stream prevents the package default from enabling columnar mode
   Given the "good_logsdb_columnar_stream_override" package is installed
    Then index template "logs-good_logsdb_columnar_stream_override.logs" is configured for "non-columnar logs"
     And index template "logs-good_logsdb_columnar_stream_override.legacy_logs" is configured for "non-columnar logs"

  @3.8.0
  @skip
  # Pending Fleet support: https://github.com/elastic/kibana/issues/296252
  Scenario: Toggling logsdb_columnar rolls write indices between non-columnar logs and logsdb_columnar
   Given the "good_logsdb_columnar_opt_in" package is installed
    Then index template "logs-good_logsdb_columnar_opt_in.logs" is configured for "non-columnar logs"
    When a sample log event is indexed into data stream "logs-good_logsdb_columnar_opt_in.logs-default"
    Then the active write index of data stream "logs-good_logsdb_columnar_opt_in.logs-default" is configured for "non-columnar logs"
    When logsdb_columnar is enabled for the "good_logsdb_columnar_opt_in" package
     And a sample log event is indexed into data stream "logs-good_logsdb_columnar_opt_in.logs-default"
    Then index template "logs-good_logsdb_columnar_opt_in.logs" is configured for "logsdb_columnar index mode"
     And the active write index of data stream "logs-good_logsdb_columnar_opt_in.logs-default" is configured for "logsdb_columnar index mode"
    When logsdb_columnar is disabled for the "good_logsdb_columnar_opt_in" package
     And a sample log event is indexed into data stream "logs-good_logsdb_columnar_opt_in.logs-default"
    Then index template "logs-good_logsdb_columnar_opt_in.logs" is configured for "non-columnar logs"
     And the active write index of data stream "logs-good_logsdb_columnar_opt_in.logs-default" is configured for "non-columnar logs"
