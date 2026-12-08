package command

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"cloudcc-customization-expert-go/internal/docs"
	"cloudcc-customization-expert-go/internal/domaincatalog"
	"cloudcc-customization-expert-go/internal/expressionsyntax"
	"cloudcc-customization-expert-go/internal/governance"
	"cloudcc-customization-expert-go/internal/horizontalui"
	"cloudcc-customization-expert-go/internal/modules"
	"cloudcc-customization-expert-go/internal/msapi"
	"cloudcc-customization-expert-go/internal/openapi"
	"cloudcc-customization-expert-go/internal/projectlayout"
	"cloudcc-customization-expert-go/internal/projectoutputs"
	"cloudcc-customization-expert-go/internal/provider"
	"cloudcc-customization-expert-go/internal/target"
	"cloudcc-customization-expert-go/internal/testgovernance"
	"cloudcc-customization-expert-go/internal/version"
)

func Run(args []string, stdout io.Writer, stderr io.Writer, cwd string) int {
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			fmt.Fprintln(stderr, "cloudcc: cannot resolve current directory:", err)
			return 1
		}
	}
	if len(args) == 0 {
		return version.Help(stdout, stderr)
	}
	if args[0] == "doc" {
		if err := docs.Handle(args[1:], stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if len(args) == 1 {
		if err := version.Handle(args[0], nil, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}

	action, resource := args[0], args[1]
	rest := args[2:]

	if version.IsVersionAction(action) && resource != "version" && !(action == "doctor" && (resource == "classes" || resource == "provider" || resource == "platform" || resource == "project-layout" || resource == "project-governance" || resource == "project-outputs" || resource == "test-governance" || resource == "pagecomponent-build")) {
		if err := version.Handle(action, append([]string{resource}, rest...), stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}

	var err error
	switch {
	case resource == "project-layout" && (action == "init" || action == "doctor"):
		err = projectlayout.Handle(action, rest, stdout, cwd)
	case action == "doctor" && resource == "provider":
		projectPath := firstOr(rest, cwd)
		err = provider.WriteDoctor(projectPath, stdout)
	case action == "doctor" && resource == "platform":
		projectPath := firstOr(rest, cwd)
		err = target.WriteDoctor(projectPath, stdout)
	case action == "doctor" && resource == "project-governance":
		projectPath := firstOr(rest, cwd)
		err = governance.WriteDoctor(projectPath, stdout)
	case resource == "project-outputs" && (action == "init" || action == "doctor"):
		err = projectoutputs.Handle(action, rest, stdout, cwd)
	case resource == "test-governance" && (action == "init" || action == "doctor"):
		err = testgovernance.Handle(action, rest, stdout, cwd)
	case resource == "testing" && (action == "advise" || action == "decide" || action == "record"):
		err = testgovernance.Handle(action, rest, stdout, cwd)
	case resource == "msapi" || resource == "metadata":
		if err = provider.RequireMSAPI(firstOr(rest, cwd)); err == nil {
			err = msapi.Handle(action, resource, rest, stdout, cwd)
		}
	case msapi.IsDataIndexDomain(resource):
		if err = provider.RequireDomain(msapi.ProjectPath(rest, cwd), "dataIndex"); err == nil {
			err = msapi.HandleDataIndexDomain(action, rest, stdout, cwd)
		}
	case msapi.IsDataBulkDomain(resource):
		if err = provider.RequireDomain(msapi.ProjectPath(rest, cwd), "dataBulk"); err == nil {
			err = msapi.HandleDataBulkDomain(action, rest, stdout, cwd)
		}
	case msapi.IsMetadataDomainAction(action) && msapi.IsMetadataDomain(resource):
		err = msapi.Handle(action, "msapi", append([]string{resource}, rest...), stdout, cwd)
	case msapi.IsLowCodeShortcut(action, resource):
		err = handleLowCodeShortcut(action, resource, rest, stdout, stderr, cwd)
	case resource == "openapi":
		err = openapi.Handle(action, rest, stdout, stderr, cwd)
	default:
		err = modules.Handle(action, resource, rest, stdout, stderr, cwd)
	}
	if err != nil {
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "请查看帮助：cloudcc --help", err)
		fmt.Fprintln(stderr)
		return 1
	}
	return 0
}

func handleLowCodeShortcut(action string, resource string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	selection, err := provider.ResolveForArgs(args, cwd)
	if err != nil {
		return err
	}
	fmt.Fprintf(stderr, "cloudcc low-code provider: %s (%s; safety=%s)\n", selection.SelectedMode, selection.Reason, selection.SafetyLevel)
	if entry, ok := domaincatalog.FindResource(resource); ok && entry.Name == "compact-layouts" {
		supported := false
		for _, route := range entry.Routes {
			if route.Provider != selection.SelectedMode ||
				(route.Platform != "" && route.Platform != selection.PlatformMode) ||
				route.Availability == "unavailable" {
				continue
			}
			for _, allowed := range route.Actions {
				supported = supported || allowed == action
			}
		}
		if !supported {
			return fmt.Errorf("compactLayout %s is unavailable with %s %s; run cloudcc domain compactLayout",
				action, selection.PlatformMode, selection.SelectedMode)
		}
	}
	if selection.SelectedMode == provider.ModeMSAPI {
		return msapi.HandleLowCodeShortcut(action, resource, args, stdout, cwd)
	}
	if expressionsyntax.RequiresTargetSyntax(action, resource, args, cwd) {
		if _, err := expressionsyntax.ResolveUIAPI(expressionsyntax.ProjectPath(args, cwd)); err != nil {
			return err
		}
	}
	if resource == "application" && (action == "create" || action == "update") && applicationFooterToolsRequested(args, cwd) {
		return fmt.Errorf("application_footer_tools_require_msapi: footerTools is supported only by the MetadataService provider; existing UIAPI application commands remain available when footerTools is omitted")
	}
	if selection.PlatformMode == "horizontal" {
		return horizontalui.HandleLowCode(action, resource, args, stdout, cwd)
	}
	return modules.Handle(action, resource, args, stdout, stderr, cwd)
}

func applicationFooterToolsRequested(args []string, cwd string) bool {
	for _, arg := range args {
		raw := strings.TrimSpace(arg)
		if strings.HasPrefix(raw, "@") && len(raw) > 1 {
			path := strings.TrimSpace(strings.TrimPrefix(raw, "@"))
			if !filepath.IsAbs(path) {
				path = filepath.Join(cwd, path)
			}
			if content, err := os.ReadFile(path); err == nil {
				raw = string(content)
			}
		} else if decoded, err := url.QueryUnescape(raw); err == nil {
			raw = decoded
		}
		var value map[string]any
		if json.Unmarshal([]byte(raw), &value) == nil {
			if _, ok := value["footerTools"]; ok {
				return true
			}
		}
	}
	return false
}

func firstOr(values []string, fallback string) string {
	if len(values) == 0 {
		return fallback
	}
	return values[0]
}
