// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	messages "github.com/cucumber/messages/go/v34"
	"golang.org/x/exp/slices"
	"gopkg.in/yaml.v3"
)

//go:embed features/*
var featuresFS embed.FS

func TestSpecCompliance(t *testing.T) {
	requireSafeTarget(t)

	paths := []string{"features"}
	if pathsEnv := os.Getenv("TEST_SPEC_FEATURES"); pathsEnv != "" {
		paths = strings.Split(pathsEnv, ",")
	}
	checkFeaturesVersions(t, featuresFS, paths)

	junitFileName := os.Getenv("TEST_SPEC_JUNIT")
	if junitFileName == "" {
		junitFileName = "report.xml"
	}

	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   fmt.Sprintf("pretty,junit:%s", junitFileName),
			Paths:    paths,
			Tags:     versionsToTest(t),
			FS:       featuresFS,
			TestingT: t,
			Strict:   false,
		},
	}

	if suite.Run() != 0 {
		t.Fatalf("target deployment doesn't comply with Package Spec %s", versionToComply(t))
	}
}

func indexTemplateHasAFieldWith(indexTemplateName, fieldName, condition string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}

	indexTemplate, err := es.SimulateIndexTemplate(indexTemplateName)
	if err != nil {
		return err
	}

	fieldMapping, err := indexTemplate.FieldMapping(fieldName)
	if err != nil {
		return err
	}

	if fieldMapping.CheckCondition(condition) {
		return nil
	}

	d, err := json.MarshalIndent(fieldMapping, "", "  ")
	if err != nil {
		return err
	}
	fmt.Printf("Found the following mapping for field %q:\n", fieldName)
	fmt.Println(string(d))
	return fmt.Errorf("condition %q not satisfied by field %q", condition, fieldName)
}

func thePackageIsUninstalled(packageName string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}

	return kibana.uninstallPackage(packageName)
}

func thePackageIsInstalled(ctx context.Context, packageName string) (context.Context, error) {
	return withInstalledPackages(ctx, []string{packageName}, func() error {
		packagePath, err := findTestPackage(packageName)
		if err != nil {
			return err
		}

		elasticPackage, err := NewElasticPackage()
		if err != nil {
			return err
		}
		defer elasticPackage.Close()

		err = elasticPackage.Install(packagePath)
		if err != nil {
			return fmt.Errorf("cannot install package %q: %w", packagePath, err)
		}

		return nil
	})
}

func findTestPackage(packageName string) (string, error) {
	// TODO: embed sample packages, so we can build a standalone test binary.
	paths := []string{
		filepath.Join("testdata", "packages", packageName),

		// Support testing with packages from the spec to avoid duplicating packages.
		filepath.Join("..", "test", "packages", packageName),
	}

	for _, path := range paths {
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("failed to check if path %s exists: %w", path, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("\"%s\" should be a directory", path)
		}

		return path, nil
	}

	return "", godog.ErrPending
}

type contextKey string

const (
	agentPolicyIDKey      contextKey = "agentPolicyID"
	installedPackagesKey  contextKey = "installedPackages"
	createdDataStreamsKey contextKey = "createdDataStreams"
)

func trackCreatedDataStream(ctx context.Context, dataStream string) context.Context {
	tracked, _ := ctx.Value(createdDataStreamsKey).([]string)
	tracked = slices.Clone(tracked)
	if !slices.Contains(tracked, dataStream) {
		tracked = append(tracked, dataStream)
	}
	return context.WithValue(ctx, createdDataStreamsKey, tracked)
}

// trackInstalledPackages records, in the context of the scenario, the packages that it installs
// so the After hook can remove them. Only these packages are removed, in the order they were added.
func trackInstalledPackages(ctx context.Context, packageNames ...string) context.Context {
	tracked, _ := ctx.Value(installedPackagesKey).([]string)
	tracked = slices.Clone(tracked)
	for _, name := range packageNames {
		if !slices.Contains(tracked, name) {
			tracked = append(tracked, name)
		}
	}
	return context.WithValue(ctx, installedPackagesKey, tracked)
}

