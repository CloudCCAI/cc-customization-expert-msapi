package modules

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"cloudcc-customization-expert-go/internal/config"
	"cloudcc-customization-expert-go/internal/jsonx"
)

const (
	classListEndpoint   = "/api/ccfag/list"
	classDetailEndpoint = "/api/ccfag/detail"
	classDeleteEndpoint = "/api/ccfag/delete"
)

type classCommandArgs struct {
	ProjectPath  string
	Value        string
	Force        bool
	ExpectedName string
	ProjectFirst bool
}

func handleClassesRemote(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	parsed, err := parseClassCommandArgs(action, args, cwd)
	if err != nil {
		return err
	}
	cfg, err := config.Load(parsed.ProjectPath)
	if err != nil {
		return err
	}
	if config.IsHorizontal(cfg) {
		normalized := []string{parsed.ProjectPath}
		if parsed.Value != "" {
			normalized = append(normalized, parsed.Value)
		}
		horizontalAction := action
		if action == "pullList" {
			fmt.Fprintln(stderr, "Warning: cloudcc pullList classes is deprecated; use cloudcc pull classes instead.")
			horizontalAction = "pull"
		}
		_, horizontalErr := horizontalCodeRemote(horizontalAction, "classes", normalized, stdout, parsed.ProjectPath)
		return horizontalErr
	}
	baseURL, err := classPublishBaseURL(cfg)
	if err != nil {
		return err
	}
	switch action {
	case "get":
		body, bodyErr := classListBody(parsed.Value)
		if bodyErr != nil {
			return bodyErr
		}
		response, requestErr := classListRemote(parsed.ProjectPath, cfg, baseURL, body)
		if requestErr != nil {
			return requestErr
		}
		return printJSON(stdout, response)
	case "detail":
		_, response, record, resolveErr := resolveClassDetail(parsed.ProjectPath, cfg, baseURL, parsed.Value)
		if resolveErr != nil {
			return resolveErr
		}
		if parsed.ExpectedName != "" && !classRecordMatches(record, parsed.ExpectedName) {
			return fmt.Errorf("class detail id %q does not match the compatibility name %q", parsed.Value, parsed.ExpectedName)
		}
		if parsed.ExpectedName != "" {
			fmt.Fprintln(stderr, "Warning: cloudcc detail classes <name> <id> is deprecated; use cloudcc detail classes <id|name|apiName> [projectPath].")
		}
		return printJSON(stdout, response)
	case "pull", "pullList":
		if action == "pullList" {
			fmt.Fprintln(stderr, "Warning: cloudcc pullList classes is deprecated; use cloudcc pull classes instead.")
		}
		return classPull(parsed, cfg, baseURL, stdout)
	case "delete":
		id, _, _, resolveErr := resolveClassDetail(parsed.ProjectPath, cfg, baseURL, parsed.Value)
		if resolveErr != nil {
			return resolveErr
		}
		var response map[string]any
		if requestErr := postClassAbsoluteResponse(parsed.ProjectPath, cfg, baseURL+classDeleteEndpoint, map[string]any{"id": id}, &response); requestErr != nil {
			return requestErr
		}
		if message := cloudCCResponseFailure(response); message != "" {
			return fmt.Errorf("class delete failed: %s", message)
		}
		return printJSON(stdout, response)
	default:
		return fmt.Errorf("unsupported classes action: %s", action)
	}
}

