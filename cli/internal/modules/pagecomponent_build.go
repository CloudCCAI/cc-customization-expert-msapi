package modules

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"cloudcc-customization-expert-go/internal/jsonx"
)

//go:embed pagecomponent_build_assets/*
var pageComponentBuildAssets embed.FS

var pageComponentBuildFileNames = []string{
	"package.json",
	"package-lock.json",
	"vue.config.js",
	"babel.config.js",
}

type pageComponentBuildInitResult struct {
	ProjectPath string   `json:"projectPath"`
	Created     []string `json:"created"`
	Preserved   []string `json:"preserved"`
}

type pageComponentBuildResult struct {
	Name        string `json:"name"`
	Component   string `json:"component"`
	EntryPath   string `json:"entryPath"`
	EntryLayout string `json:"entryLayout"`
	BundlePath  string `json:"bundlePath"`
}

type pageComponentBuildOptions struct {
	ProjectPath string
	Bootstrap   bool
	Install     bool
}

type pageComponentProcessFunc func(dir string, env []string, stdout io.Writer, stderr io.Writer, command string, args ...string) error

var pageComponentProcessRunner pageComponentProcessFunc = runPageComponentProcess

func runPageComponentProcess(dir string, env []string, stdout io.Writer, stderr io.Writer, command string, args ...string) error {
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", filepath.Base(command), err)
	}
	return nil
}

func resolvePageComponentEntry(projectPath string, name string) (string, string, []string, error) {
	root := pageComponentDir(projectPath, name)
	candidates := []struct {
		path   string
		layout string
	}{
		{path: filepath.Join(root, name+".vue"), layout: "canonical"},
		{path: filepath.Join(root, "plugins", name, name+".vue"), layout: "legacy-plugins"},
	}
	checked := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		checked = append(checked, candidate.path)
		if info, err := os.Stat(candidate.path); err == nil && !info.IsDir() {
			return candidate.path, candidate.layout, checked, nil
		}
	}
	return "", "", checked, fmt.Errorf("pagecomponent entry not found; checked %s", strings.Join(checked, ", "))
}

func initPageComponentBuildWorkspace(projectPath string) (pageComponentBuildInitResult, error) {
	projectPath, err := filepath.Abs(projectPath)
	if err != nil {
		return pageComponentBuildInitResult{}, err
	}
	frontend := pageComponentFrontendDir(projectPath)
	if err := os.MkdirAll(frontend, 0755); err != nil {
		return pageComponentBuildInitResult{}, err
	}
	result := pageComponentBuildInitResult{ProjectPath: projectPath, Created: []string{}, Preserved: []string{}}
	for _, name := range pageComponentBuildFileNames {
		output := filepath.Join(frontend, name)
		rel := filepath.ToSlash(filepath.Join("frontend", name))
		if info, statErr := os.Stat(output); statErr == nil && !info.IsDir() {
			result.Preserved = append(result.Preserved, rel)
			continue
		} else if statErr == nil && info.IsDir() {
			return result, fmt.Errorf("pagecomponent build file path is a directory: %s", output)
		} else if !os.IsNotExist(statErr) {
			return result, statErr
		}
		data, readErr := pageComponentBuildAssets.ReadFile("pagecomponent_build_assets/" + name)
		if readErr != nil {
			return result, fmt.Errorf("read embedded pagecomponent build file %s: %w", name, readErr)
		}
		if writeErr := os.WriteFile(output, data, 0644); writeErr != nil {
			return result, writeErr
		}
		result.Created = append(result.Created, rel)
	}
	return result, nil
}

func pageComponentBuildEnvironment() []string {
	env := os.Environ()
	for _, value := range env {
		if strings.HasPrefix(value, "NODE_OPTIONS=") {
			return env
		}
	}
	return append(env, "NODE_OPTIONS=--openssl-legacy-provider")
}

func pageComponentVueCLIPath(projectPath string) string {
	name := "vue-cli-service"
	if runtime.GOOS == "windows" {
		name += ".cmd"
	}
	return filepath.Join(pageComponentFrontendDir(projectPath), "node_modules", ".bin", name)
}

func installPageComponentBuildDependencies(projectPath string, stdout io.Writer, stderr io.Writer) error {
	frontend := pageComponentFrontendDir(projectPath)
	return pageComponentProcessRunner(frontend, pageComponentBuildEnvironment(), stdout, stderr, "npm", "ci", "--no-audit", "--no-fund")
}

