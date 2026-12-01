// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package semantic

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/aymerick/raymond/ast"
	"github.com/aymerick/raymond/parser"

	"github.com/elastic/package-spec/v3/code/go/internal/fspath"
	"github.com/elastic/package-spec/v3/code/go/internal/linkedfiles"
	"github.com/elastic/package-spec/v3/code/go/pkg/specerrors"
)

const (
	semverSatisfiesHelper = "semverSatisfies"
	agentVersionVariable  = "_meta.agent.version"
)

var (
	errInvalidHandlebarsTemplate = errors.New("invalid handlebars template")
	errInvalidSemverSatisfies    = errors.New("invalid semverSatisfies condition")

	// semverConstraintVersionPattern matches the version tokens of a semver constraint,
	// capturing the patch and the prerelease suffix. semver.Constraints does not expose
	// the versions it parses, so constraints are first validated with semver.NewConstraint
	// and then scanned with this pattern.
	semverConstraintVersionPattern = regexp.MustCompile(`v?\d+(?:\.(?:\d+|[xX*]))?(?:\.(\d+|[xX*]))?(-[0-9A-Za-z.-]+)?`)

	// fleetUnsupportedConstraintSyntax lists syntax accepted by Masterminds/semver but
	// not by node-semver, which Fleet uses to evaluate the helper. node-semver treats
	// ranges using it as invalid, so they never match any version.
	fleetUnsupportedConstraintSyntax = []struct {
		token string
		hint  string
	}{
		{",", `separate comparators with a space instead (e.g. ">=9.4.0 <9.5.0")`},
		{"!=", `use "<" and ">" joined with "||" instead (e.g. "<9.4.0 || >=9.5.0")`},
		{"=>", `use ">=" instead`},
		{"=<", `use "<=" instead`},
	}
)

// ValidateStaticHandlebarsFiles validates all Handlebars (.hbs) files in the package filesystem.
// It returns a list of validation errors if any Handlebars files are invalid.
// hbs are located in both the package root and data stream directories under the agent folder.
func ValidateStaticHandlebarsFiles(fsys fspath.FS) specerrors.ValidationErrors {
	var errs specerrors.ValidationErrors

	// template files are placed at /agent/input directory or
	// at the datastream /agent/stream directory
	inputDir := path.Join("agent", "input")
	if inputErrs := validateTemplateDir(fsys, inputDir); inputErrs != nil {
		errs = append(errs, inputErrs...)
	}

	datastreamEntries, err := fs.ReadDir(fsys, "data_stream")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("error reading data_stream directory: %w", err),
		}
	}
	for _, dsEntry := range datastreamEntries {
		if !dsEntry.IsDir() {
			continue
		}
		streamDir := path.Join("data_stream", dsEntry.Name(), "agent", "stream")
		dsErrs := validateTemplateDir(fsys, streamDir)
		if dsErrs != nil {
			errs = append(errs, dsErrs...)
		}
	}

	return errs
}

// validateTemplateDir validates all Handlebars files in the given directory.
func validateTemplateDir(fsys fspath.FS, dir string) specerrors.ValidationErrors {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("error trying to read :%s", dir),
		}
	}
	var errs specerrors.ValidationErrors
	for _, entry := range entries {
		if path.Ext(entry.Name()) == ".hbs" {
			errs = append(errs, validateHandlebarsTemplate(fsys, dir, entry.Name())...)
			continue
		}
		if path.Ext(entry.Name()) == ".link" {
			linkFilePath := path.Join(dir, entry.Name())
			linkFile, err := linkedfiles.NewLinkedFile(fsys.Path(linkFilePath))
			if err != nil {
				errs = append(errs, specerrors.NewStructuredErrorf("error reading linked file %s: %w", linkFilePath, err))
				continue
			}
			errs = append(errs, validateHandlebarsTemplate(fsys, dir, linkFile.IncludedFilePath)...)
		}
	}
	return errs
}

// validateHandlebarsTemplate checks the syntax of a single Handlebars file and
// the semverSatisfies conditions it contains.
func validateHandlebarsTemplate(fsys fspath.FS, dir, entryName string) specerrors.ValidationErrors {
	filePath := path.Join(dir, entryName)
	program, err := validateStaticHandlebarsEntry(fsys, dir, entryName)
	if err != nil {
		return specerrors.ValidationErrors{
			specerrors.NewStructuredErrorf("%w: error validating %s: %w", errInvalidHandlebarsTemplate, filePath, err),
		}
	}
	if program == nil {
		return nil
	}
	var errs specerrors.ValidationErrors
	for _, err := range validateSemverSatisfies(program) {
		errs = append(errs, specerrors.NewStructuredErrorf("%w: error validating %s: %w", errInvalidSemverSatisfies, filePath, err))
	}
	return errs
}

// validateStaticHandlebarsEntry parses a single Handlebars file located at filePath
// using the raymond library to check for syntax errors, and returns the parsed program.
func validateStaticHandlebarsEntry(fsys fspath.FS, dir, entryName string) (*ast.Program, error) {
	if entryName == "" {
		return nil, nil
	}

	var content []byte
	var err error

	// First try to read from filesystem (works for regular files and files within zip)
	filePath := path.Join(dir, entryName)
	if content, err = fs.ReadFile(fsys, filePath); err != nil {
		if !errors.Is(err, fs.ErrInvalid) {
			return nil, err
		}
		// If fs.ReadFile fails (likely due to linked file path outside filesystem boundary),
		// fall back to absolute path approach like linkedfiles.FS does
		absolutePath := fsys.Path(filePath)
		if content, err = os.ReadFile(absolutePath); err != nil {
			return nil, err
		}
	}

	// Parse from content string instead of file path
	return parser.Parse(string(content))
}