// withInstalledPackages tracks the given packages in the context, so the After hook removes them,
// and then runs fn. They are tracked before running fn, so they are also cleaned up if fn fails
// halfway.
func withInstalledPackages(ctx context.Context, packageNames []string, fn func() error) (context.Context, error) {
	return trackInstalledPackages(ctx, packageNames...), fn()
}

// withAgentPolicyID creates a Kibana client, runs fn, and stores the returned agent policy ID
// in the context for use by subsequent steps.
func withAgentPolicyID(ctx context.Context, fn func(*Kibana) (string, error)) (context.Context, error) {
	kibana, err := NewKibanaClient()
	if err != nil {
		return ctx, err
	}
	agentPolicyID, err := fn(kibana)
	if err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, agentPolicyIDKey, agentPolicyID), nil
}

func aPolicyIsCreatedWithPackage(ctx context.Context, packageName string) (context.Context, error) {
	const version = "1.0.0"
	return aPolicyIsCreatedWithPackageAndVersion(ctx, packageName, version)
}

func aPolicyIsCreatedWithPackageAndVersion(ctx context.Context, packageName, packageVersion string) (context.Context, error) {
	return withAgentPolicyID(ctx, func(k *Kibana) (string, error) {
		return k.createPolicyForPackageInputAndDataset(packageName, packageVersion, "", "", "", "", "")
	})
}

func aPolicyIsCreatedWithPackageInputAndDataset(ctx context.Context, packageName, packageVersion, templateName, inputName, inputType, dataset string) (context.Context, error) {
	return withAgentPolicyID(ctx, func(k *Kibana) (string, error) {
		// When no explicit input effective name is given, it equals the input type.
		return k.createPolicyForPackageInputAndDataset(packageName, packageVersion, templateName, inputName, inputType, inputType, dataset)
	})
}

func aPolicyIsCreatedWithPackageInputEffectiveNameAndDataset(ctx context.Context, packageName, packageVersion, templateName, inputEffectiveName, inputName, inputType, dataset string) (context.Context, error) {
	return withAgentPolicyID(ctx, func(k *Kibana) (string, error) {
		return k.createPolicyForPackageInputAndDataset(packageName, packageVersion, templateName, inputName, inputType, inputEffectiveName, dataset)
	})
}

func thereIsAnIndexTemplateWithPattern(indexTemplateName, pattern string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}

	indexTemplate, err := es.IndexTemplate(indexTemplateName)
	if err != nil {
		return err
	}

	if !slices.Contains(indexTemplate.IndexPatterns, pattern) {
		return fmt.Errorf("pattern %q not found in %s", pattern, indexTemplate.IndexPatterns)
	}

	return nil
}

func thereIsATransform(transformID string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}

	resp, err := es.client.TransformGetTransform(
		es.client.TransformGetTransform.WithContext(context.TODO()),
		es.client.TransformGetTransform.WithTransformID(transformID),
	)
	if err != nil {
		return fmt.Errorf("failed to get transform %q: %w", transformID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("transform %q not found", transformID)
	}

	return nil
}

// theTransformHasAliasConfigured checks that the alias is present in the
// transform's dest.aliases configuration. Actual alias creation on the
// destination index can only be tested with real source data, because
// Elasticsearch applies dest.aliases only when the destination index is
// created by the transform indexer.
func theTransformHasAliasConfigured(transformID, aliasName string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}
	return es.TransformHasAlias(transformID, aliasName)
}

func indexTemplateIsConfiguredFor(indexTemplateName, option string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}

	indexTemplate, err := es.SimulateIndexTemplate(indexTemplateName)
	if err != nil {
		return err
	}

	switch option {
	case "synthetic source mode":
		if indexTemplate.Settings.Index.Mapping.Source.Mode == "synthetic" {
			return nil
		}
		if indexTemplate.Mappings.Source.Mode == "synthetic" {
			return nil
		}
		return errors.New("synthetic source mode is not enabled")

	case "non-columnar logs":
		mode := indexTemplate.Settings.Index.Mode
		if mode == "" || mode == "logsdb" || mode == "standard" {
			return nil
		}
		return fmt.Errorf("expected non-columnar logs, got index mode %q", mode)

	case "logsdb_columnar index mode":
		if indexTemplate.Settings.Index.Mode == "logsdb_columnar" {
			return nil
		}
		return fmt.Errorf("expected logsdb_columnar index mode, got %q", indexTemplate.Settings.Index.Mode)

	case "lookup index mode":
		if indexTemplate.Settings.Index.Mode == "lookup" {
			return nil
		}
		return errors.New("lookup mode is not enabled")

	case "time_series index mode":
		if indexTemplate.Settings.Index.Mode == "time_series" {
			return nil
		}
		return errors.New("time_series mode is not enabled")
	}

	return godog.ErrPending
}