func parseClassCommandArgs(action string, args []string, cwd string) (classCommandArgs, error) {
	parsed := classCommandArgs{ProjectPath: cwd}
	positional := make([]string, 0, len(args))
	for _, arg := range args {
		switch arg {
		case "--force":
			if action != "pull" && action != "pullList" {
				return parsed, fmt.Errorf("--force is only supported by cloudcc pull classes")
			}
			parsed.Force = true
		default:
			if strings.HasPrefix(arg, "--") {
				return parsed, fmt.Errorf("unknown classes option: %s", arg)
			}
			positional = append(positional, arg)
		}
	}
	if action == "get" {
		switch len(positional) {
		case 0:
			return parsed, nil
		case 1:
			if isClassProjectPath(positional[0]) {
				parsed.ProjectPath = positional[0]
			} else {
				parsed.Value = positional[0]
			}
			return parsed, nil
		case 2:
			if isClassProjectPath(positional[0]) {
				parsed.ProjectPath, parsed.Value, parsed.ProjectFirst = positional[0], positional[1], true
				return parsed, nil
			}
			if isClassProjectPath(positional[1]) {
				parsed.Value, parsed.ProjectPath = positional[0], positional[1]
				return parsed, nil
			}
		}
		return parsed, fmt.Errorf("cloudcc get classes [listFilterJson|searchName] [projectPath]")
	}
	if len(positional) == 0 {
		return parsed, fmt.Errorf("cloudcc %s classes <id|name|apiName> [projectPath]", action)
	}
	if len(positional) == 1 {
		parsed.Value = positional[0]
		return parsed, nil
	}
	if len(positional) == 2 {
		if isClassProjectPath(positional[0]) {
			parsed.ProjectPath, parsed.Value, parsed.ProjectFirst = positional[0], positional[1], true
			return parsed, nil
		}
		if isClassProjectPath(positional[1]) {
			parsed.Value, parsed.ProjectPath = positional[0], positional[1]
			return parsed, nil
		}
		if action == "detail" {
			parsed.ExpectedName, parsed.Value = positional[0], positional[1]
			return parsed, nil
		}
	}
	return parsed, fmt.Errorf("cloudcc %s classes <id|name|apiName> [projectPath]", action)
}

func isClassProjectPath(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(value, "cloudcc-cli.config.json")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(value, "cloudcc-cli.config.js")); err == nil {
		return true
	}
	if root, err := jsonx.ReadObjectFile(filepath.Join(value, "package.json")); err == nil && root["devConsoleConfig"] != nil {
		return true
	}
	return false
}

func classListBody(raw string) (map[string]any, error) {
	body := map[string]any{
		"sname": "", "fid": "", "shownum": "25", "showpage": "1",
		"rptcond": "lastmodifydate", "rptorder": "desc",
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return body, nil
	}
	filter, err := jsonx.ParseEncodedObject(raw, "cloudcc get classes")
	if err != nil {
		if strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "%7B") || strings.HasPrefix(raw, "%7b") || strings.HasPrefix(raw, "@") {
			return nil, err
		}
		body["sname"] = raw
		return body, nil
	}
	allowed := map[string]bool{"sname": true, "fid": true, "shownum": true, "showpage": true, "rptcond": true, "rptorder": true}
	for key, value := range filter {
		if !allowed[key] {
			return nil, fmt.Errorf("unknown classes list filter %q", key)
		}
		switch key {
		case "shownum", "showpage":
			normalized, normalizeErr := positiveClassListInteger(key, value)
			if normalizeErr != nil {
				return nil, normalizeErr
			}
			body[key] = normalized
		case "rptcond":
			normalized := strings.ToLower(strings.TrimSpace(fmt.Sprint(value)))
			if !map[string]bool{"name": true, "apiname": true, "createdate": true, "lastmodifydate": true, "lastcompiledate": true}[normalized] {
				return nil, fmt.Errorf("classes rptcond must be one of name, apiname, createdate, lastmodifydate, lastcompiledate")
			}
			body[key] = normalized
		case "rptorder":
			normalized := strings.ToLower(strings.TrimSpace(fmt.Sprint(value)))
			if normalized != "asc" && normalized != "desc" {
				return nil, fmt.Errorf("classes rptorder must be asc or desc")
			}
			body[key] = normalized
		case "sname", "fid":
			normalized, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf("classes %s must be a string", key)
			}
			body[key] = strings.TrimSpace(normalized)
		default:
			return nil, fmt.Errorf("unsupported classes list filter %q", key)
		}
	}
	return body, nil
}

func positiveClassListInteger(name string, value any) (string, error) {
	raw := strings.TrimSpace(fmt.Sprint(value))
	if strings.HasSuffix(raw, ".0") {
		raw = strings.TrimSuffix(raw, ".0")
	}
	number, err := strconv.Atoi(raw)
	if err != nil || number < 1 {
		return "", fmt.Errorf("classes %s must be a positive integer", name)
	}
	return strconv.Itoa(number), nil
}

