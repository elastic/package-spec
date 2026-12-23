// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package validator

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"

	spec "github.com/elastic/package-spec/v3"
	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
	"github.com/elastic/package-spec/v3/code/go/internal/loader"
	"github.com/elastic/package-spec/v3/code/go/internal/packages"
	"github.com/elastic/package-spec/v3/code/go/internal/spectypes"
	"github.com/elastic/package-spec/v3/code/go/internal/validator/semantic"
	"github.com/elastic/package-spec/v3/code/go/pkg/specerrors"
)

// Spec represents a versioned package specification and the validation mode
// used to evaluate packages against it.
type Spec struct {
	// version is the version requested, what is included in the package, possibly without prerelease tags.
	version semver.Version
	// specVersion is the version of the spec actually loaded, what can include prerelease tags.
	specVersion semver.Version
	// fs contains the filesystem of the spec.
	fs fs.FS
	// mode is the validation mode (legacy, source, build).
	mode Mode

	// WarningsAsErrors causes validation warnings to be reported as errors when true.
	WarningsAsErrors bool
}

type validationRule func(pkg fspath.FS) specerrors.ValidationErrors

type validationRules []validationRule

// GASpecCheckVersion represents minimum version to start checking for unreleased version of the spec
var GASpecCheckVersion = semver.MustParse("3.0.1")

// NewSpec creates a new Spec for the given version and validation mode.
// Returns an error if version is not a known spec version or if mode is invalid.
func NewSpec(version semver.Version, mode Mode) (*Spec, error) {
	specVersion, err := spec.CheckVersion(version)
	if err != nil {
		return nil, fmt.Errorf("could not load specification for version [%s]: %w", version.String(), err)
	}
	if !mode.Valid() {
		return nil, fmt.Errorf("invalid validation mode %q", mode)
	}

	// With more current versions this is reported as a filterable validation error for GA packages.
	if version.LessThan(GASpecCheckVersion) {
		if specVersion.Prerelease() != "" {
			log.Printf("Warning: package using an unreleased version of the spec (%s)", specVersion)
		}
	}

	s := Spec{
		version:     version,
		specVersion: *specVersion,
		fs:          spec.FS(),
		mode:        mode,
	}

	return &s, nil
}

// ValidatePackage validates the given Package against the Spec, running both
// syntactic and semantic rules. The mode embedded in the Spec controls which
// semantic rules are active.
func (s Spec) ValidatePackage(pkg packages.Package) specerrors.ValidationErrors {
	var errs specerrors.ValidationErrors

	rootSpec, err := loader.LoadSpec(s.fs, s.version, pkg.Type)
	if err != nil {
		errs = append(errs, specerrors.NewStructuredErrorf("could not read root folder spec file: %w", err))
		return errs
	}

	if !s.version.LessThan(GASpecCheckVersion) && pkg.IsGA() {
		if s.specVersion.Prerelease() != "" {
			err := specerrors.NewStructuredError(
				fmt.Errorf("file \"%s\": package with GA version (%s) is using an unreleased version of the spec (%s)", pkg.Path("manifest.yml"), pkg.Version, s.specVersion),
				specerrors.CodeNonGASpecOnGAPackage)
			errs = append(errs, err)
		}
	}

	// Syntactic validations
	validator := newValidator(rootSpec, rootFolderOfPackage(&pkg), s.WarningsAsErrors, s.mode)
	errs = append(errs, validator.Validate()...)

	// Semantic validations
	errs = append(errs, s.rules(pkg.Type, rootSpec).validate(&pkg)...)

	return processErrors(errs)
}