func thereIsAnSloTemplate(templateID string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}
	return kibana.mustExistSLOTemplate(templateID)
}

func thereIsADashboard(dashboardID string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}
	err = kibana.mustExistDashboard(dashboardID)
	if err != nil {
		return err
	}
	return nil
}

func thereIsADetectionRule(detectionRuleID string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}
	err = kibana.mustExistDetectionRule(detectionRuleID)
	if err != nil {
		return err
	}
	return nil
}

func theDetectionRuleIsDeleted(detectionRuleID string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}

	return kibana.deleteDetectionRule(detectionRuleID)
}

func prebuiltDetectionRulesAreLoaded() error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}
	err = kibana.loadPrebuiltDetectionRules()
	if err != nil {
		return err
	}
	return nil
}

func thereIsAnEsqlView(viewName string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}
	return es.EsqlView(viewName)
}

func thereIsASecurityAIPrompt(promptID string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}
	err = kibana.mustExistSavedObject("security-ai-prompt", promptID)
	if err != nil {
		return err
	}
	return nil
}

func theContentPackagesRequireAreInstalled(ctx context.Context, packageName string) (context.Context, error) {
	packagePath, err := findTestPackage(packageName)
	if err != nil {
		return ctx, err
	}

	manifestData, err := os.ReadFile(filepath.Join(packagePath, "manifest.yml"))
	if err != nil {
		return ctx, fmt.Errorf("failed to read manifest for package %q: %w", packageName, err)
	}

	var manifest struct {
		Requires struct {
			Content []struct {
				Package string `yaml:"package"`
			} `yaml:"content"`
		} `yaml:"requires"`
	}
	if err := yaml.Unmarshal(manifestData, &manifest); err != nil {
		return ctx, fmt.Errorf("failed to parse manifest for package %q: %w", packageName, err)
	}

	// The required packages are installed along with the package, track them to clean them up.
	for _, dep := range manifest.Requires.Content {
		ctx = trackInstalledPackages(ctx, dep.Package)
	}

	kibana, err := NewKibanaClient()
	if err != nil {
		return ctx, err
	}

	for _, dep := range manifest.Requires.Content {
		if err := kibana.isPackageInstalled(dep.Package); err != nil {
			return ctx, fmt.Errorf("required content package %q is not installed: %w", dep.Package, err)
		}
	}

	return ctx, nil
}

func theCompiledPolicyHasDataset(ctx context.Context, expectedDataset, inputType string) error {
	agentPolicyID, ok := ctx.Value(agentPolicyIDKey).(string)
	if !ok || agentPolicyID == "" {
		return fmt.Errorf("agent policy ID not found in context; ensure a policy creation step ran first")
	}

	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}

	policy, err := kibana.getFullAgentPolicy(agentPolicyID)
	if err != nil {
		return fmt.Errorf("failed to get full agent policy: %w", err)
	}

	if inputType == "otelcol" {
		return checkDatasetInOTelPolicy(policy, expectedDataset)
	}
	return checkDatasetInInputs(policy, expectedDataset)
}

func checkDatasetInInputs(policy *fullAgentPolicy, expectedDataset string) error {
	for _, input := range policy.Inputs {
		for _, stream := range input.Streams {
			if stream.DataStream.Dataset == expectedDataset {
				return nil
			}
		}
		if input.DataStream.Dataset == expectedDataset {
			return nil
		}
	}

	d, _ := json.MarshalIndent(policy.Inputs, "", "  ")
	return fmt.Errorf("dataset %q not found in compiled policy inputs:\n%s", expectedDataset, string(d))
}