func classListRemote(projectPath string, cfg config.Config, baseURL string, body map[string]any) (map[string]any, error) {
	var response map[string]any
	if err := postClassAbsoluteResponse(projectPath, cfg, baseURL+classListEndpoint, body, &response); err != nil {
		return nil, err
	}
	if message := cloudCCResponseFailure(response); message != "" {
		return nil, fmt.Errorf("class list failed: %s", message)
	}
	return response, nil
}

func resolveClassDetail(projectPath string, cfg config.Config, baseURL string, selector string) (string, map[string]any, map[string]any, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return "", nil, nil, fmt.Errorf("class selector is required")
	}
	if filepath.Base(selector) == selector {
		if local, err := jsonx.ReadObjectFile(filepath.Join(projectPath, "backend", "classes", selector, "config.json")); err == nil {
			if localID := strings.TrimSpace(fmt.Sprint(configID(local))); localID != "" && localID != "<nil>" {
				response, record, detailErr := validatedClassDetail(projectPath, cfg, baseURL, localID)
				if detailErr == nil && classRecordMatches(record, selector) {
					return localID, response, record, nil
				}
			}
		}
	}
	directResponse, directRecord, directErr := validatedClassDetail(projectPath, cfg, baseURL, selector)
	if directErr == nil {
		return selector, directResponse, directRecord, nil
	}
	id, err := resolveClassIDByExactName(projectPath, cfg, baseURL, selector)
	if err != nil {
		if directErr != nil {
			return "", nil, nil, fmt.Errorf("class selector %q failed direct detail (%v) and exact-name resolution (%v)", selector, directErr, err)
		}
		return "", nil, nil, err
	}
	response, record, err := validatedClassDetail(projectPath, cfg, baseURL, id)
	if err != nil {
		return "", nil, nil, err
	}
	if !classRecordMatches(record, selector) {
		return "", nil, nil, fmt.Errorf("class detail for resolved id %q does not match selector %q", id, selector)
	}
	return id, response, record, nil
}

func validatedClassDetail(projectPath string, cfg config.Config, baseURL string, id string) (map[string]any, map[string]any, error) {
	response, err := classDetail(projectPath, cfg, baseURL, id)
	if err != nil {
		return nil, nil, err
	}
	record := classDetailRecord(response)
	if record == nil {
		return nil, nil, fmt.Errorf("class detail for id %q contained no class record", id)
	}
	actualID := anyString(record["id"])
	if actualID == "" || actualID != strings.TrimSpace(id) {
		return nil, nil, fmt.Errorf("class detail id %q does not match requested id %q", actualID, id)
	}
	return response, record, nil
}

func resolveClassIDByExactName(projectPath string, cfg config.Config, baseURL string, selector string) (string, error) {
	matches := map[string]bool{}
	for page := 1; page <= 1000; page++ {
		body, _ := classListBody("")
		body["sname"] = selector
		body["shownum"] = "100"
		body["showpage"] = strconv.Itoa(page)
		response, err := classListRemote(projectPath, cfg, baseURL, body)
		if err != nil {
			return "", err
		}
		for _, record := range classListRecords(response) {
			if classRecordMatches(record, selector) {
				if id := strings.TrimSpace(fmt.Sprint(record["id"])); id != "" && id != "<nil>" {
					matches[id] = true
				}
			}
		}
		allPages := 1
		if raw := recursiveFirstStringValue(response, "allpage"); raw != "" {
			if parsed, parseErr := strconv.Atoi(strings.TrimSpace(raw)); parseErr == nil && parsed > 0 {
				allPages = parsed
			}
		}
		if page >= allPages {
			break
		}
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("class %q was not found by exact name or API name", selector)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple classes exactly match %q; refusing to choose one", selector)
	}
	for id := range matches {
		return id, nil
	}
	return "", fmt.Errorf("class %q was not found", selector)
}

func classListRecords(response map[string]any) []map[string]any {
	data, _ := response["data"].(map[string]any)
	items, _ := data["list"].([]any)
	records := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if record, ok := item.(map[string]any); ok {
			records = append(records, record)
		}
	}
	return records
}

func classDetailRecord(response map[string]any) map[string]any {
	data, _ := response["data"].(map[string]any)
	if data == nil {
		return nil
	}
	if record, ok := data["trigger"].(map[string]any); ok && record != nil {
		return record
	}
	return nil
}