// groupNamePattern is what a group directory may be named. The name of the
// directory is the identifier of the group, which the build step writes into the
// group field of every member package, so it has to match the pattern of that
// field in spec/integration/manifest.spec.yml.
var groupNamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// ValidateGroupDirectory validates a group directory against the group folder
// spec. See validator.ValidateGroupDirectory for what a group directory is and
// how far its member packages are checked.
func (s Spec) ValidateGroupDirectory(group *packages.Group) specerrors.ValidationErrors {
	rootSpec, err := loader.LoadSpec(s.fs, s.version, packages.GroupFolderSpec)
	if err != nil {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("could not read group folder spec file: %w", err),
		}
	}

	var errs specerrors.ValidationErrors
	if !groupNamePattern.MatchString(group.Name) {
		errs = append(errs, specerrors.NewStructuredErrorf(
			"folder \"%s\" is invalid: the name of a group directory is the identifier of the group, so it must match the pattern '%s'",
			group.Path(), groupNamePattern.String()))
	}

	// Syntactic validations
	validator := newValidator(rootSpec, rootFolderOfGroup(group), s.WarningsAsErrors, s.mode)
	errs = append(errs, validator.Validate()...)

	// Semantic validations
	errs = append(errs, s.groupRules().validate(group)...)

	return processErrors(errs)
}

// groupRules returns the semantic rules for a group directory. Unlike the rules
// of a package, they are not filtered by version, type or mode: a group
// directory is always validated against the latest version of the spec, in
// source mode, and has no type.
func (s Spec) groupRules() validationRules {
	return validationRules{
		semantic.ValidateUniqueGroupIcons,
	}
}

func substringInSlice(str string, list []string) bool {
	for _, substr := range list {
		if strings.Contains(str, substr) {
			return true
		}
	}
	return false
}

func processErrors(errs specerrors.ValidationErrors) specerrors.ValidationErrors {
	var processedErrs specerrors.ValidationErrors

	// Rename unclear error messages
	msgTransforms := []struct {
		matcher *regexp.Regexp
		new     string
	}{
		{
			matcher: regexp.MustCompile(`Must not validate the schema \(not\)`),
			new:     "Must not be present",
		},
		{
			matcher: regexp.MustCompile("secret is required"),
			new:     "variable identified as possible secret, secret parameter required to be set to true or false",
		},
		{
			matcher: regexp.MustCompile(`(field processors.[0-9]+.rename): if is required`),
			new:     "%s: rename \"message\" to \"event.original\" processor requires if: 'ctx.event?.original == null'",
		},
		{
			matcher: regexp.MustCompile(`(field processors.[0-9]+): remove is required`),
			new:     "%s: rename \"message\" to \"event.original\" processor requires remove \"message\" processor",
		},
		{
			matcher: regexp.MustCompile(`(processors.[0-9]+.remove.field(.[0-9]+)?): processors.[0-9]+.remove.field(.[0-9]+)? does not match: "message"`),
			new:     "%s: rename \"message\" to \"event.original\" processor requires remove \"message\" processor",
		},
		{
			matcher: regexp.MustCompile(`(processors.[0-9]+.remove.if): processors.[0-9]+.remove.if does not match: "ctx\.event\?\.original != null"`),
			new:     "%s: rename \"message\" to \"event.original\" processor requires remove \"message\" processor with if: 'ctx.event?.original != null'",
		},
		{
			matcher: regexp.MustCompile(`(field processors.[0-9]+.remove): (ignore_missing|if) is required`),
			new:     "%s: rename \"message\" to \"event.original\" processor requires remove \"message\" processor with if: 'ctx.event?.original != null'",
		},
		{
			matcher: regexp.MustCompile(`field conditions: Additional property agent is not allowed`),
			new:     "package-level conditions.agent.version is deprecated and disallowed since spec 3.7.0",
		},
	}

	// Filter out redundant errors
	redundant := []string{
		"Must validate \"then\" as \"if\" was valid",
		"Must validate \"else\" as \"if\" was not valid",
		"Must validate all the schemas (allOf)",
		"Must validate at least one schema (anyOf)",
		"Must validate one and only one schema (oneOf)",
		"At least one of the items must match",
	}

	// Add error code to specific errors
	addErrorCode := []struct {
		matcher *regexp.Regexp
		code    string
	}{
		{
			matcher: regexp.MustCompile(`rename "message" to "event.original" processor`),
			code:    specerrors.MessageRenameToEventOriginalValidation,
		},
		{
			matcher: regexp.MustCompile(`package-level conditions\.agent\.version is deprecated and disallowed since spec 3\.7\.0`),
			code:    specerrors.CodeAgentVersionCondition,
		},
	}

	for _, e := range errs {
		for _, msg := range msgTransforms {
			if match := msg.matcher.FindStringSubmatch(e.Error()); len(match) > 1 {
				e = specerrors.NewStructuredError(
					errors.New(strings.Replace(e.Error(), match[0], fmt.Sprintf(msg.new, match[1]), 1)),
					specerrors.UnassignedCode)
			} else if msg.matcher.MatchString(e.Error()) {
				e = specerrors.NewStructuredError(
					errors.New(strings.Replace(e.Error(), msg.matcher.FindString(e.Error()), msg.new, 1)),
					specerrors.UnassignedCode)
			}
		}
		for _, transform := range addErrorCode {
			if e.Code() == specerrors.UnassignedCode && transform.matcher.MatchString(e.Error()) {
				e = specerrors.NewStructuredError(e, transform.code)
			}
		}
		if substringInSlice(e.Error(), redundant) {
			continue
		}
		processedErrs = append(processedErrs, e)
	}

	return processedErrs
}