func checkDatasetInOTelPolicy(policy *fullAgentPolicy, expectedDataset string) error {
	for name, processor := range policy.Processors {
		if !strings.HasPrefix(name, "transform/") {
			continue
		}
		if transformHasDatasetStatement(processor, expectedDataset) {
			return nil
		}
	}

	expectedStatement := datasetStatement(expectedDataset)
	d, _ := json.MarshalIndent(policy.Processors, "", "  ")
	return fmt.Errorf("dataset statement %q not found in compiled policy processors:\n%s", expectedStatement, string(d))
}

func datasetStatement(dataset string) string {
	return fmt.Sprintf(`set(attributes["data_stream.dataset"], "%s")`, dataset)
}

// datasetStatementMatches reports whether stmt sets data_stream.dataset to dataset.
// Fleet may emit an unconditional set or gate it with "where ... == nil" so upstream
// routing attributes are preserved (elastic/kibana#274993).
func datasetStatementMatches(stmt, dataset string) bool {
	base := datasetStatement(dataset)
	if stmt == base {
		return true
	}
	return stmt == base+` where attributes["data_stream.dataset"] == nil`
}

func transformHasDatasetStatement(processor otelTransformProcessor, expectedDataset string) bool {
	allGroups := [][]otelStatementGroup{
		processor.LogStatements,
		processor.MetricStatements,
		processor.TraceStatements,
	}
	for _, groups := range allGroups {
		for _, group := range groups {
			for _, stmt := range group.Statements {
				if datasetStatementMatches(stmt, expectedDataset) {
					return true
				}
			}
		}
	}
	return false
}

func InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		skipped := slices.ContainsFunc(sc.Tags, func(elem *messages.PickleTag) bool {
			return elem.Name == "@skip"
		})
		if skipped {
			return ctx, godog.ErrSkip
		}
		return ctx, nil
	})
	// Clean up only what the scenario created: its agent policy and the packages it installed.
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		kibana, err := NewKibanaClient()
		if err != nil {
			return ctx, err
		}

		var errs []error
		// The policy goes first, so its packages are not in use when uninstalling them.
		if agentPolicyID, ok := ctx.Value(agentPolicyIDKey).(string); ok && agentPolicyID != "" {
			fmt.Printf("Deleting agent policy %q\n", agentPolicyID)
			if err := kibana.deletePackagePolicy(agentPolicyID); err != nil {
				errs = append(errs, err)
			}
		}
		if dataStreams, _ := ctx.Value(createdDataStreamsKey).([]string); len(dataStreams) > 0 {
			es, esErr := NewElasticsearchClient()
			if esErr != nil {
				errs = append(errs, esErr)
			} else {
				for _, ds := range dataStreams {
					fmt.Printf("Deleting data stream %q\n", ds)
					if err := es.DeleteDataStream(ds); err != nil {
						errs = append(errs, err)
					}
				}
			}
		}
		installed, _ := ctx.Value(installedPackagesKey).([]string)
		for _, packageName := range installed {
			fmt.Printf("Uninstalling package %q\n", packageName)
			if err := kibana.uninstallPackage(packageName); err != nil {
				errs = append(errs, err)
			}
		}
		return ctx, errors.Join(errs...)
	})
	ctx.Step(`^index template "([^"]*)" has a field "([^"]*)" with "([^"]*)"$`, indexTemplateHasAFieldWith)
	ctx.Step(`^the "([^"]*)" package is uninstalled$`, thePackageIsUninstalled)
	ctx.Step(`^the "([^"]*)" package is installed$`, thePackageIsInstalled)
	ctx.Step(`^a policy is created with "([^"]*)" package$`, aPolicyIsCreatedWithPackage)
	ctx.Step(`^a policy is created with "([^"]*)" package and "([^"]*)" version$`, aPolicyIsCreatedWithPackageAndVersion)
	ctx.Step(`^a policy is created with "([^"]*)" package, "([^"]*)" version, "([^"]*)" template, "([^"]*)" input, "([^"]*)" input type and dataset "([^"]*)"$`, aPolicyIsCreatedWithPackageInputAndDataset)
	ctx.Step(`^a policy is created with "([^"]*)" package, "([^"]*)" version, "([^"]*)" template, input effective name "([^"]*)", "([^"]*)" stream, "([^"]*)" input type and dataset "([^"]*)"$`, aPolicyIsCreatedWithPackageInputEffectiveNameAndDataset)
	ctx.Step(`^there is an index template "([^"]*)" with pattern "([^"]*)"$`, thereIsAnIndexTemplateWithPattern)
	ctx.Step(`^there is a transform "([^"]*)"$`, thereIsATransform)
	ctx.Step(`^the transform "([^"]*)" has alias "([^"]*)" configured$`, theTransformHasAliasConfigured)
	ctx.Step(`^index template "([^"]*)" is configured for "([^"]*)"$`, indexTemplateIsConfiguredFor)
	ctx.Step(`^there is an SLO template "([^"]*)"$`, thereIsAnSloTemplate)
	ctx.Step(`^there is a dashboard "([^"]*)"$`, thereIsADashboard)
	ctx.Step(`^there is a detection rule "([^"]*)"$`, thereIsADetectionRule)
	ctx.Step(`^the detection rule "([^"]*)" is deleted$`, theDetectionRuleIsDeleted)
	ctx.Step(`^prebuilt detection rules are loaded$`, prebuiltDetectionRulesAreLoaded)
	ctx.Step(`^there is an ES\|QL view "([^"]*)"$`, thereIsAnEsqlView)
	ctx.Step(`^there is a security AI prompt "([^"]*)"$`, thereIsASecurityAIPrompt)
	ctx.Step(`^the content packages "([^"]*)" require are installed$`, theContentPackagesRequireAreInstalled)
	ctx.Step(`^the compiled policy has dataset "([^"]*)" for "([^"]*)" input type$`, theCompiledPolicyHasDataset)
	ctx.Step(`^logsdb_columnar is (enabled|disabled) for the "([^"]*)" package$`, logsdbColumnarIsToggledForPackage)
	ctx.Step(`^a sample log event is indexed into data stream "([^"]*)"$`, aSampleLogEventIsIndexedIntoDataStream)
	ctx.Step(`^the active write index of data stream "([^"]*)" is configured for "([^"]*)"$`, activeWriteIndexOfDataStreamIsConfiguredFor)
}