func classRecordMatches(record map[string]any, selector string) bool {
	selector = strings.TrimSpace(selector)
	for _, key := range []string{"name", "apiname", "apiName"} {
		if value := strings.TrimSpace(fmt.Sprint(record[key])); value != "" && value != "<nil>" && value == selector {
			return true
		}
	}
	return false
}

func classPull(parsed classCommandArgs, cfg config.Config, baseURL string, stdout io.Writer) error {
	id, _, record, err := resolveClassDetail(parsed.ProjectPath, cfg, baseURL, parsed.Value)
	if err != nil {
		return err
	}
	remoteSource, _ := record["source"].(string)
	if strings.TrimSpace(remoteSource) == "" {
		return fmt.Errorf("class %q detail did not return source", parsed.Value)
	}
	className, err := pulledClassName(remoteSource)
	if err != nil {
		return err
	}
	if remoteName := firstNonBlankString(anyString(record["apiname"]), anyString(record["apiName"]), anyString(record["name"])); remoteName != "" && remoteName != className {
		return fmt.Errorf("remote class identity %q does not match source public class %q", remoteName, className)
	}
	classDir := backendResourcePath(parsed.ProjectPath, "classes", className)
	sourcePath := filepath.Join(classDir, className+".java")
	configPath := filepath.Join(classDir, "config.json")
	overwritten := false
	if _, statErr := os.Stat(sourcePath); statErr == nil {
		localSource, readErr := readMarkedSource(sourcePath)
		if readErr != nil {
			return readErr
		}
		if localSource != classMarkedSource(remoteSource) {
			if !parsed.Force {
				return fmt.Errorf("refusing to overwrite locally modified class %s; rerun with --force after reviewing the difference", className)
			}
			overwritten = true
		}
	} else if !os.IsNotExist(statErr) {
		return statErr
	}
	localConfig := map[string]any{}
	if _, statErr := os.Stat(configPath); statErr == nil {
		existing, readErr := jsonx.ReadObjectFile(configPath)
		if readErr != nil {
			return fmt.Errorf("read existing class config %s: %w", configPath, readErr)
		}
		localConfig = existing
	} else if !os.IsNotExist(statErr) {
		return fmt.Errorf("inspect existing class config %s: %w", configPath, statErr)
	}
	localConfig["id"] = id
	localConfig["name"] = className
	localConfig["apiname"] = firstNonBlankString(anyString(record["apiname"]), anyString(record["apiName"]), className)
	localConfig["version"] = firstNonBlankString(anyString(record["version"]), highCodeDefaultVersion)
	localConfig["folderId"] = firstNonBlankString(anyString(record["folderId"]), anyString(record["folderid"]), "wgd")
	localConfig["interface"] = true
	if remark := anyString(record["remark"]); remark != "" {
		localConfig["remark"] = remark
	}
	if supportMCP, exists := record["support_mcp"]; exists {
		localConfig["support_mcp"] = supportMCP
	}
	configBytes, err := json.MarshalIndent(localConfig, "", "  ")
	if err != nil {
		return err
	}
	configBytes = append(configBytes, '\n')
	wrapped := renderLocalClassSource(className, remoteSource)
	if err := writeClassFilesRollbackSafe(classDir, []classFileUpdate{
		{Path: sourcePath, Data: []byte(wrapped), Mode: 0o644, Prefix: ".cloudcc-class-source-*"},
		{Path: configPath, Data: configBytes, Mode: 0o644, Prefix: ".cloudcc-class-config-*"},
	}); err != nil {
		return err
	}
	return printJSON(stdout, map[string]any{
		"status": "pulled", "resource": "classes", "id": id, "name": className,
		"path": classDir, "sourceSha256": sourceDigest(remoteSource), "overwritten": overwritten,
	})
}

func pulledClassName(source string) (string, error) {
	var topLevel []javaTypeDeclaration
	for _, declaration := range javaNamedTypeDeclarations(source) {
		if declaration.depth == 0 {
			topLevel = append(topLevel, declaration)
		}
	}
	if len(topLevel) != 1 || topLevel[0].kind != "class" || !topLevel[0].modifiers["public"] {
		return "", fmt.Errorf("remote class source must contain exactly one top-level public class")
	}
	name := topLevel[0].name
	if violations, _ := javaSourceStructurePolicy(source, name); len(violations) > 0 {
		return "", fmt.Errorf("remote class source violates CloudCC structure policy: %s", strings.Join(violations, "; "))
	}
	return name, nil
}

