package modules

import (
	"archive/zip"
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const highcodeCapabilitiesFile = "highcode-capabilities.json"

type highcodeCapabilitiesOptions struct {
	ProjectPath string
	Keyword     string
	Resource    string
}

type highcodeCapabilitiesCatalog struct {
	SchemaVersion  string                    `json:"schemaVersion"`
	CatalogVersion int                       `json:"catalogVersion"`
	Authority      map[string]any            `json:"authority"`
	Libraries      []highcodeCapabilityEntry `json:"libraries"`
	Types          []highcodeCapabilityEntry `json:"types"`
	Contexts       map[string]any            `json:"contexts"`
}

type highcodeCapabilityEntry map[string]any

func handleHighcodeCapabilities(args []string, stdout io.Writer, cwd string) error {
	opts, err := parseHighcodeCapabilitiesOptions(args, cwd)
	if err != nil {
		return err
	}
	env := discoverClassDevEnvironment(classDevOptions{ProjectPath: opts.ProjectPath})
	if env.CompilerHome == "" || !isDir(env.CompilerHome) {
		return fmt.Errorf("packaged CloudCC compiler capability catalog is unavailable")
	}
	manifest, _, manifestDigest, problems := verifyClassCompilerBundle(env.CompilerHome)
	if len(problems) > 0 {
		return fmt.Errorf("cannot inspect compiler capabilities: %s", strings.Join(problems, "; "))
	}
	catalog, err := readHighcodeCapabilitiesCatalog(env.CompilerHome)
	if err != nil {
		return err
	}
	result := buildHighcodeCapabilitiesResult(opts, env, manifest, manifestDigest, catalog)
	return writeJSON(stdout, result)
}

func parseHighcodeCapabilitiesOptions(args []string, cwd string) (highcodeCapabilitiesOptions, error) {
	opts := highcodeCapabilitiesOptions{ProjectPath: cwd}
	positional := make([]string, 0, 2)
	for i := 0; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		switch {
		case arg == "--resource":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--resource requires classes, triggers, or timer")
			}
			i++
			opts.Resource = normalizeHighcodeCapabilityResource(args[i])
		case strings.HasPrefix(arg, "--resource="):
			opts.Resource = normalizeHighcodeCapabilityResource(strings.TrimPrefix(arg, "--resource="))
		case strings.HasPrefix(arg, "--"):
			return opts, fmt.Errorf("unknown highcode capabilities option: %s", arg)
		case arg != "":
			positional = append(positional, arg)
		}
	}
	if opts.Resource != "" && opts.Resource != "classes" && opts.Resource != "triggers" && opts.Resource != "timer" {
		return opts, fmt.Errorf("highcode capabilities resource must be classes, triggers, or timer")
	}
	if len(positional) > 0 && pathLooksLikeProject(positional[0]) {
		opts.ProjectPath = positional[0]
		positional = positional[1:]
	}
	if len(positional) > 0 {
		opts.Keyword = strings.Join(positional, " ")
	}
	return opts, nil
}