func (s Spec) rules(pkgType string, rootSpec spectypes.ItemSpec) validationRules {
	warnOn := func(validation func(fsys fspath.FS) specerrors.ValidationErrors) func(fspath.FS) specerrors.ValidationErrors {
		return semantic.WarnOn(s.WarningsAsErrors, validation)
	}
	rulesDef := []struct {
		fn    validationRule
		since *semver.Version
		until *semver.Version
		types []string
		modes []Mode
	}{
		{fn: semantic.ValidateVersionIntegrity},
		{fn: semantic.ValidateChangelogLinks},
		{fn: semantic.ValidatePrerelease},
		{fn: warnOn(semantic.ValidateMinimumKibanaVersion), until: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateMinimumKibanaVersion, since: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateFieldGroups},
		{fn: semantic.ValidateFieldsLimits(rootSpec.MaxFieldsPerDataStream()), types: []string{"integration", "input"}},
		{fn: semantic.ValidateUniqueFields, since: semver.MustParse("2.0.0"), types: []string{"integration", "input"}},
		{fn: semantic.ValidateDimensionFields, types: []string{"integration", "input"}},
		{fn: semantic.ValidateDateFields, types: []string{"integration", "input"}},
		{fn: semantic.ValidateRequiredFields, types: []string{"integration", "input"}},
		{fn: semantic.ValidateExternalFieldsWithDevFolder, types: []string{"integration", "input"},
			modes: []Mode{LegacyMode, SourceMode}},
		{fn: warnOn(semantic.ValidateVisualizationsUsedByValue), types: []string{"integration", "content"}, until: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateVisualizationsUsedByValue, types: []string{"integration", "content"}, since: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateILMPolicyPresent, since: semver.MustParse("2.0.0"), types: []string{"integration"}},
		{fn: semantic.ValidateProfilesNonGA, types: []string{"integration"}},
		{fn: semantic.ValidateKibanaObjectIDs, types: []string{"integration", "content"}},
		{fn: semantic.ValidateRoutingRulesAndDataset, types: []string{"integration"}, since: semver.MustParse("2.9.0")},
		{fn: semantic.ValidateKibanaNoDanglingObjectIDs, since: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateKibanaFilterPresent, since: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateKibanaNoLegacyVisualizations, types: []string{"integration", "content"}, since: semver.MustParse("3.0.0")},
		{fn: semantic.ValidateDimensionsPresent, types: []string{"integration"}, since: semver.MustParse("3.0.1")},
		{fn: semantic.ValidateCapabilitiesRequired, since: semver.MustParse("2.10.0")}, // capabilities definition was added in spec version 2.10.0
		{fn: semantic.ValidateRequiredVarGroups},
		{fn: semantic.ValidateVarGroups, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidateSections},
		{fn: semantic.ValidateDocsStructure},
		{fn: semantic.ValidateDeploymentModes, types: []string{"integration"}},
		{fn: semantic.ValidateDurationVariables, since: semver.MustParse("3.5.0")},
		{fn: semantic.ValidateInputPackagesPolicyTemplates, types: []string{"input"}},
		{fn: semantic.ValidateInputDynamicSignalTypes, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidateFleetReservedVars, types: []string{"integration", "input"}, since: semver.MustParse("3.6.1")},
		{fn: warnOn(semantic.ValidateMinimumAgentVersion), until: semver.MustParse("3.7.0")},
		{fn: semantic.ValidateIntegrationPolicyTemplates, types: []string{"integration"}},
		{fn: semantic.ValidatePolicyTemplateDatastreamCategories, types: []string{"integration"}},
		{fn: semantic.ValidateDatastreamPackageCategories, types: []string{"integration"}},
		{fn: semantic.ValidatePipelineTags, types: []string{"integration"}, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidateStaticHandlebarsFiles, types: []string{"integration", "input"}},
		{fn: semantic.ValidateKibanaTagDuplicates},
		{fn: semantic.ValidateAlertRuleTemplatesV2FormatVersion, types: []string{"integration", "content"}, until: semver.MustParse("3.7.0")},
		{fn: semantic.ValidateAlertRuleTemplates, types: []string{"integration", "content"}, since: semver.MustParse("3.7.0")},
		{fn: semantic.ValidateEsqlViews, types: []string{"integration", "content"}, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidatePipelineOnFailure, types: []string{"integration"}, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidateIntegrationInputsDeprecation, types: []string{"integration"}, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidateIntegrationInputQualifier, types: []string{"integration"}, since: semver.MustParse("3.6.0"),
			modes: []Mode{LegacyMode, BuildMode}},
		{fn: semantic.ValidateDeprecatedReplacedBy, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidatePackageReferences, types: []string{"integration"}, since: semver.MustParse("3.6.0")},
		{fn: semantic.ValidateTestPackageRequirements, types: []string{"integration"}, since: semver.MustParse("3.6.0"),
			modes: []Mode{LegacyMode, SourceMode}},
		{fn: semantic.ValidateNoEmbeddedEcsInDynamicTemplates, types: []string{"integration"},
			modes: []Mode{SourceMode}},
		{fn: semantic.ValidateNoExternalFields, modes: []Mode{BuildMode}},
		{fn: semantic.ValidateStreamInputBundled, modes: []Mode{BuildMode},
			types: []string{"integration"}},
		{fn: semantic.ValidateGroupFileRequiresGroupField, modes: []Mode{BuildMode}},
		{fn: semantic.ValidateUniqueGroupIcons, modes: []Mode{BuildMode}},
		{fn: semantic.ValidateUseOtelSuffix, types: []string{"integration"}},
	}

	var validationRules validationRules
	for _, rule := range rulesDef {
		if rule.since != nil && s.version.LessThan(rule.since) {
			continue
		}
		if rule.until != nil && !s.version.LessThan(rule.until) {
			continue
		}

		if rule.types != nil && !slices.Contains(rule.types, pkgType) {
			continue
		}

		if rule.modes != nil && !slices.Contains(rule.modes, s.mode) {
			continue
		}

		validationRules = append(validationRules, rule.fn)
	}

	return validationRules
}

func (vr validationRules) validate(fsys fspath.FS) specerrors.ValidationErrors {
	var errs specerrors.ValidationErrors
	for _, validationRule := range vr {
		err := validationRule(fsys)
		errs.Append(err)
	}

	return errs
}