func renderLocalClassSource(name string, source string) string {
	if !strings.HasSuffix(source, "\n") {
		source += "\n"
	}
	return "package classes." + name + ";\n\nimport com.cloudcc.core.*;\n\n" +
		"// Local editor package only; CloudCC injects the runtime package and imports at publish time.\n" +
		"// Before editing SOURCE, run: cloudcc capabilities highcode <projectPath> --resource classes\n" +
		"// @SOURCE_CONTENT_START\n" + source + "// @SOURCE_CONTENT_END\n"
}

func classMarkedSource(source string) string {
	if strings.HasSuffix(source, "\r\n") {
		return strings.TrimSuffix(source, "\r\n")
	}
	return strings.TrimSuffix(source, "\n")
}

type classFileUpdate struct {
	Path   string
	Data   []byte
	Mode   os.FileMode
	Prefix string
}

type stagedClassFile struct {
	classFileUpdate
	TempPath   string
	BackupPath string
	Committed  bool
}

var classRenameFile = os.Rename

func writeClassFilesRollbackSafe(dir string, updates []classFileUpdate) (resultErr error) {
	_, dirStatErr := os.Stat(dir)
	dirExisted := dirStatErr == nil
	if dirStatErr != nil && !os.IsNotExist(dirStatErr) {
		return dirStatErr
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	staged := make([]stagedClassFile, 0, len(updates))
	defer func() {
		for _, file := range staged {
			if file.TempPath != "" {
				_ = os.Remove(file.TempPath)
			}
			if resultErr == nil && file.BackupPath != "" {
				_ = os.Remove(file.BackupPath)
			}
		}
		if resultErr != nil && !dirExisted {
			_ = os.Remove(dir)
		}
	}()

	for _, update := range updates {
		temp, err := os.CreateTemp(dir, update.Prefix)
		if err != nil {
			return err
		}
		tempPath := temp.Name()
		file := stagedClassFile{classFileUpdate: update, TempPath: tempPath}
		staged = append(staged, file)
		if err = temp.Chmod(update.Mode); err == nil {
			_, err = temp.Write(update.Data)
		}
		if err == nil {
			err = temp.Sync()
		}
		if closeErr := temp.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}

	rollback := func(cause error) error {
		var rollbackErr error
		for i := len(staged) - 1; i >= 0; i-- {
			file := &staged[i]
			if file.Committed {
				if err := os.Remove(file.Path); err != nil && !os.IsNotExist(err) && rollbackErr == nil {
					rollbackErr = err
				}
			}
			if file.BackupPath != "" {
				if err := classRenameFile(file.BackupPath, file.Path); err != nil && rollbackErr == nil {
					rollbackErr = err
				} else if err == nil {
					file.BackupPath = ""
				}
			}
		}
		if rollbackErr != nil {
			return fmt.Errorf("%w; rollback failed: %v", cause, rollbackErr)
		}
		return cause
	}

	for i := range staged {
		file := &staged[i]
		if _, err := os.Stat(file.Path); err == nil {
			backup, backupErr := os.CreateTemp(dir, ".cloudcc-class-backup-*")
			if backupErr != nil {
				return rollback(backupErr)
			}
			backupPath := backup.Name()
			if closeErr := backup.Close(); closeErr != nil {
				_ = os.Remove(backupPath)
				return rollback(closeErr)
			}
			if removeErr := os.Remove(backupPath); removeErr != nil {
				_ = os.Remove(backupPath)
				return rollback(removeErr)
			}
			if err := classRenameFile(file.Path, backupPath); err != nil {
				return rollback(err)
			}
			file.BackupPath = backupPath
		} else if !os.IsNotExist(err) {
			return rollback(err)
		}
		if err := classRenameFile(file.TempPath, file.Path); err != nil {
			return rollback(fmt.Errorf("commit class file %s: %w", file.Path, err))
		}
		file.TempPath = ""
		file.Committed = true
	}
	return nil
}
