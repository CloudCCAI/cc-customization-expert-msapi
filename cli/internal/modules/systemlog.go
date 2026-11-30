package modules

import (
	"fmt"
	"io"
	"strings"

	"cloudcc-customization-expert-go/internal/config"
	"cloudcc-customization-expert-go/internal/jsonx"
)

// systemLogDevconsoleHeader mirrors the devconsole log envelope contract: the
// platform resolves orgId from head.accessToken, so accessToken must travel in
// the envelope head rather than an HTTP header.
func systemLogDevconsoleHeader(cfg config.Config) map[string]any {
	return map[string]any{
		"appType":     "lightning-devconsole",
		"appVersion":  "0.0.1",
		"accessToken": firstAny(config.String(cfg, "accessToken"), config.String(cfg, "pluginToken")),
		"source":      "lightning-devconsole",
		"version":     firstAny(config.String(cfg, "version"), "public"),
	}
}

func systemLogAPIPath(kind string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "info":
		return "/log/pc/systemInfoLog", nil
	case "error":
		return "/log/pc/systemErrorLog", nil
	default:
		return "", fmt.Errorf("systemLog kind must be info or error, got %q", strings.TrimSpace(kind))
	}
}

func handleSystemLog(action string, args []string, stdout io.Writer, _ io.Writer, cwd string) error {
	if action != "get" {
		return fmt.Errorf("unsupported systemLog action: %s; use cloudcc get systemLog <projectPath> <info|error> [encodedBodyJson|@file]", action)
	}
	if len(args) == 0 {
		return fmt.Errorf("cloudcc get systemLog <projectPath> <info|error> [encodedBodyJson|@file]")
	}
	projectPath := firstArg(args, cwd)
	kindIndex := 1
	if isSystemLogKind(args[0]) {
		projectPath = cwd
		kindIndex = 0
	}
	if len(args) <= kindIndex {
		return fmt.Errorf("cloudcc get systemLog <projectPath> <info|error> [encodedBodyJson|@file]")
	}
	kind := strings.ToLower(strings.TrimSpace(args[kindIndex]))
	apiPath, err := systemLogAPIPath(kind)
	if err != nil {
		return err
	}
	body := map[string]any{}
	bodyIndex := kindIndex + 1
	if len(args) > bodyIndex && strings.TrimSpace(args[bodyIndex]) != "" {
		parsed, parseErr := jsonx.ParseEncodedObject(args[bodyIndex], "systemLog "+kind)
		if parseErr != nil {
			return parseErr
		}
		body = parsed
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	var res map[string]any
	if err := postDevconsoleRawEnvelopeResponse(projectPath, cfg, apiPath, body, systemLogDevconsoleHeader, &res); err != nil {
		return err
	}
	label := "systemLog " + kind
	if err := requireCloudCCSuccess(res, label); err != nil {
		return err
	}
	return printJSON(stdout, res)
}

func isSystemLogKind(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "info", "error":
		return true
	default:
		return false
	}
}