// validateSemverSatisfies checks every semverSatisfies call in the template.
// Fleet compiles templates once per agent major.minor, with _meta.agent.version
// set to "<major>.<minor>", so the condition must compare against that variable
// and must not depend on patch or prerelease versions.
func validateSemverSatisfies(program *ast.Program) []error {
	var errs []error
	for _, call := range findHelperCalls(program, semverSatisfiesHelper) {
		if err := validateSemverSatisfiesCall(call); err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", call.Line, err))
		}
	}
	return errs
}

func validateSemverSatisfiesCall(call helperCall) error {
	// Fleet's helper renders its block or its {{else}} branch, so it fails at
	// policy compilation time when called inline or as a subexpression.
	if !call.block {
		return fmt.Errorf("%s must be used as a block helper ({{#%s %s \"<constraint>\"}}...{{else}}...{{/%s}}), not inline or as a subexpression", semverSatisfiesHelper, semverSatisfiesHelper, agentVersionVariable, semverSatisfiesHelper)
	}
	if len(call.Params) != 2 {
		return fmt.Errorf("expected 2 arguments (%s and a version constraint), found %d", agentVersionVariable, len(call.Params))
	}
	if variable, ok := call.Params[0].(*ast.PathExpression); !ok || variable.Original != agentVersionVariable {
		return fmt.Errorf("first argument must be %s, found %s", agentVersionVariable, argumentSource(call.Params[0]))
	}
	literal, ok := call.Params[1].(*ast.StringLiteral)
	if !ok {
		return fmt.Errorf("second argument must be a string with a version constraint, found %s", argumentSource(call.Params[1]))
	}
	constraint := literal.Value
	if _, err := semver.NewConstraint(constraint); err != nil {
		return fmt.Errorf("version constraint %q is not valid: %w", constraint, err)
	}
	for _, syntax := range fleetUnsupportedConstraintSyntax {
		if strings.Contains(constraint, syntax.token) {
			return fmt.Errorf("version constraint %q uses %q, which Fleet does not support in semver ranges; %s", constraint, syntax.token, syntax.hint)
		}
	}
	for _, match := range semverConstraintVersionPattern.FindAllStringSubmatch(constraint, -1) {
		patch, prerelease := match[1], match[2]
		// Prerelease bounds are rejected even when they are no-ops (e.g. "<9.5.0-0"):
		// Fleet never passes a prerelease version, and some of them change which
		// major.minor versions match (">9.4.0-rc1" matches 9.4).
		if prerelease != "" {
			return fmt.Errorf("version constraint %q uses a prerelease version (%s); Fleet evaluates %s as <major>.<minor>.0, so use a major.minor boundary (e.g. \">=9.5.0\")", constraint, match[0], agentVersionVariable)
		}
		if value, err := strconv.Atoi(patch); err == nil && value != 0 {
			return fmt.Errorf("version constraint %q uses a patch-level version (%s); Fleet evaluates %s as <major>.<minor>.0, so use a major.minor boundary (e.g. \">=9.5.0\" instead of \">=9.4.4\")", constraint, match[0], agentVersionVariable)
		}
	}
	return nil
}

// argumentSource returns a helper argument as it would be written in the template.
func argumentSource(node ast.Node) string {
	switch n := node.(type) {
	case *ast.PathExpression:
		return n.Original
	case *ast.StringLiteral:
		return strconv.Quote(n.Value)
	case *ast.NumberLiteral:
		return n.Original
	case *ast.BooleanLiteral:
		return n.Original
	case *ast.SubExpression:
		return "a subexpression"
	default:
		return node.String()
	}
}

// helperCall is a call to a helper found in a template. block is true when the
// call opens a block ({{#helper ...}}), and false when it is inline ({{helper ...}})
// or a subexpression ((helper ...)).
type helperCall struct {
	*ast.Expression
	block bool
}

// findHelperCalls returns the calls to the given helper in the template, at any nesting depth.
func findHelperCalls(node ast.Node, helper string) []helperCall {
	var calls []helperCall
	var walk func(node ast.Node)
	visitExpression := func(expr *ast.Expression, block bool) {
		if expr == nil {
			return
		}
		if expr.HelperName() == helper {
			calls = append(calls, helperCall{Expression: expr, block: block})
		}
		for _, param := range expr.Params {
			walk(param)
		}
		walk(expr.Hash)
	}
	walk = func(node ast.Node) {
		switch n := node.(type) {
		case *ast.Program:
			if n == nil {
				return
			}
			for _, statement := range n.Body {
				walk(statement)
			}
		case *ast.MustacheStatement:
			walk(n.Expression)
		case *ast.BlockStatement:
			visitExpression(n.Expression, true)
			walk(n.Program)
			walk(n.Inverse)
		case *ast.PartialStatement:
			for _, param := range n.Params {
				walk(param)
			}
			walk(n.Hash)
		case *ast.SubExpression:
			walk(n.Expression)
		case *ast.Hash:
			if n == nil {
				return
			}
			for _, pair := range n.Pairs {
				walk(pair.Val)
			}
		case *ast.Expression:
			visitExpression(n, false)
		}
	}
	walk(node)
	return calls
}