func buildPageComponent(projectPath string, name string, stdout io.Writer, stderr io.Writer) (pageComponentBuildResult, error) {
	projectPath, _ = filepath.Abs(projectPath)
	entry, layout, _, err := resolvePageComponentEntry(projectPath, name)
	if err != nil {
		return pageComponentBuildResult{}, err
	}
	localConfig, err := jsonx.ReadObjectFile(filepath.Join(pageComponentDir(projectPath, name), "config.json"))
	if err != nil {
		return pageComponentBuildResult{}, fmt.Errorf("cannot read pagecomponent config: %w", err)
	}
	pub, err := readPageComponentPublishData(projectPath, name, localConfig, map[string]any{})
	if err != nil {
		return pageComponentBuildResult{}, err
	}
	vueCLI := pageComponentVueCLIPath(projectPath)
	if info, statErr := os.Stat(vueCLI); statErr != nil || info.IsDir() {
		return pageComponentBuildResult{}, fmt.Errorf("pagecomponent build dependencies are not installed; run cloudcc init pagecomponent-build %s --install", projectPath)
	}
	pageRoot := filepath.Join(pageComponentFrontendDir(projectPath), "pagecomponents")
	relEntry, err := filepath.Rel(pageRoot, entry)
	if err != nil {
		return pageComponentBuildResult{}, err
	}
	tempName := ".cloudcc-pagecomponent-" + name + ".js"
	tempPath := filepath.Join(pageRoot, tempName)
	if err := writePageComponentBuildEntry(tempPath, filepath.ToSlash(relEntry), pub, localConfig); err != nil {
		return pageComponentBuildResult{}, err
	}
	defer os.Remove(tempPath)
	args := []string{"build", "--target", "lib", "--name", pub.Component, "--dest", "build", filepath.ToSlash(filepath.Join("pagecomponents", tempName))}
	if err := pageComponentProcessRunner(pageComponentFrontendDir(projectPath), pageComponentBuildEnvironment(), stdout, stderr, vueCLI, args...); err != nil {
		return pageComponentBuildResult{}, err
	}
	bundle := filepath.Join(pageComponentFrontendDir(projectPath), "build", pub.Component+".umd.min.js")
	if info, statErr := os.Stat(bundle); statErr != nil || info.IsDir() || info.Size() == 0 {
		return pageComponentBuildResult{}, fmt.Errorf("pagecomponent build did not produce %s", bundle)
	}
	return pageComponentBuildResult{
		Name:        name,
		Component:   pub.Component,
		EntryPath:   slashRelOrAbs(projectPath, entry),
		EntryLayout: layout,
		BundlePath:  slashRelOrAbs(projectPath, bundle),
	}, nil
}

func writePageComponentBuildEntry(path string, entry string, pub pageComponentPublishData, localConfig map[string]any) error {
	destroyTimeout := firstAny(localConfig["destroyTimeout"], 20*60*1000)
	var content string
	if pub.BuildVersion == "v2" {
		content = fmt.Sprintf(`import index from "./%s";
function install(Vue) {
  Vue.component("%s", index);
}
export default install;
if (typeof window !== "undefined" && window.Vue) {
  window.Vue.use(install);
  if (install.installed) install.installed = false;
}
`, entry, pub.Component)
	} else {
		content = fmt.Sprintf(`import Vue from "vue";
import VueCustomElement from "vue-custom-element";
Vue.use(VueCustomElement);
import index from "./%s";
Vue.customElement("%s", index, { destroyTimeout: %v });
`, entry, pub.Component, destroyTimeout)
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func handlePageComponentBuildWorkspace(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	projectPath := cwd
	install := false
	var positional []string
	for _, arg := range args {
		if arg == "--install" {
			install = true
			continue
		}
		positional = append(positional, arg)
	}
	if len(positional) > 0 && strings.TrimSpace(positional[0]) != "" {
		projectPath = positional[0]
	}
	switch action {
	case "init":
		result, err := initPageComponentBuildWorkspace(projectPath)
		if err != nil {
			return err
		}
		if install {
			if err := installPageComponentBuildDependencies(result.ProjectPath, stderr, stderr); err != nil {
				return err
			}
		}
		return printJSON(stdout, map[string]any{"workspace": result, "dependenciesInstalled": install})
	case "doctor":
		return doctorPageComponentBuild(projectPath, positional[1:], stdout)
	default:
		return fmt.Errorf("cloudcc init|doctor pagecomponent-build <projectPath> [name] [--install]")
	}
}

func doctorPageComponentBuild(projectPath string, names []string, stdout io.Writer) error {
	projectPath, _ = filepath.Abs(projectPath)
	frontend := pageComponentFrontendDir(projectPath)
	files := map[string]bool{}
	ready := true
	for _, name := range pageComponentBuildFileNames {
		_, err := os.Stat(filepath.Join(frontend, name))
		files[name] = err == nil
		ready = ready && err == nil
	}
	vueCLI := pageComponentVueCLIPath(projectPath)
	_, depErr := os.Stat(vueCLI)
	nodeVersion := pageComponentCommandVersion("node")
	npmVersion := pageComponentCommandVersion("npm")
	ready = ready && depErr == nil && nodeVersion != "" && npmVersion != ""
	result := map[string]any{
		"projectPath":       projectPath,
		"status":            map[bool]string{true: "ready", false: "needs-bootstrap"}[ready],
		"buildFiles":        files,
		"dependenciesReady": depErr == nil,
		"vueCliPath":        slashRelOrAbs(projectPath, vueCLI),
		"nodeVersion":       nodeVersion,
		"npmVersion":        npmVersion,
	}
	if len(names) > 0 && strings.TrimSpace(names[0]) != "" {
		entry, layout, checked, err := resolvePageComponentEntry(projectPath, strings.TrimSpace(names[0]))
		result["entry"] = map[string]any{"path": slashRelOrAbs(projectPath, entry), "layout": layout, "checked": slashRelList(projectPath, checked), "ready": err == nil}
		if err != nil {
			result["entryError"] = err.Error()
		}
	}
	return printJSON(stdout, result)
}

func pageComponentCommandVersion(command string) string {
	out, err := exec.Command(command, "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func resolvePageComponentVueData(localParsed bool, local map[string]any, remote map[string]any, existing bool) (map[string]any, string) {
	if localParsed {
		return local, "local-parsed"
	}
	if existing && remote != nil {
		return remote, "remote-preserved"
	}
	fillPageComponentDefaults(local)
	return local, "local-defaulted"
}

func decodePageComponentVueData(value any) map[string]any {
	if data, ok := value.(map[string]any); ok {
		return data
	}
	raw := strings.TrimSpace(fmt.Sprint(value))
	if raw == "" || raw == "<nil>" {
		return nil
	}
	var data map[string]any
	if json.Unmarshal([]byte(raw), &data) == nil {
		return data
	}
	return nil
}