func logsdbColumnarIsToggledForPackage(state, packageName string) error {
	kibana, err := NewKibanaClient()
	if err != nil {
		return err
	}
	return kibana.setPackageLogsDBColumnar(packageName, state == "enabled")
}

func aSampleLogEventIsIndexedIntoDataStream(ctx context.Context, dataStream string) (context.Context, error) {
	es, err := NewElasticsearchClient()
	if err != nil {
		return ctx, err
	}
	ctx = trackCreatedDataStream(ctx, dataStream)
	return ctx, es.IndexSampleLogEvent(dataStream)
}

func activeWriteIndexOfDataStreamIsConfiguredFor(dataStream, option string) error {
	es, err := NewElasticsearchClient()
	if err != nil {
		return err
	}
	mode, err := es.ActiveWriteIndexMode(dataStream)
	if err != nil {
		return err
	}
	switch option {
	case "non-columnar logs":
		if mode == "logsdb" || mode == "standard" {
			return nil
		}
		return fmt.Errorf("expected active write index of %q to use non-columnar logs, got %q", dataStream, mode)
	case "logsdb_columnar index mode":
		if mode == "logsdb_columnar" {
			return nil
		}
		return fmt.Errorf("expected active write index of %q to use logsdb_columnar, got %q", dataStream, mode)
	default:
		return godog.ErrPending
	}
}

func TestDatasetStatementMatches(t *testing.T) {
	dataset := "httpcheckreceiver"
	unconditional := datasetStatement(dataset)
	conditional := unconditional + ` where attributes["data_stream.dataset"] == nil`

	tests := map[string]struct {
		statement string
		want      bool
	}{
		"unconditional": {statement: unconditional, want: true},
		"conditional":   {statement: conditional, want: true},
		"wrong dataset": {
			statement: `set(attributes["data_stream.dataset"], "other") where attributes["data_stream.dataset"] == nil`,
			want:      false,
		},
		"partial prefix": {statement: unconditional + " extra", want: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := datasetStatementMatches(tc.statement, dataset); got != tc.want {
				t.Fatalf("datasetStatementMatches(%q, %q) = %v, want %v", tc.statement, dataset, got, tc.want)
			}
		})
	}
}