func normalizeHighcodeCapabilityResource(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "class", "classes":
		return "classes"
	case "trigger", "triggers":
		return "triggers"
	case "timer", "schedule":
		return "timer"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func pathLooksLikeProject(value string) bool {
	info, err := os.Stat(value)
	return err == nil && info.IsDir()
}

func readHighcodeCapabilitiesCatalog(home string) (highcodeCapabilitiesCatalog, error) {
	path := filepath.Join(home, highcodeCapabilitiesFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return highcodeCapabilitiesCatalog{}, fmt.Errorf("cannot read %s: %w", highcodeCapabilitiesFile, err)
	}
	var catalog highcodeCapabilitiesCatalog
	if err := json.Unmarshal(b, &catalog); err != nil {
		return catalog, fmt.Errorf("invalid %s: %w", highcodeCapabilitiesFile, err)
	}
	if catalog.SchemaVersion != "cloudcc-highcode-capabilities/v1" || catalog.CatalogVersion != 1 {
		return catalog, fmt.Errorf("unsupported high-code capabilities catalog %q version %d", catalog.SchemaVersion, catalog.CatalogVersion)
	}
	return catalog, nil
}

func buildHighcodeCapabilitiesResult(opts highcodeCapabilitiesOptions, env classDevEnvironment, manifest classCompilerManifest, manifestDigest string, catalog highcodeCapabilitiesCatalog) map[string]any {
	artifacts := make([]map[string]any, 0, len(manifest.Artifacts))
	for _, artifact := range manifest.Artifacts {
		path := filepath.Join(env.CompilerHome, filepath.FromSlash(artifact.Path))
		version, source := inspectJarVersion(path)
		artifacts = append(artifacts, map[string]any{
			"file": filepath.Base(path), "location": filepath.ToSlash(filepath.Dir(artifact.Path)),
			"version": version, "versionSource": source, "size": artifact.Size, "sha256": strings.ToLower(artifact.SHA256),
		})
	}
	keyword := strings.ToLower(strings.TrimSpace(opts.Keyword))
	types := filterHighcodeEntries(catalog.Types, keyword, opts.Resource)
	libraries := filterHighcodeLibraries(catalog.Libraries, types, keyword, opts.Resource)
	if keyword != "" {
		artifactNames := map[string]bool{}
		for _, library := range libraries {
			for _, name := range stringSlice(library["artifacts"]) {
				artifactNames[name] = true
			}
		}
		filtered := artifacts[:0]
		for _, artifact := range artifacts {
			if artifactNames[fmt.Sprint(artifact["file"])] {
				filtered = append(filtered, artifact)
			}
		}
		artifacts = filtered
	}
	contexts := catalog.Contexts
	if opts.Resource != "" {
		contexts = map[string]any{opts.Resource: catalog.Contexts[opts.Resource]}
	}
	authority := copyStringAnyMap(catalog.Authority)
	authority["compilerManifestSha256"] = manifestDigest
	authority["catalogSha256"] = highcodeCatalogDigest(env.CompilerHome)
	authority["compilerArtifactCount"] = len(manifest.Artifacts)
	authority["integrityVerified"] = env.IntegrityVerified
	authority["jdkRequiredForQuery"] = false
	return map[string]any{
		"schemaVersion": catalog.SchemaVersion,
		"status":        "available",
		"authority":     authority,
		"query":         map[string]any{"keyword": opts.Keyword, "resource": opts.Resource},
		"inventory":     map[string]any{"javaTarget": manifest.JavaTarget, "artifactCount": len(artifacts), "totalArtifactCount": len(manifest.Artifacts), "artifacts": artifacts},
		"libraries":     libraries,
		"types":         types,
		"contexts":      contexts,
		"agentRule":     "Query this catalog before writing a custom class, trigger, or timer. Do not use Fastjson. Target setup-svc remote validation remains final.",
		"discovery": map[string]any{
			"when":    "Before generating or editing custom-class, trigger, or timer SOURCE.",
			"command": "cloudcc capabilities highcode [projectPath] [keyword] --resource classes|triggers|timer",
			"docs":    []string{"cloudcc doc classes devguide", "cloudcc doc triggers devguide", "cloudcc doc timer devguide"},
		},
	}
}

func filterHighcodeLibraries(entries []highcodeCapabilityEntry, matchedTypes []highcodeCapabilityEntry, keyword string, resource string) []highcodeCapabilityEntry {
	owners := map[string]bool{}
	for _, entry := range matchedTypes {
		if owner := strings.TrimSpace(fmt.Sprint(entry["library"])); owner != "" {
			owners[owner] = true
		}
	}
	result := make([]highcodeCapabilityEntry, 0, len(entries))
	for _, entry := range entries {
		if resource != "" && !containsFold(stringSlice(entry["availableIn"]), resource) {
			continue
		}
		matched := keyword == "" || owners[strings.TrimSpace(fmt.Sprint(entry["id"]))]
		if !matched {
			b, _ := json.Marshal(entry)
			matched = strings.Contains(strings.ToLower(string(b)), keyword)
		}
		if matched {
			result = append(result, entry)
		}
	}
	return result
}

func filterHighcodeEntries(entries []highcodeCapabilityEntry, keyword string, resource string) []highcodeCapabilityEntry {
	result := make([]highcodeCapabilityEntry, 0, len(entries))
	for _, entry := range entries {
		if resource != "" && !containsFold(stringSlice(entry["availableIn"]), resource) {
			continue
		}
		if keyword != "" {
			b, _ := json.Marshal(entry)
			if !strings.Contains(strings.ToLower(string(b)), keyword) {
				continue
			}
		}
		result = append(result, entry)
	}
	return result
}

func stringSlice(value any) []string {
	values, _ := value.([]any)
	result := make([]string, 0, len(values))
	for _, item := range values {
		result = append(result, strings.TrimSpace(fmt.Sprint(item)))
	}
	if typed, ok := value.([]string); ok {
		return typed
	}
	return result
}

func containsFold(values []string, expected string) bool {
	for _, value := range values {
		if strings.EqualFold(value, expected) {
			return true
		}
	}
	return false
}

func inspectJarVersion(path string) (string, string) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return inferJarFilenameVersion(filepath.Base(path)), "filename"
	}
	defer reader.Close()
	properties := make([]string, 0)
	manifestVersion := ""
	for _, file := range reader.File {
		name := filepath.ToSlash(file.Name)
		switch {
		case strings.HasPrefix(name, "META-INF/maven/") && strings.HasSuffix(name, "/pom.properties"):
			if version := readZipProperty(file, "version"); version != "" {
				properties = append(properties, version)
			}
		case strings.EqualFold(name, "META-INF/MANIFEST.MF"):
			if version := readZipManifestVersion(file); version != "" {
				manifestVersion = version
			}
		}
	}
	if len(properties) > 0 {
		sort.Strings(properties)
		return properties[0], "maven-pom-properties"
	}
	if manifestVersion != "" {
		return manifestVersion, "manifest"
	}
	version := inferJarFilenameVersion(filepath.Base(path))
	if version == "unknown" {
		return version, "unavailable"
	}
	return version, "filename"
}

