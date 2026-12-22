// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package specerrors

// Constants to be used for the structured errors
const (
	UnassignedCode = ""

	// JSE - JSON Schema Errors that can be skipped
	MessageRenameToEventOriginalValidation = "JSE00001"

	// PSR - Package Spec [General] Rule
	CodeNonGASpecOnGAPackage         = "PSR00001"
	CodePrereleaseFeatureOnGAPackage = "PSR00002"

	// SVR - Semantic Validation Rules
	CodeKibanaDashboardWithQueryButNoFilter = "SVR00001"
	CodeKibanaDashboardWithoutFilter        = "SVR00002"
	CodeKibanaDanglingObjectsIDs            = "SVR00003"
	CodeVisualizationByValue                = "SVR00004"
	CodeMinimumKibanaVersion                = "SVR00005"
	CodePipelineTagRequired                 = "SVR00006"
	CodeKibanaTagDuplicates                 = "SVR00007"
	CodePipelineOnFailureEventKind          = "SVR00008"
	CodePipelineOnFailureMessage            = "SVR00009"
	CodeIntegrationInputQualifierRequired   = "SVR00010"
	CodeUseOtelSuffixWithInput              = "SVR00011"
	CodeAgentVersionCondition               = "SVR00012"
	CodeEsqlViewValidation                  = "SVR00013"
	CodeAlertRuleTemplateValidation         = "SVR00014"
	CodeColumnarSortWithoutTimestamp        = "SVR00015" // custom index.sort on a columnar-ready logs stream without @timestamp
	CodeColumnarIgnoredMapping              = "SVR00016" // enabled: false or dynamic: false on a columnar-ready logs stream
)