func readZipProperty(file *zip.File, key string) string {
	reader, err := file.Open()
	if err != nil {
		return ""
	}
	defer reader.Close()
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, key+"=") {
			return strings.TrimSpace(strings.TrimPrefix(line, key+"="))
		}
	}
	return ""
}

func readZipManifestVersion(file *zip.File) string {
	reader, err := file.Open()
	if err != nil {
		return ""
	}
	defer reader.Close()
	preferred := map[string]int{"implementation-version": 1, "bundle-version": 2, "specification-version": 3}
	values := map[int]string{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), ":", 2)
		if len(parts) != 2 {
			continue
		}
		if rank, ok := preferred[strings.ToLower(strings.TrimSpace(parts[0]))]; ok {
			values[rank] = strings.TrimSpace(parts[1])
		}
	}
	for rank := 1; rank <= 3; rank++ {
		if values[rank] != "" {
			return values[rank]
		}
	}
	return ""
}

var jarFilenameVersionPattern = regexp.MustCompile(`(?:^|[-_])v?([0-9]+(?:[._-][0-9A-Za-z]+)+)$`)

func inferJarFilenameVersion(name string) string {
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	match := jarFilenameVersionPattern.FindStringSubmatch(base)
	if len(match) != 2 {
		return "unknown"
	}
	return strings.ReplaceAll(match[1], "_", ".")
}

func highcodeCatalogDigest(home string) string {
	b, err := os.ReadFile(filepath.Join(home, highcodeCapabilitiesFile))
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
