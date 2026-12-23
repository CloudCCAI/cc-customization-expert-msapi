package msapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"cloudcc-customization-expert-go/internal/dynamiclayout"
)

var lowCodeShortcutDomains = map[string]string{
	"approval":               "approval-processes",
	"approvalProcess":        "approval-processes",
	"apiRegistrar":           "api-registrars",
	"apiRegister":            "api-registrars",
	"api-registrar":          "api-registrars",
	"api-register":           "api-registrars",
	"apiregistrar":           "api-registrars",
	"apiregister":            "api-registrars",
	"api-registrars":         "api-registrars",
	"application":            "applications",
	"button":                 "buttons",
	"customSetting":          "custom-settings",
	"ccchat":                 "ccchat",
	"ccChat":                 "ccchat",
	"ccchatSetting":          "ccchat",
	"ccchatFeedTracking":     "ccchat",
	"feedTracking":           "ccchat",
	"ccchat-settings":        "ccchat",
	"ccchat-feed-tracking":   "ccchat",
	"mobileSetting":          "mobile-settings",
	"mobileSettings":         "mobile-settings",
	"mobile-setting":         "mobile-settings",
	"mobile-settings":        "mobile-settings",
	"dupeCatcher":            "dupe-catchers",
	"dashboard":              "dashboards",
	"dashboardFolder":        "dashboards",
	"dashboard-folder":       "dashboards",
	"dashboardfolder":        "dashboards",
	"fields":                 "fields",
	"field":                  "fields",
	"fieldId":                "fields",
	"fieldDependency":        "field-dependencies",
	"field-dependency":       "field-dependencies",
	"field-dependencies":     "field-dependencies",
	"lookupFilter":           "lookup-filters",
	"lookup-filter":          "lookup-filters",
	"lookup-filters":         "lookup-filters",
	"searchLayout":           "search-layouts",
	"search-layout":          "search-layouts",
	"search-layouts":         "search-layouts",
	"masterDetailAdd":        "master-detail-adds",
	"master-detail-add":      "master-detail-adds",
	"master-detail-adds":     "master-detail-adds",
	"fieldTracking":          "field-tracking",
	"fieldTrack":             "field-tracking",
	"field-tracking":         "field-tracking",
	"detailPageReport":       "detail-page-reports",
	"detail-page-report":     "detail-page-reports",
	"detailPageChart":        "detail-page-reports",
	"detail-page-chart":      "detail-page-reports",
	"companyFiscalYear":      "fiscal-years",
	"company-fiscal-year":    "fiscal-years",
	"fiscalYear":             "fiscal-years",
	"fiscal-year":            "fiscal-years",
	"fiscalYears":            "fiscal-years",
	"fiscalyears":            "fiscal-years",
	"fiscal-years":           "fiscal-years",
	"globalSelectList":       "global-select-lists",
	"area":                   "areas",
	"areas":                  "areas",
	"hierarchicalStructure":  "areas",
	"hierarchical-structure": "areas",
	"region":                 "areas",
	"currency":               "currencies",
	"currencies":             "currencies",
	"companyCurrency":        "currencies",
	"company-currency":       "currencies",
	"companyCurrencySet":     "currencies",
	"currencyManage":         "currencies",
	"currency-management":    "currencies",
	"identityProvider":       "identity-providers",
	"menu":                   "menus",
	"object":                 "objects",
	"pagelayout":             "layouts",
	"permission":             "permissions",
	"profile":                "profiles",
	"publicGroup":            "public-groups",
	"publicGroups":           "public-groups",
	"public-group":           "public-groups",
	"public-groups":          "public-groups",
	"public_group":           "public-groups",
	"publicgroup":            "public-groups",
	"queue":                  "queues",
	"marketSea":              "market-seas",
	"marketsea":              "market-seas",
	"market-sea":             "market-seas",
	"market-seas":            "market-seas",
	"market_sea":             "market-seas",
	"pool":                   "market-seas",
	"compactLayout":          "compact-layouts",
	"compact-layout":         "compact-layouts",
	"compact-layouts":        "compact-layouts",
	"emailTemplate":          "email-templates",
	"emailTemplateFolder":    "email-templates",
	"recordType":             "record-types",
	"report":                 "reports",
	"reportMatrix":           "reports",
	"reportRatio":            "reports",
	"reportSummary":          "reports",
	"reportTabular":          "reports",
	"reports":                "reports",
	"reportFolder":           "reports",
	"role":                   "roles",
	"sharingRule":            "sharing-rules",
	"singleSignOn":           "single-sign-ons",
	"validationRule":         "validation-rules",
	"view":                   "object-views",
	"workflow":               "workflows",
	"workflowRule":           "workflows",
	"workflowTask":           "workflow-tasks",
	"workflow-task":          "workflow-tasks",
	"workflowEmailAlert":     "workflow-email-alerts",
	"workflow-email-alert":   "workflow-email-alerts",
	"workflowFieldUpdate":    "workflow-field-updates",
	"workflow-field-update":  "workflow-field-updates",
}

var lowCodeShortcutActions = map[string]bool{
	"get":                                true,
	"detail":                             true,
	"getList":                            true,
	"newInfo":                            true,
	"editInfo":                           true,
	"validDelete":                        true,
	"create":                             true,
	"createQuarter":                      true,
	"create-quarter":                     true,
	"createFiscalQuarter":                true,
	"create-fiscal-quarter":              true,
	"register":                           true,
	"update":                             true,
	"replace":                            true,
	"upsert":                             true,
	"updateQuarter":                      true,
	"update-quarter":                     true,
	"updateFiscalQuarter":                true,
	"update-fiscal-quarter":              true,
	"saveFiscalQuarter":                  true,
	"save-fiscal-quarter":                true,
	"save":                               true,
	"updateRate":                         true,
	"update-rate":                        true,
	"updateRates":                        true,
	"update-rates":                       true,
	"createDatedRate":                    true,
	"create-dated-rate":                  true,
	"updateDatedRate":                    true,
	"update-dated-rate":                  true,
	"deleteDatedRate":                    true,
	"delete-dated-rate":                  true,
	"enableAdvanced":                     true,
	"enable-advanced":                    true,
	"disableAdvanced":                    true,
	"disable-advanced":                   true,
	"changeCorporate":                    true,
	"change-corporate":                   true,
	"modify":                             true,
	"editSave":                           true,
	"saveDependency":                     true,
	"save-dependency":                    true,
	"assignPicklistValues":               true,
	"assign-picklist-values":             true,
	"assign":                             true,
	"move":                               true,
	"add":                                true,
	"remove":                             true,
	"delete":                             true,
	"deleteQuarter":                      true,
	"delete-quarter":                     true,
	"deleteFiscalQuarter":                true,
	"delete-fiscal-quarter":              true,
	"delFiscalQuarter":                   true,
	"del-fiscal-quarter":                 true,
	"enable":                             true,
	"disable":                            true,
	"activate":                           true,
	"deactivate":                         true,
	"purge":                              true,
	"runtime":                            true,
	"audit":                              true,
	"repair":                             true,
	"candidates":                         true,
	"settings":                           true,
	"replace-applications":               true,
	"replace-tabs":                       true,
	"replace-system-permissions":         true,
	"replace-object-permissions":         true,
	"replace-mobile-settings":            true,
	"replace-integrations":               true,
	"replace-field-security":             true,
	"replace-record-types":               true,
	"replace-login-times":                true,
	"create-login-ip":                    true,
	"update-login-ip":                    true,
	"delete-login-ip":                    true,
	"replace-encrypted-field-visibility": true,
	"update-password-policy":             true,
	"impact":                             true,
	"applyGlobalDependency":              true,
	"apply-global":                       true,
	"clear":                              true,
	"bindAction":                         true,
	"bind-action":                        true,
	"createAction":                       true,
	"create-action":                      true,
	"unbindAction":                       true,
	"unbind-action":                      true,
	"createTimeTrigger":                  true,
	"updateTimeTrigger":                  true,
	"deleteTimeTrigger":                  true,
	"createRecurringTrigger":             true,
	"updateRecurringTrigger":             true,
	"deleteRecurringTrigger":             true,
	"detail-rule":                        true,
	"detailRule":                         true,
	"create-rule":                        true,
	"createRule":                         true,
	"update-rule":                        true,
	"updateRule":                         true,
	"delete-rule":                        true,
	"deleteRule":                         true,
	"list-v2":                            true,
	"detail-v2":                          true,
	"copy":                               true,
	"set-default":                        true,
	"reorder":                            true,
	"reorder-public":                     true,
	"pin":                                true,
	"unpin":                              true,
	"limits":                             true,
	"switch":                             true,
	"configureLimits":                    true,
	"configure-limits":                   true,
	"upsertLimit":                        true,
	"upsert-limit":                       true,
	"deleteLimit":                        true,
	"delete-limit":                       true,
	"setSwitch":                          true,
	"set-switch":                         true,
}

// IsLowCodeShortcut returns true for legacy low-code metadata CLI shortcuts that
// must no longer fall through to setup-svc backed modules.
func IsLowCodeShortcut(action string, resource string) bool {
	domain, ok := lowCodeShortcutDomains[strings.TrimSpace(resource)]
	if domain == "compact-layouts" {
		return true
	}
	if strings.TrimSpace(action) == "capabilities" {
		return ok && (domain == "profiles" || domain == "search-layouts" || domain == "master-detail-adds" || domain == "roles" || domain == "public-groups" || domain == "mobile-settings" || domain == "queues" || domain == "market-seas" || domain == "email-templates" || domain == "dupe-catchers" || domain == "object-views" || resource == "dashboardFolder" || resource == "dashboard-folder" || resource == "dashboardfolder" || isWorkflowActionDomain(domain))
	}
	if !lowCodeShortcutActions[strings.TrimSpace(action)] {
		return false
	}
	return ok
}

// HandleLowCodeShortcut converts legacy low-code metadata shortcuts into the
// MetadataService channel. Writes create plans only; callers must apply the plan
// explicitly with cloudcc apply msapi <planId>.
func HandleLowCodeShortcut(action string, resource string, args []string, stdout io.Writer, cwd string) error {
	domain, ok := lowCodeShortcutDomains[strings.TrimSpace(resource)]
	if !ok {
		return fmt.Errorf("unsupported low-code metadata shortcut resource: %s", resource)
	}
	projectPath, rest := shortcutProjectPath(args, cwd)
	if domain == "compact-layouts" {
		return handleCompactLayoutShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "ccchat" {
		return handleCcchatShortcut(action, resource, projectPath, rest, stdout, cwd)
	}
	if domain == "mobile-settings" {
		return handleMobileSettingsShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "applications" && strings.TrimSpace(action) == "candidates" {
		return handleApplicationCandidatesShortcut(projectPath, rest, stdout, cwd)
	}
	if domain == "fields" && strings.TrimSpace(action) == "audit" {
		return handleFieldIdAuditShortcut(projectPath, rest, stdout, cwd)
	}
	if domain == "fields" && strings.TrimSpace(action) == "repair" {
		spec, operation, err := fieldIdRepairShortcutSpec(rest)
		if err != nil {
			return err
		}
		body, err := json.Marshal(spec)
		if err != nil {
			return err
		}
		return Handle("plan", "msapi", []string{projectPath, domain, string(body), operation}, stdout, cwd)
	}
	if domain == "fields" && strings.TrimSpace(action) == "candidates" {
		return handleFormulaFieldCandidatesShortcut(projectPath, rest, stdout, cwd)
	}
	if resource == "profile" {
		return handleProfileShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "permission" && isShortcutRead(action) {
		return handlePermissionSetReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "role" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "capabilities") {
		return handleRoleReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "public-groups" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "capabilities") {
		return handlePublicGroupReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "queues" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "capabilities" || strings.TrimSpace(action) == "impact") {
		return handleQueueReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "market-seas" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "capabilities" || strings.TrimSpace(action) == "limits" || strings.TrimSpace(action) == "switch" || strings.TrimSpace(action) == "impact" || strings.TrimSpace(action) == "audit") {
		return handleMarketSeaReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "email-templates" && (isShortcutRead(action) || strings.TrimSpace(action) == "capabilities" || strings.TrimSpace(action) == "impact") {
		return handleEmailTemplateReadShortcut(action, resource, projectPath, rest, stdout, cwd)
	}
	if domain == "dupe-catchers" && (isShortcutRead(action) || strings.TrimSpace(action) == "capabilities" ||
		strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "detail-rule" || strings.TrimSpace(action) == "detailRule") {
		return handleDupeCatcherReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isWorkflowActionDomain(domain) && (isShortcutRead(action) || strings.TrimSpace(action) == "capabilities" || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "impact") {
		return handleWorkflowActionReadShortcut(action, resource, domain, projectPath, rest, stdout, cwd)
	}
	if resource == "sharingRule" && isShortcutRead(action) {
		return handleSharingRuleReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "validationRule" && isShortcutRead(action) {
		return handleValidationRuleReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "field-dependencies" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates") {
		return handleFieldDependencyReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "lookup-filters" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates") {
		return handleLookupFilterReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "search-layouts" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "capabilities") {
		return handleSearchLayoutReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "master-detail-adds" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "capabilities") {
		return handleMasterDetailAddReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "field-tracking" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates") {
		return handleFieldTrackingReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if domain == "detail-page-reports" && (isShortcutRead(action) || strings.TrimSpace(action) == "candidates") {
		return handleDetailPageReportReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isApiRegistrarShortcutResource(resource) && isShortcutRead(action) {
		return handleApiRegistrarReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if (resource == "workflow" || resource == "workflowRule") && isShortcutRead(action) {
		return handleWorkflowReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "object" && isShortcutRead(action) {
		return handleObjectReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "fields" && isShortcutRead(action) {
		return handleFieldsReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "globalSelectList" && isShortcutRead(action) {
		return handleGlobalSelectReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "recordType" && isShortcutRead(action) {
		return handleRecordTypeReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "pagelayout" && isShortcutRead(action) {
		return handlePageLayoutReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "pagelayout" && strings.TrimSpace(action) == "assign" {
		spec, operation, err := pageLayoutShortcutSpec(action, rest)
		if err != nil {
			return err
		}
		body, err := json.Marshal(spec)
		if err != nil {
			return err
		}
		return Handle("plan", "msapi", []string{projectPath, domain, string(body), operation}, stdout, cwd)
	}
	if resource == "view" && (isShortcutRead(action) || strings.TrimSpace(action) == "capabilities" ||
		strings.TrimSpace(action) == "candidates" || strings.TrimSpace(action) == "list-v2" ||
		strings.TrimSpace(action) == "detail-v2") {
		return handleObjectViewReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "view" && (strings.TrimSpace(action) == "set-default" || strings.TrimSpace(action) == "reorder" ||
		strings.TrimSpace(action) == "reorder-public") {
		return handleObjectViewPreferenceShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isFiscalYearShortcutResource(resource) && isShortcutRead(action) {
		return handleFiscalYearReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isAreaShortcutResource(resource) && isShortcutRead(action) {
		return handleAreaReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isCurrencyShortcutResource(resource) && isShortcutRead(action) {
		return handleCurrencyReadShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isDirectQueryShortcutResource(resource) && isShortcutRead(action) {
		return handleDirectQueryReadShortcut(action, resource, projectPath, rest, stdout, cwd)
	}
	if resource == "reportMatrix" || resource == "reportRatio" ||
		resource == "reportSummary" || resource == "reportTabular" {
		return handleTypedReportShortcut(action, resource, projectPath, rest, stdout, cwd)
	}
	if resource == "report" || resource == "reports" {
		return handleReportShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "reportFolder" {
		return handleReportFolderShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "dashboardFolder" || resource == "dashboard-folder" || resource == "dashboardfolder" {
		return handleDashboardFolderShortcut(action, projectPath, rest, stdout, cwd)
	}
	if resource == "dashboard" {
		if isShortcutRead(action) {
			return handleDashboardReadShortcut(action, projectPath, rest, stdout, cwd)
		}
		return handleDashboardWriteShortcut(action, projectPath, rest, stdout, cwd)
	}
	if isShortcutRead(action) {
		return fmt.Errorf("cloudcc %s %s has no MetadataService read adapter", action, resource)
	}
	spec, operation, err := shortcutPlanSpec(action, resource, rest)
	if err != nil {
		return err
	}
	if resource == "view" && strings.TrimSpace(action) == "copy" {
		spec["viewContractVersion"] = 2
	}
	if operation == "create" && profileRelationCreateEligible(domain, spec) {
		if _, configured := spec["completeProfileRelations"]; !configured {
			spec["completeProfileRelations"] = true
		}
	}
	body, err := json.Marshal(spec)
	if err != nil {
		return err
	}
	return Handle("plan", "msapi", []string{projectPath, domain, string(body), operation}, stdout, cwd)
}

func profileRelationCreateEligible(domain string, spec map[string]any) bool {
	switch strings.TrimSpace(domain) {
	case "objects":
		_, batch := spec["objects"]
		return !batch
	case "fields":
		_, batch := spec["fields"]
		return !batch
	case "record-types":
		_, batch := spec["recordTypes"]
		return !batch
	case "applications", "menus", "permissions":
		return true
	default:
		return false
	}
}

func handleApplicationCandidatesShortcut(projectPath string, args []string, stdout io.Writer, cwd string) error {
	if len(args) != 1 || strings.TrimSpace(args[0]) != "footerTools" {
		return fmt.Errorf("cloudcc candidates application <projectPath> footerTools")
	}
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	return c.getJSON(stdout, "/metadata/v1/applications/footer-tools:candidates")
}

var mobileSettingsResources = map[string]string{
	"parameters": "parameters", "parameter": "parameters",
	"homepage":     "homepage",
	"offlineCache": "offline-cache", "offline-cache": "offline-cache",
	"recommendedModules": "recommended-modules", "recommended-modules": "recommended-modules",
	"scanModules": "scan-modules", "scan-modules": "scan-modules",
	"homepageShortcuts": "homepage-shortcuts", "homepage-shortcuts": "homepage-shortcuts",
	"firstPage": "first-page", "first-page": "first-page",
}

var mobileSettingsOperations = map[string]string{
	"parameters": "update-parameters", "homepage": "update-homepage", "offline-cache": "update-offline-cache",
	"recommended-modules": "update-recommended-modules", "scan-modules": "update-scan-modules",
	"homepage-shortcuts": "update-homepage-shortcuts", "first-page": "update-first-page",
}

func handleMobileSettingsShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "capabilities" {
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities mobileSetting <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/mobile-settings/capabilities")
	}
	if len(args) == 0 {
		return fmt.Errorf("cloudcc %s mobileSetting <projectPath> <parameters|homepage|offlineCache|recommendedModules|scanModules|homepageShortcuts|firstPage> [@spec.json]", action)
	}
	resource, ok := mobileSettingsResources[strings.TrimSpace(args[0])]
	if !ok {
		return fmt.Errorf("mobile_settings_resource_invalid: unsupported resource %q", args[0])
	}
	rest := args[1:]
	switch action {
	case "get":
		if len(rest) == 0 {
			return c.getJSON(stdout, "/metadata/v1/mobile-settings/"+resource)
		}
	case "candidates":
		if len(rest) == 0 {
			return c.getJSON(stdout, "/metadata/v1/mobile-settings/"+resource+"/candidates")
		}
	case "update":
		if len(rest) == 1 && looksLikeJSONArg(rest[0]) {
			body, parseErr := parseObject(rest[0], "cloudcc update mobileSetting "+resource)
			if parseErr != nil {
				return parseErr
			}
			encoded, _ := json.Marshal(body)
			return Handle("plan", "msapi", []string{projectPath, "mobile-settings", string(encoded), mobileSettingsOperations[resource]}, stdout, cwd)
		}
	}
	return fmt.Errorf("cloudcc %s mobileSetting <projectPath> %s%s", action, args[0], map[bool]string{true: " <encodedSpecJson|@file>", false: ""}[action == "update"])
}

func handleFormulaFieldCandidatesShortcut(projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc candidates fields <projectPath> <object> [relationship-path] [--current-field-id <id>] [--include-unsupported]")
	}
	values := url.Values{}
	values.Set("object", strings.TrimSpace(args[0]))
	for i := 1; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		switch arg {
		case "--include-unsupported":
			values.Set("includeUnsupported", "true")
		case "--current-field-id":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" {
				return fmt.Errorf("--current-field-id requires a field ID")
			}
			i++
			values.Set("currentFieldId", strings.TrimSpace(args[i]))
		default:
			if strings.HasPrefix(arg, "--") {
				return fmt.Errorf("unsupported formula candidate option: %s", arg)
			}
			if values.Get("path") != "" {
				return fmt.Errorf("only one relationship path may be provided")
			}
			values.Set("path", arg)
		}
	}
	return c.getJSON(stdout, "/metadata/v1/fields:formula-candidates?"+values.Encode())
}

func handleCcchatShortcut(action string, resource string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	subresource := ""
	switch strings.TrimSpace(resource) {
	case "ccchatSetting", "ccchat-settings":
		subresource = "settings"
	case "ccchatFeedTracking", "feedTracking", "ccchat-feed-tracking":
		subresource = "feedTracking"
	default:
		if len(args) == 0 {
			return fmt.Errorf("cloudcc %s ccchat <projectPath> <settings|feedTracking> [object|@spec.json]", action)
		}
		subresource = strings.TrimSpace(args[0])
		args = args[1:]
	}
	if subresource != "settings" && subresource != "feedTracking" {
		return fmt.Errorf("ccchat_resource_invalid: expected settings or feedTracking, got %q", subresource)
	}
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if subresource == "settings" {
		if action == "get" && len(args) == 0 {
			return c.getJSON(stdout, "/metadata/v1/ccchat/settings")
		}
		if action != "update" || len(args) != 1 || !looksLikeJSONArg(args[0]) {
			return fmt.Errorf("cloudcc %s ccchat <projectPath> settings%s", action,
				map[bool]string{true: " <encodedSpecJson|@file>", false: ""}[action == "update"])
		}
		body, err := parseObject(args[0], "cloudcc update ccchat settings")
		if err != nil {
			return err
		}
		encoded, _ := json.Marshal(body)
		return Handle("plan", "msapi", []string{projectPath, "ccchat", string(encoded), "update-settings"}, stdout, cwd)
	}
	switch action {
	case "getList":
		if len(args) == 0 {
			return c.getJSON(stdout, "/metadata/v1/ccchat/feed-tracking")
		}
	case "get":
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			return c.getJSON(stdout, "/metadata/v1/ccchat/feed-tracking?object="+url.QueryEscape(strings.TrimSpace(args[0])))
		}
	case "candidates":
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			return c.getJSON(stdout, "/metadata/v1/ccchat/feed-tracking/candidates?object="+url.QueryEscape(strings.TrimSpace(args[0])))
		}
	case "clear":
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			body, _ := json.Marshal(map[string]any{"object": strings.TrimSpace(args[0])})
			return Handle("plan", "msapi", []string{projectPath, "ccchat", string(body), "clear-feed-tracking"}, stdout, cwd)
		}
	case "update":
		if len(args) == 1 && looksLikeJSONArg(args[0]) {
			body, err := parseObject(args[0], "cloudcc update ccchat feedTracking")
			if err != nil {
				return err
			}
			encoded, _ := json.Marshal(body)
			return Handle("plan", "msapi", []string{projectPath, "ccchat", string(encoded), "update-feed-tracking"}, stdout, cwd)
		}
	}
	return fmt.Errorf("cloudcc %s ccchat <projectPath> feedTracking %s", action,
		map[string]string{"getList": "", "get": "<object>", "candidates": "<object>", "clear": "<object>", "update": "<encodedSpecJson|@file>"}[action])
}

func handleFieldDependencyReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "detail" || action == "editInfo" {
		if len(args) != 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" || strings.TrimSpace(args[2]) == "" {
			return fmt.Errorf("cloudcc %s fieldDependency <projectPath> <object> <control-field> <dependent-field>", action)
		}
		path := "/metadata/v1/field-dependencies/" + url.PathEscape(strings.TrimSpace(args[1])) + "/" +
			url.PathEscape(strings.TrimSpace(args[2])) + "?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
		return c.getJSON(stdout, path)
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s fieldDependency <projectPath> <object>", action)
	}
	path := "/metadata/v1/field-dependencies?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	if action == "candidates" {
		path = "/metadata/v1/field-dependencies:candidates?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	}
	return c.getJSON(stdout, path)
}

func handleFieldTrackingReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s fieldTracking <projectPath> <object>", action)
	}
	path := "/metadata/v1/field-tracking?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	if strings.TrimSpace(action) == "candidates" {
		path = "/metadata/v1/field-tracking:candidates?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	}
	return c.getJSON(stdout, path)
}

func handleLookupFilterReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "detail" || action == "editInfo" || action == "candidates" {
		if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s lookupFilter <projectPath> <object> <field>", action)
		}
		path := "/metadata/v1/lookup-filters/" + url.PathEscape(strings.TrimSpace(args[1]))
		if action == "candidates" {
			path += ":candidates"
		}
		path += "?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
		return c.getJSON(stdout, path)
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc get lookupFilter <projectPath> <object>")
	}
	return c.getJSON(stdout, "/metadata/v1/lookup-filters?object="+url.QueryEscape(strings.TrimSpace(args[0])))
}

func handleSearchLayoutReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "candidates" {
		if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc candidates searchLayout <projectPath> <object> <section>")
		}
		values := url.Values{}
		values.Set("object", strings.TrimSpace(args[0]))
		values.Set("section", strings.TrimSpace(args[1]))
		return c.getJSON(stdout, "/metadata/v1/search-layouts/candidates?"+values.Encode())
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s searchLayout <projectPath> <object>", action)
	}
	path := "/metadata/v1/search-layouts?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	if action == "capabilities" {
		path = "/metadata/v1/search-layouts/capabilities?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	}
	return c.getJSON(stdout, path)
}

func handleMasterDetailAddReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "detail" || action == "editInfo" {
		if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc detail masterDetailAdd <projectPath> <object> <id-or-related-field>")
		}
		return c.getJSON(stdout, "/metadata/v1/master-detail-adds/"+url.PathEscape(strings.TrimSpace(args[1]))+
			"?object="+url.QueryEscape(strings.TrimSpace(args[0])))
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s masterDetailAdd <projectPath> <object>", action)
	}
	path := "/metadata/v1/master-detail-adds?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	if action == "capabilities" {
		path = "/metadata/v1/master-detail-adds/capabilities?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	} else if action == "candidates" {
		path = "/metadata/v1/master-detail-adds/candidates?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	}
	return c.getJSON(stdout, path)
}

func handleDetailPageReportReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "detail" || action == "editInfo" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s detailPageReport <projectPath> <assignment-id>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/detail-page-reports/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if action != "candidates" && len(args) == 0 {
		return c.getJSON(stdout, "/metadata/v1/detail-page-reports")
	}
	if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s detailPageReport <projectPath> <object> [record-type]", action)
	}
	values := url.Values{}
	values.Set("object", strings.TrimSpace(args[0]))
	if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
		values.Set("recordType", strings.TrimSpace(args[1]))
	}
	path := "/metadata/v1/detail-page-reports"
	if action == "candidates" {
		path += ":candidates"
	}
	return c.getJSON(stdout, path+"?"+values.Encode())
}

type directQueryShortcut struct {
	path          string
	listParameter string
}

var directQueryShortcuts = map[string]directQueryShortcut{
	"application":      {path: "/metadata/v1/applications", listParameter: "filter"},
	"menu":             {path: "/metadata/v1/menus", listParameter: "filter"},
	"button":           {path: "/metadata/v1/buttons", listParameter: "object"},
	"customSetting":    {path: "/metadata/v1/custom-settings", listParameter: "selector"},
	"dupeCatcher":      {path: "/metadata/v1/dupe-catchers", listParameter: "filter"},
	"singleSignOn":     {path: "/metadata/v1/single-sign-ons", listParameter: "selector"},
	"identityProvider": {path: "/metadata/v1/identity-providers", listParameter: "selector"},
	"approval":         {path: "/metadata/v1/approval-processes", listParameter: "object"},
	"approvalProcess":  {path: "/metadata/v1/approval-processes", listParameter: "object"},
}

func isDirectQueryShortcutResource(resource string) bool {
	_, ok := directQueryShortcuts[strings.TrimSpace(resource)]
	return ok
}

func handleDirectQueryReadShortcut(action string, resource string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	query, ok := directQueryShortcuts[strings.TrimSpace(resource)]
	if !ok {
		return fmt.Errorf("unsupported MetadataService query shortcut resource: %s", resource)
	}
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "detail" || action == "editInfo" || action == "validDelete" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s %s <projectPath> <selector>", action, resource)
		}
		return c.getJSON(stdout, query.path+"/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s %s <projectPath> [filter-or-selector]", action, resource)
	}
	path := query.path
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		values := url.Values{}
		values.Set(query.listParameter, decodeShortcutFilter(args[0]))
		path += "?" + values.Encode()
	}
	return c.getJSON(stdout, path)
}

func decodeShortcutFilter(value string) string {
	value = strings.TrimSpace(value)
	if decoded, err := url.QueryUnescape(value); err == nil {
		return decoded
	}
	return value
}

func handleDupeCatcherReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	switch action {
	case "capabilities":
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities dupeCatcher <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/dupe-catchers/capabilities")
	case "candidates":
		if len(args) < 1 || len(args) > 3 {
			return fmt.Errorf("cloudcc candidates dupeCatcher <projectPath> <objects|rule-fields|condition-fields> [filterId|object] [keyword]")
		}
		kind := strings.TrimSpace(args[0])
		values := url.Values{}
		values.Set("kind", kind)
		switch kind {
		case "objects":
			if len(args) > 2 {
				return fmt.Errorf("objects candidates accept at most one keyword")
			}
			if len(args) == 2 {
				values.Set("filter", strings.TrimSpace(args[1]))
			}
		case "rule-fields":
			if len(args) < 2 {
				return fmt.Errorf("rule-fields candidates require filterId")
			}
			values.Set("filterId", strings.TrimSpace(args[1]))
			if len(args) == 3 {
				values.Set("filter", strings.TrimSpace(args[2]))
			}
		case "condition-fields":
			if len(args) < 2 {
				return fmt.Errorf("condition-fields candidates require object selector")
			}
			values.Set("object", strings.TrimSpace(args[1]))
			if len(args) == 3 {
				values.Set("filter", strings.TrimSpace(args[2]))
			}
		default:
			return fmt.Errorf("dupeCatcher candidate kind must be objects, rule-fields, or condition-fields")
		}
		return c.getJSON(stdout, "/metadata/v1/dupe-catchers/candidates?"+values.Encode())
	case "detail-rule", "detailRule":
		if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc detail-rule dupeCatcher <projectPath> <filterId> <ruleId>")
		}
		return c.getJSON(stdout, "/metadata/v1/dupe-catchers/"+url.PathEscape(strings.TrimSpace(args[0]))+
			"/rules/"+url.PathEscape(strings.TrimSpace(args[1])))
	case "detail", "editInfo":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc detail dupeCatcher <projectPath> <filterId>")
		}
		return c.getJSON(stdout, "/metadata/v1/dupe-catchers/"+url.PathEscape(strings.TrimSpace(args[0])))
	default:
		if len(args) > 1 {
			return fmt.Errorf("cloudcc get dupeCatcher <projectPath> [filter]")
		}
		path := "/metadata/v1/dupe-catchers"
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			path += "?filter=" + url.QueryEscape(decodeShortcutFilter(args[0]))
		}
		return c.getJSON(stdout, path)
	}
}

func handleObjectViewReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "capabilities" {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc capabilities view <projectPath> [object]")
		}
		path := "/metadata/v1/object-views/capabilities"
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			path += "?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
		}
		return c.getJSON(stdout, path)
	}
	if action == "candidates" {
		if len(args) < 2 || len(args) > 3 {
			return fmt.Errorf("cloudcc candidates view <projectPath> <object> <section> [fieldId-for-conditionOperators]")
		}
		section := strings.TrimSpace(args[1])
		body := map[string]any{
			"viewContractVersion": 2, "object": strings.TrimSpace(args[0]), "section": strings.TrimSpace(args[1]),
		}
		if section == "conditionOperators" {
			if len(args) != 3 || strings.TrimSpace(args[2]) == "" {
				return fmt.Errorf("cloudcc candidates view <projectPath> <object> conditionOperators <fieldId>")
			}
			body["fieldId"] = strings.TrimSpace(args[2])
		} else if len(args) != 2 {
			return fmt.Errorf("fieldId is only valid for the conditionOperators candidate section")
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/object-views:candidates", body)
	}
	if action == "list-v2" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc list-v2 view <projectPath> <object>")
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/object-views:list", map[string]any{
			"viewContractVersion": 2, "object": strings.TrimSpace(args[0]),
		})
	}
	if action == "detail-v2" {
		if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc detail-v2 view <projectPath> <view-id> <object>")
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/object-views:detail-v2", map[string]any{
			"viewContractVersion": 2, "id": strings.TrimSpace(args[0]), "object": strings.TrimSpace(args[1]),
		})
	}
	if action == "detail" || action == "editInfo" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s view <projectPath> <view-id>", action)
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/object-views:detail", map[string]any{"id": strings.TrimSpace(args[0])})
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s view <projectPath> [object-id-apiName-or-json-filter]", action)
	}
	body := map[string]any{}
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		if looksLikeJSONArg(args[0]) {
			body, err = parseObject(args[0], "cloudcc "+action+" view")
			if err != nil {
				return err
			}
		} else {
			body["objectId"] = strings.TrimSpace(args[0])
		}
	}
	return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/object-views:query", body)
}

func handleObjectViewPreferenceShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
		return fmt.Errorf("cloudcc %s view <projectPath> <object> <view-id-or-semicolon-view-ids>", action)
	}
	spec := map[string]any{"viewContractVersion": 2, "objectId": strings.TrimSpace(args[0])}
	if action == "set-default" {
		spec["viewId"] = strings.TrimSpace(args[1])
	} else {
		parts := strings.Split(strings.TrimSpace(args[1]), ";")
		ids := make([]string, 0, len(parts))
		for _, part := range parts {
			if id := strings.TrimSpace(part); id != "" {
				ids = append(ids, id)
			}
		}
		spec["viewIds"] = ids
	}
	body, err := json.Marshal(spec)
	if err != nil {
		return err
	}
	return Handle("plan", "msapi", []string{projectPath, "object-views", string(body), action}, stdout, cwd)
}

func handleDashboardReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s dashboard <projectPath> <dashboard-id>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/dashboards/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	values := url.Values{}
	if action == "runtime" {
		if len(args) > 0 && looksLikeJSONArg(args[0]) {
			options, parseErr := parseObject(args[0], "cloudcc runtime dashboard")
			if parseErr != nil {
				return parseErr
			}
			for _, key := range []string{"userId", "roleId", "profileId", "folderId", "filter"} {
				if value := strings.TrimSpace(fmt.Sprint(options[key])); value != "" && value != "<nil>" {
					values.Set(key, value)
				}
			}
		} else {
			if len(args) > 5 {
				return fmt.Errorf("cloudcc runtime dashboard <projectPath> [userId] [roleId] [profileId] [folderId] [filter]")
			}
			keys := []string{"userId", "roleId", "profileId", "folderId", "filter"}
			for index, value := range args {
				if strings.TrimSpace(value) != "" {
					values.Set(keys[index], strings.TrimSpace(value))
				}
			}
		}
		path := "/metadata/v1/dashboards/runtime-visible"
		if len(values) > 0 {
			path += "?" + values.Encode()
		}
		return c.getJSON(stdout, path)
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s dashboard <projectPath> [filter-or-json-options]", action)
	}
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		if looksLikeJSONArg(args[0]) {
			options, parseErr := parseObject(args[0], "cloudcc "+action+" dashboard")
			if parseErr != nil {
				return parseErr
			}
			for _, key := range []string{"filter", "selector", "folderId", "lightning"} {
				if value := strings.TrimSpace(fmt.Sprint(options[key])); value != "" && value != "<nil>" {
					values.Set(key, value)
				}
			}
		} else {
			values.Set("filter", strings.TrimSpace(args[0]))
		}
	}
	if values.Get("lightning") == "" {
		values.Set("lightning", "true")
	}
	return c.getJSON(stdout, "/metadata/v1/dashboards?"+values.Encode())
}

func handleDashboardWriteShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	operation := ""
	switch action {
	case "create", "register":
		operation = "create"
	case "update", "save", "modify", "editSave":
		// Root-only patch. Child collections are deliberately outside this operation.
		operation = "update"
	case "replace", "upsert":
		// Explicit aggregate replacement/upsert. Collection presence controls
		// preserve (absent), clear (empty), or replace (non-empty) semantics.
		operation = "upsert"
	case "delete", "remove":
		operation = "delete"
	default:
		return fmt.Errorf("unsupported dashboard shortcut action: %s", action)
	}
	body, _, err := shortcutBodySpec(action, "dashboard", args)
	if err != nil {
		return err
	}
	return planShortcut(stdout, cwd, projectPath, "dashboards", body, operation)
}

func handleFiscalYearReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" || action == "validDelete" || (action == "get" && len(args) == 1) {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s fiscalYear <projectPath> <id-or-year-name>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/fiscal-years/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s fiscalYear <projectPath> [filter]", action)
	}
	path := "/metadata/v1/fiscal-years"
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		path += "?filter=" + url.QueryEscape(strings.TrimSpace(args[0]))
	}
	return c.getJSON(stdout, path)
}

func handleAreaReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" || action == "validDelete" || (action == "get" && len(args) == 1) {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s area <projectPath> <area-id-or-name>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/areas/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s area <projectPath> [filter]", action)
	}
	path := "/metadata/v1/areas/tree"
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		path += "?filter=" + url.QueryEscape(strings.TrimSpace(args[0]))
	}
	return c.getJSON(stdout, path)
}

func handleCurrencyReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "newInfo" {
		if len(args) != 0 {
			return fmt.Errorf("cloudcc newInfo currency <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/currencies:available")
	}
	if action == "detail" || action == "editInfo" || action == "validDelete" || (action == "get" && len(args) == 1 && !looksLikeJSONArg(args[0])) {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s currency <projectPath> <currency-code-or-id>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/currencies/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s currency <projectPath> [filter-or-json]", action)
	}
	values := url.Values{}
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		if looksLikeJSONArg(args[0]) {
			body, err := parseObject(args[0], "cloudcc "+action+" currency")
			if err != nil {
				return err
			}
			if selectedDate := strings.TrimSpace(stringValue(body["selectedDate"])); selectedDate != "" {
				values.Set("selectedDate", selectedDate)
				return c.getJSON(stdout, "/metadata/v1/currencies/dated-rates?"+values.Encode())
			}
			if filter := strings.TrimSpace(stringValue(body["filter"])); filter != "" {
				values.Set("filter", filter)
			}
		} else {
			values.Set("filter", strings.TrimSpace(args[0]))
		}
	}
	path := "/metadata/v1/currencies"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return c.getJSON(stdout, path)
}

func handleApiRegistrarReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || (action == "get" && len(args) == 1 && strings.TrimSpace(args[0]) != "" && !looksLikeJSONArg(args[0])) {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s apiRegistrar <projectPath> <id-apiCode-or-apiName>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/api-registrars/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s apiRegistrar <projectPath> [searchKeyword]", action)
	}
	values := url.Values{}
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		if looksLikeJSONArg(args[0]) {
			query, err := parseObject(args[0], "cloudcc "+action+" apiRegistrar")
			if err != nil {
				return err
			}
			for _, key := range []string{"searchKeyword", "status", "page", "pageSize"} {
				if value := strings.TrimSpace(stringValue(query[key])); value != "" {
					values.Set(key, value)
				}
			}
		} else {
			values.Set("searchKeyword", strings.TrimSpace(args[0]))
		}
	}
	path := "/metadata/v1/api-registrars"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return c.getJSON(stdout, path)
}

func handleObjectReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "getList" || action == "newInfo" || len(args) == 0 || strings.TrimSpace(args[0]) == "" ||
		strings.EqualFold(strings.TrimSpace(args[0]), "standard") {
		return c.getJSON(stdout, "/metadata/v1/scans/standard-catalog")
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s object <projectPath> [id-or-apiName]", action)
	}
	return c.getJSON(stdout, "/metadata/v1/objects/"+url.PathEscape(strings.TrimSpace(args[0])))
}

func handleFieldsReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	if action == "detail" && len(args) == 2 && args[1] == "--special-options" && strings.TrimSpace(args[0]) != "" {
		c, _, err := newClient([]string{projectPath}, cwd)
		if err != nil {
			return err
		}
		if err := c.requireSpecialFieldOptions("special-option-detail"); err != nil {
			return err
		}
		values := url.Values{"language": []string{c.language}}
		return c.getJSON(stdout, "/metadata/v1/fields/"+url.PathEscape(strings.TrimSpace(args[0]))+"/special-options?"+values.Encode())
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s fields <projectPath> <%s>", action, map[bool]string{
			true: "fieldId", false: "object-id-apiName-or-prefix",
		}[action == "detail" || action == "editInfo"])
	}
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" {
		values := url.Values{"language": []string{c.language}}
		return c.getJSON(stdout, "/metadata/v1/fields/"+url.PathEscape(strings.TrimSpace(args[0]))+"/options?"+values.Encode())
	}
	return c.getJSON(stdout, "/metadata/v1/fields?object="+url.QueryEscape(strings.TrimSpace(args[0])))
}

func handleFieldIdAuditShortcut(projectPath string, args []string, stdout io.Writer, cwd string) error {
	if len(args) > 2 {
		return fmt.Errorf("cloudcc audit fields <projectPath> [object-id-apiName-or-prefix] [fieldId]")
	}
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	values := url.Values{}
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		values.Set("object", strings.TrimSpace(args[0]))
	}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		values.Set("fieldId", strings.TrimSpace(args[1]))
	}
	path := "/metadata/v1/fields:id-audit"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return c.getJSON(stdout, path)
}

func fieldIdRepairShortcutSpec(args []string) (map[string]any, string, error) {
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc repair fields")
		return body, "repair-id", err
	}
	if len(args) < 1 || len(args) > 4 || strings.TrimSpace(args[0]) == "" {
		return nil, "", fmt.Errorf("cloudcc repair fields <projectPath> <oldFieldId> [newFieldId|auto] [objectId] [expectedApiName]")
	}
	body := map[string]any{"oldFieldId": strings.TrimSpace(args[0]), "newFieldId": "auto"}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		body["newFieldId"] = strings.TrimSpace(args[1])
	}
	if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
		body["objectId"] = strings.TrimSpace(args[2])
	}
	if len(args) > 3 && strings.TrimSpace(args[3]) != "" {
		body["expectedApiName"] = strings.TrimSpace(args[3])
	}
	return body, "repair-id", nil
}

func handleValidationRuleReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" || action == "validDelete" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s validationRule <projectPath> <rule-id>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/validation-rules/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s validationRule <projectPath> <object-id-apiName-or-prefix> [filter-or-rule-selector]", action)
	}
	values := url.Values{}
	values.Set("object", strings.TrimSpace(args[0]))
	if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
		values.Set("filter", strings.TrimSpace(args[1]))
	}
	return c.getJSON(stdout, "/metadata/v1/validation-rules?"+values.Encode())
}

func handleGlobalSelectReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	if action == "detail" || action == "editInfo" || action == "validDelete" ||
		(action == "get" && len(args) == 1) {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s globalSelectList <projectPath> <id-name-or-label>", action)
		}
		c, _, err := newClient([]string{projectPath}, cwd)
		if err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/global-select-lists/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 2 {
		return fmt.Errorf("cloudcc %s globalSelectList <projectPath> [page] [pageSize]", action)
	}
	page, pageSize := 1, 20
	var err error
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		page, err = strconv.Atoi(strings.TrimSpace(args[0]))
		if err != nil || page < 1 {
			return fmt.Errorf("globalSelectList page must be a positive integer")
		}
	}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		pageSize, err = strconv.Atoi(strings.TrimSpace(args[1]))
		if err != nil || pageSize < 1 || pageSize > 500 {
			return fmt.Errorf("globalSelectList pageSize must be between 1 and 500")
		}
	}
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	return c.getJSON(stdout, "/metadata/v1/global-select-lists?page="+strconv.Itoa(page)+"&pageSize="+strconv.Itoa(pageSize))
}

func handleRecordTypeReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" || action == "validDelete" {
		if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s recordType <projectPath> <record-type-id-apiName-or-name> [object-id-apiName-or-prefix]", action)
		}
		path := "/metadata/v1/record-types/" + url.PathEscape(strings.TrimSpace(args[0]))
		if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
			path += "?object=" + url.QueryEscape(strings.TrimSpace(args[1]))
		}
		return c.getJSON(stdout, path)
	}
	if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s recordType <projectPath> <object-id-apiName-or-prefix> [profileId]", action)
	}
	path := "/metadata/v1/record-types?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
	if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
		path += "&profileId=" + url.QueryEscape(strings.TrimSpace(args[1]))
	}
	return c.getJSON(stdout, path)
}

func handlePageLayoutReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if len(args) > 0 {
		if kind := normalizePageLayoutKind(args[0]); kind != "" {
			return handlePageLayoutKindReadShortcut(c, action, kind, args[1:], stdout)
		}
	}
	if action == "detail" || action == "editInfo" {
		if len(args) < 2 || len(args) > 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> <object-id-apiName-or-prefix> <layout-id-apiName-or-name> [type]", action)
		}
		path := "/metadata/v1/layouts/" + url.PathEscape(strings.TrimSpace(args[1])) +
			"?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
		if len(args) == 3 && strings.TrimSpace(args[2]) != "" {
			path += "&type=" + url.QueryEscape(strings.TrimSpace(args[2]))
		}
		return c.getJSON(stdout, path)
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc %s pagelayout <projectPath> <object-id-apiName-or-prefix>", action)
	}
	return c.getJSON(stdout, "/metadata/v1/layouts?object="+url.QueryEscape(strings.TrimSpace(args[0])))
}

func normalizePageLayoutKind(value string) string {
	switch strings.TrimSpace(value) {
	case "pc", "desktop":
		return "pc"
	case "mobile", "mobileLayout", "mobile-layout":
		return "mobile"
	case "row", "line", "lineLayout", "rowLayout", "multi", "multiLayout", "multi-layout":
		return "row"
	case "hover", "mini", "hoverLayout", "miniLayout", "mini-layout":
		return "hover"
	case "dynamic", "dynamicLayout", "dynamic-layout":
		return "dynamic"
	case "dynamic-main-condition", "dynamicMainCondition", "main-condition":
		return "dynamic-main-condition"
	case "dynamic-second-condition", "dynamicSecondCondition", "second-condition":
		return "dynamic-second-condition"
	case "dynamic-action", "dynamicAction":
		return "dynamic-action"
	default:
		return ""
	}
}

func handlePageLayoutKindReadShortcut(c *client, action string, kind string, args []string, stdout io.Writer) error {
	switch kind {
	case "mobile":
		if len(args) < 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> mobile <object-id-apiName-or-prefix> <layout-id-apiName-or-name>", action)
		}
		path := "/metadata/v1/layouts/" + url.PathEscape(strings.TrimSpace(args[1])) +
			"?object=" + url.QueryEscape(strings.TrimSpace(args[0])) + "&type=mobile"
		return c.getJSON(stdout, path)
	case "row", "hover", "dynamic":
		if kind == "dynamic" && (action == "get" || action == "getList") {
			if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("cloudcc %s pagelayout <projectPath> dynamic <layout-id-apiName-or-name>", action)
			}
			return c.getJSON(stdout, "/metadata/v1/layouts/"+url.PathEscape(strings.TrimSpace(args[0]))+"?view=dynamic")
		}
		if len(args) < 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> %s <object-id-apiName-or-prefix> <layout-id-apiName-or-name>", action, kind)
		}
		path := "/metadata/v1/layouts/" + url.PathEscape(strings.TrimSpace(args[1])) +
			"?object=" + url.QueryEscape(strings.TrimSpace(args[0])) + "&view=" + url.QueryEscape(kind)
		return c.getJSON(stdout, path)
	default:
		return fmt.Errorf("cloudcc %s pagelayout <projectPath> %s does not support read shortcuts", action, kind)
	}
}

func handleProfileShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	switch strings.TrimSpace(action) {
	case "get", "getList", "newInfo":
		filter, err := profileShortcutValue(args, false)
		if err != nil {
			return err
		}
		return c.getJSON(stdout, profileListPath(filter, ""))
	case "detail", "editInfo", "validDelete":
		selector, err := profileShortcutValue(args, true)
		if err != nil {
			return err
		}
		profile, err := c.resolveUniqueProfile(selector)
		if err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/profiles/"+url.PathEscape(strings.TrimSpace(fmt.Sprint(profile["id"]))))
	case "capabilities":
		selector, err := profileShortcutValue(args, true)
		if err != nil {
			return err
		}
		profile, err := c.resolveUniqueProfile(selector)
		if err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/profiles/"+url.PathEscape(strings.TrimSpace(fmt.Sprint(profile["id"])))+"/capabilities")
	case "settings", "candidates":
		if len(args) < 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s profile <projectPath> <id-or-name-or-apiName> <section> [object]", action)
		}
		profile, err := c.resolveUniqueProfile(strings.TrimSpace(args[0]))
		if err != nil {
			return err
		}
		values := url.Values{}
		values.Set("section", strings.TrimSpace(args[1]))
		if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
			values.Set("object", strings.TrimSpace(args[2]))
		}
		path := "/metadata/v1/profiles/" + url.PathEscape(strings.TrimSpace(fmt.Sprint(profile["id"]))) + "/" + action + "?" + values.Encode()
		return c.getJSON(stdout, path)
	case "audit":
		if len(args) != 3 || strings.TrimSpace(args[1]) == "" || strings.TrimSpace(args[2]) == "" {
			return fmt.Errorf("cloudcc audit profile <projectPath> <id-or-name-or-apiName> <resource-type> <resource-id[,resource-id...]>")
		}
		profile, err := c.resolveUniqueProfile(strings.TrimSpace(args[0]))
		if err != nil {
			return err
		}
		profileID := strings.TrimSpace(fmt.Sprint(profile["id"]))
		values := url.Values{}
		values.Set("resourceType", strings.TrimSpace(args[1]))
		ids, err := profileRelationResourceIDs(args[2])
		if err != nil {
			return err
		}
		path := "/metadata/v1/profiles/" + url.PathEscape(profileID) + "/relation-audit"
		if len(ids) == 1 {
			values.Set("resourceId", ids[0])
		} else {
			path += "-report"
			values.Set("resourceIds", strings.Join(ids, ","))
		}
		return c.getJSON(stdout, path+"?"+values.Encode())
	case "repair":
		if len(args) != 3 || strings.TrimSpace(args[1]) == "" || strings.TrimSpace(args[2]) == "" {
			return fmt.Errorf("cloudcc repair profile <projectPath> <id-or-name-or-apiName> <resource-type> <resource-id>")
		}
		ids, err := profileRelationResourceIDs(args[2])
		if err != nil {
			return err
		}
		if len(ids) != 1 {
			return fmt.Errorf("profile_relation_repair_scope_invalid: repair accepts exactly one resource ID; audit the batch and create explicit plans")
		}
		profile, err := c.resolveUniqueProfile(strings.TrimSpace(args[0]))
		if err != nil {
			return err
		}
		body := map[string]any{
			"domain": "profiles", "operation": "ensure-relation", "mode": "ensure-relation",
			"spec": map[string]any{
				"profileId":    strings.TrimSpace(fmt.Sprint(profile["id"])),
				"resourceType": strings.TrimSpace(args[1]), "resourceId": ids[0],
			},
			"context": defaultContext(),
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/plans", body)
	case "delete", "remove":
		selector, err := profileShortcutValue(args, true)
		if err != nil {
			return fmt.Errorf("cloudcc %s profile <projectPath> <id-or-name-or-apiName>: %w", action, err)
		}
		profile, err := c.resolveUniqueProfile(selector)
		if err != nil {
			return err
		}
		profileID := strings.TrimSpace(fmt.Sprint(profile["id"]))
		body := map[string]any{
			"domain":    "profiles",
			"operation": "delete",
			"mode":      "delete",
			"spec": map[string]any{
				"id": profileID,
			},
			"context": defaultContext(),
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/plans", body)
	default:
		var spec map[string]any
		operation := strings.TrimSpace(action)
		if profileExtendedOperation(operation) {
			if len(args) != 1 {
				return fmt.Errorf("cloudcc %s profile <projectPath> <specJson|@file>", operation)
			}
			spec, err = parseObject(args[0], "cloudcc "+operation+" profile")
		} else {
			spec, operation, err = shortcutPlanSpec(action, "profile", args)
		}
		if err != nil {
			return err
		}
		extended := profileExtendedOperation(operation)
		available, capabilityErr := c.profileContract2Available()
		if extended && (capabilityErr != nil || !available) {
			return fmt.Errorf("profile operation %s requires MetadataService 1.2.0 with profiles contract 2", operation)
		}
		if available && (extended || operation == "create") {
			spec["profileContractVersion"] = 2
		}
		body := map[string]any{
			"domain":    "profiles",
			"operation": operation,
			"mode":      operation,
			"spec":      spec,
			"context":   defaultContext(),
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/plans", body)
	}
}

func profileRelationResourceIDs(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	if len(parts) == 0 || len(parts) > 100 {
		return nil, fmt.Errorf("profile_relation_audit_scope_invalid: provide 1-100 distinct resource IDs")
	}
	ids := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		id := strings.TrimSpace(part)
		if id == "" || seen[id] {
			return nil, fmt.Errorf("profile_relation_audit_scope_invalid: provide 1-100 non-empty distinct resource IDs")
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}

func profileExtendedOperation(operation string) bool {
	switch strings.TrimSpace(operation) {
	case "replace-applications", "replace-tabs", "replace-system-permissions", "replace-object-permissions",
		"replace-mobile-settings", "replace-integrations", "replace-field-security", "replace-record-types",
		"replace-login-times", "create-login-ip", "update-login-ip", "delete-login-ip",
		"replace-encrypted-field-visibility", "update-password-policy":
		return true
	default:
		return false
	}
}

func (c *client) profileContract2Available() (bool, error) {
	response, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/capabilities", nil)
	if err != nil {
		return false, err
	}
	details, _ := response["domainDetails"].(map[string]any)
	profiles, _ := details["profiles"].(map[string]any)
	versions, _ := profiles["contractVersions"].([]any)
	for _, version := range versions {
		if fmt.Sprint(version) == "2" {
			return true, nil
		}
	}
	return false, nil
}

func handlePermissionSetReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "getList" || action == "newInfo" || (action == "get" && len(args) == 0) {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc %s permission <projectPath> [filter]", action)
		}
		filter := ""
		if len(args) == 1 {
			filter = strings.TrimSpace(args[0])
		}
		return c.getJSON(stdout, permissionSetListPath(filter, ""))
	}
	selector, err := permissionSetShortcutValue(args)
	if err != nil {
		return fmt.Errorf("cloudcc %s permission <projectPath> <id-name-or-apiName>: %w", action, err)
	}
	permissionSet, err := c.resolveUniquePermissionSet(selector)
	if err != nil {
		return err
	}
	return c.getJSON(stdout, "/metadata/v1/permission-sets/"+
		url.PathEscape(strings.TrimSpace(fmt.Sprint(permissionSet["id"]))))
}

func handleRoleReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "capabilities" {
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities role <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/roles/capabilities")
	}
	if action == "candidates" {
		if len(args) == 0 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc candidates role <projectPath> <parent|createParent|moveParent|assignmentFallback> [role-selector]")
		}
		values := url.Values{}
		values.Set("purpose", strings.TrimSpace(args[0]))
		if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
			values.Set("selector", strings.TrimSpace(args[1]))
		}
		return c.getJSON(stdout, "/metadata/v1/roles/candidates?"+values.Encode())
	}
	if action == "getList" || action == "newInfo" || (action == "get" && len(args) == 0) {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc %s role <projectPath> [filter]", action)
		}
		filter := ""
		if len(args) == 1 {
			filter = strings.TrimSpace(args[0])
		}
		return c.getJSON(stdout, roleListPath(filter, ""))
	}
	selector, err := roleShortcutValue(args)
	if err != nil {
		return fmt.Errorf("cloudcc %s role <projectPath> <role-id-or-name>: %w", action, err)
	}
	role, err := c.resolveUniqueRole(selector)
	if err != nil {
		return err
	}
	return c.getJSON(stdout, "/metadata/v1/roles/"+
		url.PathEscape(strings.TrimSpace(fmt.Sprint(role["id"]))))
}

func roleShortcutValue(args []string) (string, error) {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return "", fmt.Errorf("role selector is required (role id or name)")
	}
	value := strings.TrimSpace(args[0])
	if !looksLikeJSONArg(value) {
		return value, nil
	}
	body, err := parseObject(value, "role selector")
	if err != nil {
		return "", err
	}
	resolved := firstShortcutValue(body, "selector", "id", "roleId", "roleid", "name", "rolename", "filter")
	if resolved == "" {
		return "", fmt.Errorf("role selector JSON must contain id, roleId, roleid, name, or rolename")
	}
	return resolved, nil
}

func roleListPath(filter string, selector string) string {
	values := url.Values{}
	if strings.TrimSpace(filter) != "" {
		values.Set("filter", strings.TrimSpace(filter))
	}
	if strings.TrimSpace(selector) != "" {
		values.Set("selector", strings.TrimSpace(selector))
	}
	if len(values) == 0 {
		return "/metadata/v1/roles"
	}
	return "/metadata/v1/roles?" + values.Encode()
}

func (c *client) resolveUniqueRole(selector string) (map[string]any, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil, fmt.Errorf("role selector is required (role id or name)")
	}
	response, err := c.requestJSONMap(http.MethodGet, roleListPath("", selector), nil)
	if err != nil {
		return nil, err
	}
	rows, _ := response["roles"].([]any)
	if len(rows) == 0 {
		return nil, fmt.Errorf("role selector %q matched 0 roles", selector)
	}
	if len(rows) > 1 {
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			if item, ok := row.(map[string]any); ok {
				ids = append(ids, strings.TrimSpace(fmt.Sprint(item["id"])))
			}
		}
		return nil, fmt.Errorf("role selector %q matched %d roles: %s", selector, len(rows), strings.Join(ids, ", "))
	}
	role, ok := rows[0].(map[string]any)
	if !ok || strings.TrimSpace(fmt.Sprint(role["id"])) == "" {
		return nil, fmt.Errorf("role selector %q returned an invalid role", selector)
	}
	return role, nil
}

func handlePublicGroupReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "capabilities" {
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities publicGroup <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/public-groups/capabilities")
	}
	if action == "candidates" {
		includeInactive := len(args) > 0 && args[len(args)-1] == "--include-inactive"
		if includeInactive {
			args = args[:len(args)-1]
		}
		if len(args) == 0 || len(args) > 3 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc candidates publicGroup <projectPath> <user|role|roleAndSubordinates|publicGroup> [group-selector] [filter] [--include-inactive]")
		}
		values := url.Values{}
		values.Set("memberType", strings.TrimSpace(args[0]))
		if includeInactive {
			if !strings.EqualFold(values.Get("memberType"), "user") {
				return fmt.Errorf("--include-inactive requires memberType=user")
			}
			capabilities, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/public-groups/capabilities", nil)
			if err != nil {
				return err
			}
			options, _ := capabilities["candidateOptions"].(map[string]any)
			if options["includeInactive"] != true {
				return fmt.Errorf("public_group_provider_capability_unsupported: MetadataService does not advertise includeInactive")
			}
			values.Set("includeInactive", "true")
		}
		if len(args) >= 2 && strings.TrimSpace(args[1]) != "" {
			values.Set("selector", strings.TrimSpace(args[1]))
		}
		if len(args) == 3 && strings.TrimSpace(args[2]) != "" {
			values.Set("filter", strings.TrimSpace(args[2]))
		}
		return c.getJSON(stdout, "/metadata/v1/public-groups/candidates?"+values.Encode())
	}
	if action == "getList" || action == "newInfo" || (action == "get" && len(args) == 0) {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc %s publicGroup <projectPath> [filter]", action)
		}
		filter := ""
		if len(args) == 1 {
			filter = strings.TrimSpace(args[0])
		}
		return c.getJSON(stdout, publicGroupListPath(filter, ""))
	}
	selector, err := publicGroupShortcutValue(args)
	if err != nil {
		return fmt.Errorf("cloudcc %s publicGroup <projectPath> <group-id-or-unique-name>: %w", action, err)
	}
	group, err := c.resolveUniquePublicGroup(selector)
	if err != nil {
		return err
	}
	return c.getJSON(stdout, "/metadata/v1/public-groups/"+
		url.PathEscape(strings.TrimSpace(fmt.Sprint(group["id"]))))
}

func handleQueueReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "capabilities" {
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities queue <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/queues/capabilities")
	}
	if action == "candidates" {
		if len(args) < 1 || len(args) > 3 {
			return fmt.Errorf("cloudcc candidates queue <projectPath> <objects|members> [memberType] [keyword]")
		}
		values := url.Values{}
		kind := strings.TrimSpace(args[0])
		values.Set("kind", kind)
		if kind == "members" {
			if len(args) < 2 || strings.TrimSpace(args[1]) == "" {
				return fmt.Errorf("queue member candidates require user, role, or roleAndSubordinates")
			}
			values.Set("type", strings.TrimSpace(args[1]))
			if len(args) == 3 && strings.TrimSpace(args[2]) != "" {
				values.Set("keyword", strings.TrimSpace(args[2]))
			}
		} else if kind == "objects" {
			if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
				values.Set("keyword", strings.TrimSpace(args[1]))
			}
			if len(args) == 3 {
				return fmt.Errorf("object candidates accept at most one keyword")
			}
		} else {
			return fmt.Errorf("queue candidate kind must be objects or members")
		}
		return c.getJSON(stdout, "/metadata/v1/queues/candidates?"+values.Encode())
	}
	if action == "impact" {
		if len(args) != 2 || strings.TrimSpace(args[1]) != "delete" {
			return fmt.Errorf("cloudcc impact queue <projectPath> <selector> delete")
		}
		return c.getJSON(stdout, "/metadata/v1/queues/"+url.PathEscape(strings.TrimSpace(args[0]))+"/delete-impact")
	}
	if action == "getList" || action == "get" {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc get queue <projectPath> [filter]")
		}
		path := "/metadata/v1/queues"
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			path += "?filter=" + url.QueryEscape(strings.TrimSpace(args[0]))
		}
		return c.getJSON(stdout, path)
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc detail queue <projectPath> <selector>")
	}
	return c.getJSON(stdout, "/metadata/v1/queues/"+url.PathEscape(strings.TrimSpace(args[0])))
}

func handleMarketSeaReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "capabilities" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc capabilities marketSea <projectPath> <Account|Lead>")
		}
		return c.getJSON(stdout, "/metadata/v1/market-seas/capabilities?object="+url.QueryEscape(strings.TrimSpace(args[0])))
	}
	if action == "candidates" {
		includeInactive := len(args) > 0 && strings.TrimSpace(args[len(args)-1]) == "--include-inactive"
		if includeInactive {
			args = args[:len(args)-1]
		}
		if len(args) < 2 || len(args) > 3 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc candidates marketSea <projectPath> <Account|Lead> <users|fields> [filter] [--include-inactive]")
		}
		values := url.Values{}
		values.Set("object", strings.TrimSpace(args[0]))
		values.Set("kind", strings.TrimSpace(args[1]))
		if len(args) == 3 && strings.TrimSpace(args[2]) != "" {
			values.Set("filter", strings.TrimSpace(args[2]))
		}
		if includeInactive {
			values.Set("includeInactive", "true")
		}
		return c.getJSON(stdout, "/metadata/v1/market-seas/candidates?"+values.Encode())
	}
	if action == "limits" || action == "switch" || action == "audit" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s marketSea <projectPath> <Account|Lead>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/market-seas/"+action+"?object="+url.QueryEscape(strings.TrimSpace(args[0])))
	}
	if action == "impact" {
		if len(args) != 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" || strings.TrimSpace(args[2]) != "delete" {
			return fmt.Errorf("cloudcc impact marketSea <projectPath> <Account|Lead> <pool-id-or-unique-name> delete")
		}
		return c.getJSON(stdout, "/metadata/v1/market-seas/"+url.PathEscape(strings.TrimSpace(args[1]))+"/delete-impact?object="+url.QueryEscape(strings.TrimSpace(args[0])))
	}
	if action == "getList" || action == "get" {
		if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc get marketSea <projectPath> <Account|Lead> [filter]")
		}
		values := url.Values{}
		values.Set("object", strings.TrimSpace(args[0]))
		if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
			values.Set("filter", strings.TrimSpace(args[1]))
		}
		return c.getJSON(stdout, "/metadata/v1/market-seas?"+values.Encode())
	}
	if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
		return fmt.Errorf("cloudcc detail marketSea <projectPath> <Account|Lead> <pool-id-or-unique-name>")
	}
	return c.getJSON(stdout, "/metadata/v1/market-seas/"+url.PathEscape(strings.TrimSpace(args[1]))+"?object="+url.QueryEscape(strings.TrimSpace(args[0])))
}

func handleEmailTemplateReadShortcut(action string, resource string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	folder := strings.TrimSpace(resource) == "emailTemplateFolder"
	base := "/metadata/v1/email-templates"
	if folder {
		base += "/folders"
	}
	if action == "capabilities" {
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities %s <projectPath>", resource)
		}
		return c.getJSON(stdout, "/metadata/v1/email-templates/capabilities")
	}
	if action == "impact" {
		if len(args) != 2 || strings.TrimSpace(args[1]) != "delete" {
			return fmt.Errorf("cloudcc impact %s <projectPath> <selector> delete", resource)
		}
		return c.getJSON(stdout, base+"/"+url.PathEscape(strings.TrimSpace(args[0]))+"/delete-impact")
	}
	if action == "get" || action == "getList" {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc get %s <projectPath> [filter]", resource)
		}
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			base += "?filter=" + url.QueryEscape(strings.TrimSpace(args[0]))
		}
		return c.getJSON(stdout, base)
	}
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc detail %s <projectPath> <selector>", resource)
	}
	return c.getJSON(stdout, base+"/"+url.PathEscape(strings.TrimSpace(args[0])))
}

func publicGroupShortcutValue(args []string) (string, error) {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return "", fmt.Errorf("public-group selector is required (group id or unique name)")
	}
	value := strings.TrimSpace(args[0])
	if !looksLikeJSONArg(value) {
		return value, nil
	}
	body, err := parseObject(value, "public-group selector")
	if err != nil {
		return "", err
	}
	resolved := firstShortcutValue(body, "selector", "id", "groupId", "publicGroupId", "name", "filter")
	if resolved == "" {
		return "", fmt.Errorf("public-group selector JSON must contain selector, id, groupId, publicGroupId, or name")
	}
	return resolved, nil
}

func publicGroupListPath(filter string, selector string) string {
	values := url.Values{}
	if strings.TrimSpace(filter) != "" {
		values.Set("filter", strings.TrimSpace(filter))
	}
	if strings.TrimSpace(selector) != "" {
		values.Set("selector", strings.TrimSpace(selector))
	}
	if len(values) == 0 {
		return "/metadata/v1/public-groups"
	}
	return "/metadata/v1/public-groups?" + values.Encode()
}

func (c *client) resolveUniquePublicGroup(selector string) (map[string]any, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil, fmt.Errorf("public-group selector is required (group id or unique name)")
	}
	response, err := c.requestJSONMap(http.MethodGet, publicGroupListPath("", selector), nil)
	if err != nil {
		return nil, err
	}
	rows, _ := response["publicGroups"].([]any)
	if len(rows) == 0 {
		return nil, fmt.Errorf("public-group selector %q matched 0 public groups", selector)
	}
	if len(rows) > 1 {
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			if item, ok := row.(map[string]any); ok {
				ids = append(ids, strings.TrimSpace(fmt.Sprint(item["id"])))
			}
		}
		return nil, fmt.Errorf("public-group selector %q matched %d public groups: %s", selector, len(rows), strings.Join(ids, ", "))
	}
	group, ok := rows[0].(map[string]any)
	if !ok || strings.TrimSpace(fmt.Sprint(group["id"])) == "" {
		return nil, fmt.Errorf("public-group selector %q returned an invalid public group", selector)
	}
	return group, nil
}

func handleSharingRuleReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	action = strings.TrimSpace(action)
	if action == "getList" || action == "newInfo" || (action == "get" && len(args) == 0) {
		if len(args) > 1 {
			return fmt.Errorf("cloudcc %s sharingRule <projectPath> [filter-or-objectId]", action)
		}
		value := ""
		if len(args) == 1 {
			value = strings.TrimSpace(args[0])
		}
		return c.getJSON(stdout, sharingRuleListPath(value, "", ""))
	}
	selector, objectID, err := sharingRuleShortcutValues(args)
	if err != nil {
		return fmt.Errorf("cloudcc %s sharingRule <projectPath> <rule-id-name-apiName-or-json-selector>: %w", action, err)
	}
	if objectID != "" && selector == "" {
		return c.getJSON(stdout, sharingRuleListPath("", "", objectID))
	}
	rule, err := c.resolveUniqueSharingRule(selector, objectID)
	if err != nil {
		return err
	}
	return c.getJSON(stdout, "/metadata/v1/sharing-rules/"+
		url.PathEscape(strings.TrimSpace(fmt.Sprint(rule["id"]))))
}

func sharingRuleShortcutValues(args []string) (string, string, error) {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return "", "", fmt.Errorf("sharing-rule selector is required (id, apiName, label, or JSON selector)")
	}
	value := strings.TrimSpace(args[0])
	if !looksLikeJSONArg(value) {
		return value, "", nil
	}
	body, err := parseObject(value, "sharing-rule selector")
	if err != nil {
		return "", "", err
	}
	selector := firstShortcutValue(body, "selector", "id", "ruleId", "ruleid", "apiName", "apiname", "label", "name", "filter")
	objectID := firstShortcutValue(body, "object", "objid", "objectId", "targetObjectId")
	if selector == "" && objectID == "" {
		return "", "", fmt.Errorf("sharing-rule selector JSON must contain id, ruleId, apiName, label, or objectId")
	}
	return selector, objectID, nil
}

func sharingRuleListPath(filter string, selector string, objectID string) string {
	values := url.Values{}
	if strings.TrimSpace(filter) != "" {
		values.Set("filter", strings.TrimSpace(filter))
	}
	if strings.TrimSpace(selector) != "" {
		values.Set("selector", strings.TrimSpace(selector))
	}
	if strings.TrimSpace(objectID) != "" {
		values.Set("object", strings.TrimSpace(objectID))
	}
	if len(values) == 0 {
		return "/metadata/v1/sharing-rules"
	}
	return "/metadata/v1/sharing-rules?" + values.Encode()
}

func (c *client) resolveUniqueSharingRule(selector string, objectID string) (map[string]any, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil, fmt.Errorf("sharing-rule selector is required")
	}
	response, err := c.requestJSONMap(http.MethodGet, sharingRuleListPath("", selector, objectID), nil)
	if err != nil {
		return nil, err
	}
	rows, _ := response["sharingRules"].([]any)
	if len(rows) == 0 {
		return nil, fmt.Errorf("sharing-rule selector %q matched 0 sharing rules", selector)
	}
	if len(rows) > 1 {
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			if item, ok := row.(map[string]any); ok {
				ids = append(ids, strings.TrimSpace(fmt.Sprint(item["id"])))
			}
		}
		return nil, fmt.Errorf("sharing-rule selector %q matched %d sharing rules: %s", selector, len(rows), strings.Join(ids, ", "))
	}
	rule, ok := rows[0].(map[string]any)
	if !ok || strings.TrimSpace(fmt.Sprint(rule["id"])) == "" {
		return nil, fmt.Errorf("sharing-rule selector %q returned an invalid sharing rule", selector)
	}
	return rule, nil
}

func permissionSetShortcutValue(args []string) (string, error) {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return "", fmt.Errorf("permission-set selector is required (id, name, or apiName)")
	}
	value := strings.TrimSpace(args[0])
	if !looksLikeJSONArg(value) {
		return value, nil
	}
	body, err := parseObject(value, "permission-set selector")
	if err != nil {
		return "", err
	}
	resolved := firstShortcutValue(body, "selector", "id", "permissionSetId", "permsetsid", "apiName", "name", "filter")
	if resolved == "" {
		return "", fmt.Errorf("permission-set selector JSON must contain id, permissionSetId, permsetsid, apiName, or name")
	}
	return resolved, nil
}

func permissionSetListPath(filter string, selector string) string {
	values := url.Values{}
	if strings.TrimSpace(filter) != "" {
		values.Set("filter", strings.TrimSpace(filter))
	}
	if strings.TrimSpace(selector) != "" {
		values.Set("selector", strings.TrimSpace(selector))
	}
	if len(values) == 0 {
		return "/metadata/v1/permission-sets"
	}
	return "/metadata/v1/permission-sets?" + values.Encode()
}

func (c *client) resolveUniquePermissionSet(selector string) (map[string]any, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil, fmt.Errorf("permission-set selector is required (id, name, or apiName)")
	}
	response, err := c.requestJSONMap(http.MethodGet, permissionSetListPath("", selector), nil)
	if err != nil {
		return nil, err
	}
	rows, _ := response["permissionSets"].([]any)
	if len(rows) == 0 {
		return nil, fmt.Errorf("permission-set selector %q matched 0 permission sets", selector)
	}
	if len(rows) > 1 {
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			if item, ok := row.(map[string]any); ok {
				ids = append(ids, strings.TrimSpace(fmt.Sprint(item["id"])))
			}
		}
		return nil, fmt.Errorf("permission-set selector %q matched %d permission sets: %s",
			selector, len(rows), strings.Join(ids, ", "))
	}
	permissionSet, ok := rows[0].(map[string]any)
	if !ok || strings.TrimSpace(fmt.Sprint(permissionSet["id"])) == "" {
		return nil, fmt.Errorf("permission-set selector %q returned an invalid permission set", selector)
	}
	return permissionSet, nil
}

func handleReportShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	switch strings.TrimSpace(action) {
	case "get", "getList":
		body, err := reportListShortcutBody(args)
		if err != nil {
			return err
		}
		c, _, err := newClient([]string{projectPath}, cwd)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/reports:query", body)
	case "detail", "editInfo":
		body, err := reportDetailShortcutBody(args)
		if err != nil {
			return err
		}
		c, _, err := newClient([]string{projectPath}, cwd)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/reports:detail", body)
	case "create":
		body, err := reportSaveShortcutBody(args, false)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "create")
	case "update", "save", "modify", "editSave":
		body, err := reportSaveShortcutBody(args, true)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "upsert")
	case "delete", "remove":
		body, err := reportDeleteShortcutBody(args)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "delete")
	default:
		return fmt.Errorf("unsupported report shortcut action: %s", action)
	}
}

func handleTypedReportShortcut(action string, resource string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	switch strings.TrimSpace(action) {
	case "create":
		body, err := typedReportSaveShortcutBody(resource, args, false)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "create")
	case "update", "save", "modify", "editSave":
		body, err := typedReportSaveShortcutBody(resource, args, true)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "upsert")
	default:
		return fmt.Errorf("unsupported %s shortcut action: %s", resource, action)
	}
}

func handleReportFolderShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	switch strings.TrimSpace(action) {
	case "get", "getList":
		body, err := reportFolderListShortcutBody(args)
		if err != nil {
			return err
		}
		c, _, err := newClient([]string{projectPath}, cwd)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/report-folders:query", body)
	case "detail", "editInfo":
		body, err := reportFolderDetailShortcutBody(args)
		if err != nil {
			return err
		}
		c, _, err := newClient([]string{projectPath}, cwd)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/report-folders:detail", body)
	case "create", "add":
		body, err := reportFolderCreateShortcutBody(args, false)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "folder-create")
	case "update", "save", "modify", "editSave":
		body, err := reportFolderCreateShortcutBody(args, true)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "folder-update")
	case "delete", "remove":
		body, err := reportFolderDeleteShortcutBody(args)
		if err != nil {
			return err
		}
		return planShortcut(stdout, cwd, projectPath, "reports", body, "folder-delete")
	default:
		return fmt.Errorf("unsupported reportFolder shortcut action: %s", action)
	}
}

func handleDashboardFolderShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "create" || action == "add" || action == "update" || action == "save" || action == "modify" ||
		action == "editSave" || action == "delete" || action == "remove" || action == "pin" || action == "unpin" {
		if err := requireDashboardFolderCapability(c, "folder-"+map[string]string{
			"create": "create", "add": "create", "update": "update", "save": "update", "modify": "update",
			"editSave": "update", "delete": "delete", "remove": "delete", "pin": "pin", "unpin": "unpin",
		}[action]); err != nil {
			return err
		}
	}
	switch action {
	case "capabilities":
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities dashboardFolder <projectPath>")
		}
		return c.getJSON(stdout, "/metadata/v1/dashboard-folders/capabilities")
	case "get", "getList":
		body := map[string]any{}
		if len(args) > 1 {
			return fmt.Errorf("cloudcc get dashboardFolder <projectPath> [@filter.json]")
		}
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			if looksLikeJSONArg(args[0]) {
				body, err = parseObject(args[0], "cloudcc get dashboardFolder")
			} else {
				body["keyword"] = strings.TrimSpace(args[0])
			}
			if err != nil {
				return err
			}
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/dashboard-folders:query", body)
	case "detail", "editInfo":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc detail dashboardFolder <projectPath> <folderId>")
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/dashboard-folders:detail", map[string]any{"id": strings.TrimSpace(args[0])})
	case "candidates":
		if len(args) < 1 || len(args) > 2 {
			return fmt.Errorf("cloudcc candidates dashboardFolder <projectPath> <dashboards|share-principals> [@filter.json]")
		}
		body := map[string]any{"section": strings.TrimSpace(args[0])}
		if len(args) == 2 {
			extra, parseErr := parseObject(args[1], "cloudcc candidates dashboardFolder")
			if parseErr != nil {
				return parseErr
			}
			for k, v := range extra {
				body[k] = v
			}
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/dashboard-folders:candidates", body)
	case "create", "add":
		if len(args) != 1 || !looksLikeJSONArg(args[0]) {
			return fmt.Errorf("cloudcc create dashboardFolder <projectPath> <@spec.json>")
		}
		body, parseErr := parseObject(args[0], "cloudcc create dashboardFolder")
		if parseErr != nil {
			return parseErr
		}
		return planShortcut(stdout, cwd, projectPath, "dashboards", body, "folder-create")
	case "update", "save", "modify", "editSave":
		if len(args) != 2 || strings.TrimSpace(args[0]) == "" || !looksLikeJSONArg(args[1]) {
			return fmt.Errorf("cloudcc update dashboardFolder <projectPath> <folderId> <@patch.json>")
		}
		id := strings.TrimSpace(args[0])
		body, parseErr := parseObject(args[1], "cloudcc update dashboardFolder")
		if parseErr != nil {
			return parseErr
		}
		body["id"] = id
		if _, ok := body["expectedRevision"]; !ok {
			revision, fetchErr := dashboardFolderRevision(c, id)
			if fetchErr != nil {
				return fetchErr
			}
			body["expectedRevision"] = revision
		}
		return planShortcut(stdout, cwd, projectPath, "dashboards", body, "folder-update")
	case "delete", "remove":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc delete dashboardFolder <projectPath> <folderId>")
		}
		id := strings.TrimSpace(args[0])
		revision, fetchErr := dashboardFolderRevision(c, id)
		if fetchErr != nil {
			return fetchErr
		}
		return planShortcut(stdout, cwd, projectPath, "dashboards", map[string]any{"id": id, "expectedRevision": revision}, "folder-delete")
	case "pin", "unpin":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s dashboardFolder <projectPath> <folderId>", action)
		}
		return planShortcut(stdout, cwd, projectPath, "dashboards", map[string]any{"id": strings.TrimSpace(args[0])}, "folder-"+action)
	default:
		return fmt.Errorf("unsupported dashboardFolder shortcut action: %s", action)
	}
}

func requireDashboardFolderCapability(c *client, operation string) error {
	capabilities, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/dashboard-folders/capabilities", nil)
	if err != nil {
		return fmt.Errorf("dashboardFolder requires MetadataService 1.2.14 or newer: %w", err)
	}
	values, ok := capabilities["operations"].([]any)
	if !ok {
		return fmt.Errorf("dashboardFolder requires MetadataService 1.2.14 or newer: capabilities omitted operations")
	}
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(fmt.Sprint(value)), operation) {
			return nil
		}
	}
	return fmt.Errorf("dashboardFolder operation %s is unavailable; requires MetadataService 1.2.14 or newer", operation)
}

func dashboardFolderRevision(c *client, id string) (string, error) {
	response, err := c.requestJSONMap(http.MethodPost, "/metadata/v1/dashboard-folders:detail", map[string]any{"id": id})
	if err != nil {
		return "", err
	}
	revision := strings.TrimSpace(fmt.Sprint(response["revision"]))
	if revision == "" || revision == "<nil>" {
		return "", fmt.Errorf("dashboard folder detail omitted revision")
	}
	return revision, nil
}

// NormalizeReportShortcut converts the stable report and report-folder CLI
// arguments into the request body accepted by both providers. It deliberately
// contains no MetadataService I/O, so UIAPI execution retains the same input
// validation and report-type defaults as MSAPI execution.
func NormalizeReportShortcut(action string, resource string, args []string) (map[string]any, error) {
	action = strings.TrimSpace(action)
	resource = strings.TrimSpace(resource)
	switch resource {
	case "report", "reports":
		switch action {
		case "get", "getList":
			return reportListShortcutBody(args)
		case "detail", "editInfo":
			return reportDetailShortcutBody(args)
		case "create":
			return reportSaveShortcutBody(args, false)
		case "update", "save", "modify", "editSave":
			return reportSaveShortcutBody(args, true)
		case "delete", "remove":
			return reportDeleteShortcutBody(args)
		}
	case "reportTabular", "reportSummary", "reportMatrix", "reportRatio":
		if action == "create" {
			return typedReportSaveShortcutBody(resource, args, false)
		}
		if action == "update" || action == "save" || action == "modify" || action == "editSave" {
			return typedReportSaveShortcutBody(resource, args, true)
		}
	case "reportFolder":
		switch action {
		case "get", "getList":
			return reportFolderListShortcutBody(args)
		case "detail", "editInfo":
			return reportFolderDetailShortcutBody(args)
		case "create", "add":
			return reportFolderCreateShortcutBody(args, false)
		case "update", "save", "modify", "editSave":
			return reportFolderCreateShortcutBody(args, true)
		case "delete", "remove":
			return reportFolderDeleteShortcutBody(args)
		}
	}
	return nil, fmt.Errorf("unsupported %s shortcut action: %s", resource, action)
}

func planShortcut(stdout io.Writer, cwd string, projectPath string, domain string, spec map[string]any, operation string) error {
	body, err := json.Marshal(spec)
	if err != nil {
		return err
	}
	return Handle("plan", "msapi", []string{projectPath, domain, string(body), operation}, stdout, cwd)
}

func reportListShortcutBody(args []string) (map[string]any, error) {
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		if body, err := parseObject(args[0], "cloudcc get report"); err == nil {
			setReportListShortcutDefaults(body)
			return body, nil
		}
	}
	body := map[string]any{}
	fields := []string{"folderId", "searchKeyWord", "page", "pageSize", "orderField", "orderType"}
	for i, field := range fields {
		if len(args) <= i || strings.TrimSpace(args[i]) == "" {
			continue
		}
		value := strings.TrimSpace(args[i])
		if field == "page" || field == "pageSize" {
			n, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("cloudcc get report: %s must be an integer", field)
			}
			body[field] = n
		} else {
			body[field] = value
		}
	}
	setReportListShortcutDefaults(body)
	return body, nil
}

func setReportListShortcutDefaults(body map[string]any) {
	if body["page"] == nil {
		body["page"] = 1
	}
	if body["pageSize"] == nil {
		body["pageSize"] = 20
	}
}

func reportDetailShortcutBody(args []string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return nil, fmt.Errorf("cloudcc detail report <projectPath> <reportId|encodedBodyJson>")
	}
	if body, err := parseObject(args[0], "cloudcc detail report"); err == nil {
		return body, nil
	}
	return map[string]any{"id": strings.TrimSpace(args[0])}, nil
}

func reportSaveShortcutBody(args []string, requireID bool) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		if requireID {
			return nil, fmt.Errorf("cloudcc update report <projectPath> <reportId> <encodedReportJson> OR cloudcc update report <projectPath> <encodedReportJson>")
		}
		return nil, fmt.Errorf("cloudcc create report <projectPath> <encodedReportJson>")
	}
	reportID := ""
	bodyArg := args[0]
	if requireID && len(args) > 1 {
		reportID = strings.TrimSpace(args[0])
		bodyArg = args[1]
	}
	body, err := parseObject(bodyArg, "cloudcc save report")
	if err != nil {
		return nil, err
	}
	if requireID {
		if reportID != "" {
			body["id"] = reportID
		}
		if firstShortcutValue(body, "id") == "" {
			return nil, fmt.Errorf("cloudcc update report: report id is required")
		}
	} else {
		delete(body, "id")
	}
	return body, nil
}

func reportMatrixSaveShortcutBody(args []string, requireID bool) (map[string]any, error) {
	return typedReportSaveShortcutBody("reportMatrix", args, requireID)
}

func typedReportSaveShortcutBody(resource string, args []string, requireID bool) (map[string]any, error) {
	body, err := reportSaveShortcutBody(args, requireID)
	if err != nil {
		if requireID {
			return nil, fmt.Errorf("cloudcc update %s <projectPath> <reportId> <encodedReportJson|@file> OR cloudcc update %s <projectPath> <encodedReportJson|@file>: %w", resource, resource, err)
		}
		return nil, fmt.Errorf("cloudcc create %s <projectPath> <encodedReportJson|@file>: %w", resource, err)
	}
	switch resource {
	case "reportTabular":
		normalizeTabularReportSpec(body)
		err = validateTabularReportSpec(body)
	case "reportSummary":
		normalizeSummaryReportSpec(body)
		err = validateSummaryReportSpec(body)
	case "reportRatio":
		normalizeRatioReportSpec(body)
		err = validateRatioReportSpec(body)
	default:
		normalizeMatrixReportSpec(body)
		err = validateMatrixReportSpec(body)
	}
	if err != nil {
		return nil, err
	}
	return body, nil
}

func normalizeTabularReportSpec(body map[string]any) {
	normalizeReportBaseSpec(body, "Tabular")
}

func normalizeSummaryReportSpec(body map[string]any) {
	normalizeReportBaseSpec(body, "Summary")
	ensureMatrixGroups(body)
	ensureMatrixSummaries(body)
}

func normalizeMatrixReportSpec(body map[string]any) {
	normalizeReportBaseSpec(body, "Matrix")
	ensureMatrixGroups(body)
	ensureMatrixSummaries(body)
}

func normalizeRatioReportSpec(body map[string]any) {
	normalizeReportBaseSpec(body, "ratio")
	ensureRatioDateGroup(body)
	ensureRatioExpressions(body)
	setShortcutDefault(body, "transversedatetypeone", "month")
	if dateField := firstShortcutValue(body, "transversegroupone", "dateFieldId", "dateField", "groupFieldId"); dateField != "" {
		setShortcutDefault(body, "datecon", dateField)
		if firstShortcutValue(body, "mainobjectcolumnid", "mainObjectColumnId") == "" && len(shortcutArray(body["fields"])) == 0 {
			body["mainobjectcolumnid"] = "totalrecord," + dateField
		}
	}
	if dateLocation := strings.ToLower(strings.TrimSpace(firstShortcutValue(body, "datelocation", "dateLocation"))); dateLocation != "" {
		body["datelocation"] = dateLocation
	}
}

func normalizeReportBaseSpec(body map[string]any, reportType string) {
	body["type"] = reportType
	body["reporttype"] = reportType
	setShortcutDefault(body, "islightning", "true")
	setShortcutDefault(body, "totalrecord", "1")
	setShortcutDefault(body, "scope", "user")
}

func setShortcutDefault(body map[string]any, key string, value any) {
	if strings.TrimSpace(fmt.Sprint(body[key])) == "" || fmt.Sprint(body[key]) == "<nil>" {
		body[key] = value
	}
}

func ensureMatrixGroups(body map[string]any) {
	groups := shortcutMap(body["groups"])
	if groups == nil {
		groups = map[string]any{}
		body["groups"] = groups
	}
	if _, ok := groups["rows"]; !ok {
		if rows := firstShortcutArray(body, "rows", "rowGroups", "transverseGroups"); len(rows) > 0 {
			groups["rows"] = rows
		}
	}
	if _, ok := groups["columns"]; !ok {
		if columns := firstShortcutArray(body, "columns", "columnGroups", "lengthwaysGroups"); len(columns) > 0 {
			groups["columns"] = columns
		}
	}
}

func ensureMatrixSummaries(body map[string]any) {
	if len(shortcutArray(body["summaries"])) > 0 || len(shortcutArray(body["gathers"])) > 0 {
		return
	}
	fields := firstShortcutArray(body, "summaryFields", "gatherFields")
	if len(fields) == 0 {
		return
	}
	summaries := make([]any, 0, len(fields))
	for _, field := range fields {
		if item, ok := field.(map[string]any); ok {
			summaries = append(summaries, item)
			continue
		}
		fieldID := strings.TrimSpace(fmt.Sprint(field))
		if fieldID != "" && fieldID != "<nil>" {
			summaries = append(summaries, map[string]any{"fieldId": fieldID, "method": "sum"})
		}
	}
	if len(summaries) > 0 {
		body["summaries"] = summaries
	}
}

func ensureRatioDateGroup(body map[string]any) {
	if firstShortcutValue(body, "transversegroupone") != "" {
		return
	}
	dateField := firstShortcutValue(body, "dateFieldId", "dateField", "groupFieldId")
	if dateField == "" {
		return
	}
	body["transversegroupone"] = dateField
}

func ensureRatioExpressions(body map[string]any) {
	if firstShortcutValue(body, "tbhbexpression", "tbhbExpression") != "" {
		return
	}
	expressions := firstShortcutArray(body, "ratioExpressions", "comparisonExpressions", "tbhbExpressions")
	if len(expressions) == 0 {
		return
	}
	payload := map[string]any{"data": expressions}
	encoded, err := json.Marshal(payload)
	if err == nil {
		body["tbhbexpression"] = string(encoded)
	}
}

func validateTabularReportSpec(body map[string]any) error {
	if !hasReportSource(body) {
		return fmt.Errorf("cloudcc reportTabular requires source object: provide objecta/mainObjectId/source.objects[0] or reporttypecustomid")
	}
	if !hasSelectedReportFields(body) {
		return fmt.Errorf("cloudcc reportTabular requires selected fields: provide fields[] or mainobjectcolumnid")
	}
	return validateReportDisplayFieldProjection(body)
}

func validateSummaryReportSpec(body map[string]any) error {
	if !hasReportSource(body) {
		return fmt.Errorf("cloudcc reportSummary requires source object: provide objecta/mainObjectId/source.objects[0] or reporttypecustomid")
	}
	rowGroups := matrixGroupArray(body, "rows", "transversegroupone", "transversegrouptwo", "transversegroupthree")
	if len(rowGroups) == 0 {
		return fmt.Errorf("cloudcc reportSummary requires row groups: provide groups.rows, rows, or transversegroupone/two/three")
	}
	if len(rowGroups) > 3 {
		return fmt.Errorf("cloudcc reportSummary supports up to 3 row groups, matching main-svc transversegroupone/two/three")
	}
	if !hasSelectedReportFields(body) {
		return fmt.Errorf("cloudcc reportSummary requires selected fields: provide fields[] or mainobjectcolumnid")
	}
	if err := validateReportRelation(body, "reportSummary"); err != nil {
		return err
	}
	if !hasAnyMatrixSummary(body) {
		return fmt.Errorf("cloudcc reportSummary requires a statistic: provide summaries[], gathers[], gatherfieldname, or totalrecord")
	}
	return validateReportDisplayFieldProjection(body)
}

func validateMatrixReportSpec(body map[string]any) error {
	rowGroups := matrixGroupArray(body, "rows", "transversegroupone", "transversegrouptwo", "transversegroupthree")
	columnGroups := matrixGroupArray(body, "columns", "lengthwaysgroupone", "lengthwaysgrouptwo")
	if len(rowGroups) == 0 || len(columnGroups) == 0 {
		return fmt.Errorf("cloudcc reportMatrix requires both row groups and column groups: provide groups.rows/groups.columns or rows/columns")
	}
	if len(rowGroups) > 2 {
		return fmt.Errorf("cloudcc reportMatrix supports up to 2 row groups; a third row group is not persisted by main-svc")
	}
	if len(columnGroups) > 2 {
		return fmt.Errorf("cloudcc reportMatrix supports up to 2 column groups, matching main-svc lengthwaysgroupone/two")
	}
	if !hasSelectedReportFields(body) {
		return fmt.Errorf("cloudcc reportMatrix requires selected fields: provide fields[] or mainobjectcolumnid")
	}
	if err := validateReportRelation(body, "reportMatrix"); err != nil {
		return err
	}
	if !hasAnyMatrixSummary(body) {
		return fmt.Errorf("cloudcc reportMatrix requires a statistic: provide summaries[], gathers[], gatherfieldname, or totalrecord")
	}
	if isShortcutTruthy(firstShortcutValue(body, "isshowchart", "showChart")) || isShortcutTruthy(firstShortcutValue(shortcutMap(body["options"]), "showChart")) {
		if firstShortcutValue(body, "dashboardtype", "dashboardType") == "" && firstShortcutValue(shortcutMap(body["chart"]), "type") == "" {
			return fmt.Errorf("cloudcc reportMatrix with isshowchart=true requires dashboardtype or chart.type")
		}
		if firstShortcutValue(body, "xcon", "xCon") == "" && firstShortcutValue(shortcutMap(body["chart"]), "x") == "" {
			return fmt.Errorf("cloudcc reportMatrix with isshowchart=true requires xcon or chart.x")
		}
		if firstShortcutValue(body, "ycon", "yCon") == "" && firstShortcutValue(shortcutMap(body["chart"]), "y") == "" {
			return fmt.Errorf("cloudcc reportMatrix with isshowchart=true requires ycon or chart.y")
		}
	}
	if hasShortcutDateRange(body) && firstShortcutValue(body, "datecon", "dateCon", "dateCondition") == "" &&
		firstShortcutValue(body, "dateFieldId", "dateField", "groupFieldId") == "" &&
		firstShortcutValue(shortcutMap(body["timeFrame"]), "dateFieldId", "fieldId") == "" &&
		firstShortcutValue(shortcutMap(body["dateRange"]), "dateFieldId") == "" {
		return fmt.Errorf("cloudcc reportMatrix with datarange/startdate/enddate requires datecon, dateCondition, or timeFrame.dateFieldId")
	}
	return validateReportDisplayFieldProjection(body)
}

func validateRatioReportSpec(body map[string]any) error {
	if !hasReportSource(body) {
		return fmt.Errorf("cloudcc reportRatio requires source object: provide objecta/mainObjectId/source.objects[0] or reporttypecustomid")
	}
	if firstShortcutValue(body, "transversegroupone", "dateFieldId", "dateField", "groupFieldId") == "" {
		return fmt.Errorf("cloudcc reportRatio requires date group field: provide dateFieldId/dateField/groupFieldId or transversegroupone")
	}
	if !hasSelectedReportFields(body) {
		return fmt.Errorf("cloudcc reportRatio requires selected fields: provide fields[] or mainobjectcolumnid")
	}
	if err := validateReportRelation(body, "reportRatio"); err != nil {
		return err
	}
	dateLocation := strings.ToLower(strings.TrimSpace(firstShortcutValue(body, "datelocation", "dateLocation")))
	if dateLocation != "" && dateLocation != "first" && dateLocation != "end" {
		return fmt.Errorf("cloudcc reportRatio datelocation must be first or end")
	}
	dateType := firstShortcutValue(body, "transversedatetypeone", "transverseDateTypeOne")
	if dateType != "" && !isSupportedReportDateType(dateType) {
		return fmt.Errorf("cloudcc reportRatio transversedatetypeone must be day, week, month, quarter, year, FY, FQ, CY, or CQ")
	}
	return validateReportDisplayFieldProjection(body)
}

func validateReportDisplayFieldProjection(body map[string]any) error {
	if _, structuredFields := body["fields"]; !structuredFields {
		return nil
	}
	explicit := firstShortcutValue(body, "mainObjectColumnId", "mainobjectcolumnid")
	if explicit == "" {
		return nil
	}

	expected := make([]string, 0)
	for _, field := range shortcutArray(body["fields"]) {
		if value, ok := field.(string); ok {
			expected = appendUniqueReportField(expected, value)
			continue
		}
		expected = appendUniqueReportField(expected,
			firstShortcutValue(shortcutMap(field), "fieldId", "field", "id"))
	}
	for _, group := range matrixGroupArray(body, "rows", "transversegroupone", "transversegrouptwo", "transversegroupthree") {
		expected = appendUniqueReportField(expected, reportGroupFieldID(group))
	}
	for _, group := range matrixGroupArray(body, "columns", "lengthwaysgroupone", "lengthwaysgrouptwo") {
		expected = appendUniqueReportField(expected, reportGroupFieldID(group))
	}
	if firstShortcutValue(body, "totalrecord") == "1" || shortcutBool(body, "totalRecord") {
		expected = appendUniqueReportField(expected, "totalrecord")
	}

	actual := make([]string, 0)
	for _, field := range strings.Split(explicit, ",") {
		actual = appendUniqueReportField(actual, field)
	}
	if !equalReportFieldProjection(expected, actual) {
		return fmt.Errorf("cloudcc typed report fields[] and mainobjectcolumnid must describe the same ordered display/group field set (expected %s, got %s)",
			strings.Join(expected, ","), strings.Join(actual, ","))
	}
	return nil
}

func reportGroupFieldID(group any) string {
	if value, ok := group.(string); ok {
		return value
	}
	return firstShortcutValue(shortcutMap(group), "fieldId", "field", "dateFieldId", "dateField", "groupFieldId")
}

func appendUniqueReportField(fields []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fields
	}
	for _, existing := range fields {
		if existing == value {
			return fields
		}
	}
	return append(fields, value)
}

func equalReportFieldProjection(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func validateReportRelation(body map[string]any, resource string) error {
	if matrixReportTypeCustomID(body) != "" {
		return nil
	}
	for index := 1; index <= 3; index++ {
		if !hasReportObjectAt(body, index) {
			continue
		}
		label := reportRelationLabel(index)
		optionKey := "option" + label
		findIDKey := label + "findid"
		option := reportRelationFieldValue(body, index, optionKey, "option", "relationType")
		option = strings.ToLower(strings.TrimSpace(option))
		if option != "" {
			body[optionKey] = option
		}
		if option == "" {
			return fmt.Errorf("cloudcc %s source object %s requires %s or source.objects[%d].option (expected inner or outer)", resource, strings.ToUpper(label), optionKey, index)
		}
		if option != "inner" && option != "outer" {
			return fmt.Errorf("cloudcc %s %s/source.objects[%d].option must be inner or outer", resource, optionKey, index)
		}
		if reportRelationFieldValue(body, index, findIDKey, "findId", "findid", "referenceFieldId") == "" {
			return fmt.Errorf("cloudcc %s source object %s requires %s or source.objects[%d].findId", resource, strings.ToUpper(label), findIDKey, index)
		}
	}
	return nil
}

func hasReportObjectAt(body map[string]any, index int) bool {
	switch index {
	case 1:
		return hasSecondReportObject(body)
	case 2:
		return firstShortcutValue(body, "objectc", "cObjectId", "cobjectid") != "" ||
			sourceObjectValue(body, index, "objectId", "objId", "id", "object", "apiName") != ""
	case 3:
		return firstShortcutValue(body, "objectd", "dObjectId", "dobjectid") != "" ||
			sourceObjectValue(body, index, "objectId", "objId", "id", "object", "apiName") != ""
	default:
		return false
	}
}

func reportRelationLabel(index int) string {
	switch index {
	case 1:
		return "b"
	case 2:
		return "c"
	case 3:
		return "d"
	default:
		return ""
	}
}

func reportRelationFieldValue(body map[string]any, index int, directKey string, sourceKeys ...string) string {
	if value := firstShortcutValue(body, directKey); value != "" {
		return value
	}
	return sourceObjectValue(body, index, sourceKeys...)
}

func matrixReportTypeCustomID(body map[string]any) string {
	if value := firstShortcutValue(body, "reportTypeCustomId", "reporttypecustomid"); value != "" {
		return value
	}
	if source := shortcutMap(body["source"]); source != nil {
		return firstShortcutValue(source, "reportTypeCustomId", "reporttypecustomid")
	}
	return ""
}

func matrixGroupArray(body map[string]any, key string, directKeys ...string) []any {
	if groups := shortcutMap(body["groups"]); groups != nil {
		if value, present := groups[key]; present {
			return shortcutArray(value)
		}
	}
	if value, present := body[key]; present {
		return shortcutArray(value)
	}
	result := make([]any, 0, len(directKeys))
	for _, key := range directKeys {
		if value := firstShortcutValue(body, key); value != "" {
			result = append(result, value)
		}
	}
	if len(result) > 0 {
		return result
	}
	return nil
}

func hasReportSource(body map[string]any) bool {
	return matrixReportTypeCustomID(body) != "" ||
		firstShortcutValue(body, "objecta", "mainObjectId", "objectId") != "" ||
		matrixRelationValue(body, 0, "objectId", "objId", "id", "object", "apiName") != ""
}

func hasSelectedReportFields(body map[string]any) bool {
	return firstShortcutValue(body, "mainobjectcolumnid", "mainObjectColumnId") != "" || len(shortcutArray(body["fields"])) > 0
}

func hasSecondReportObject(body map[string]any) bool {
	if firstShortcutValue(body, "objectb", "relatedObjectId") != "" {
		return true
	}
	return matrixRelationValue(body, 1, "objectId", "objId", "id", "object", "apiName") != ""
}

func matrixRelationValue(body map[string]any, index int, keys ...string) string {
	for _, key := range keys {
		if value := firstShortcutValue(body, key); value != "" {
			return value
		}
	}
	return sourceObjectValue(body, index, keys...)
}

func sourceObjectValue(body map[string]any, index int, keys ...string) string {
	source := shortcutMap(body["source"])
	if source == nil {
		return ""
	}
	objects := shortcutArray(source["objects"])
	if len(objects) <= index {
		return ""
	}
	if value, ok := objects[index].(string); ok {
		return strings.TrimSpace(value)
	}
	object := shortcutMap(objects[index])
	if object == nil {
		return ""
	}
	return firstShortcutValue(object, keys...)
}

func hasAnyMatrixSummary(body map[string]any) bool {
	return len(shortcutArray(body["summaries"])) > 0 ||
		len(shortcutArray(body["gathers"])) > 0 ||
		firstShortcutValue(body, "gatherfieldname", "gatherFieldName", "totalrecord") != ""
}

func hasShortcutDateRange(body map[string]any) bool {
	return firstShortcutValue(body,
		"datarange", "dataRange", "reportTimeType",
		"startdate", "startDate", "startdatestr", "startDateStr",
		"enddate", "endDate", "enddatestr", "endDateStr") != ""
}

func isShortcutTruthy(value string) bool {
	normalized := strings.ToLower(strings.TrimSpace(value))
	return normalized == "true" || normalized == "1" || normalized == "yes"
}

func isSupportedReportDateType(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "day", "week", "month", "quarter", "year", "fy", "fq", "cy", "cq":
		return true
	default:
		return false
	}
}

func firstShortcutArray(body map[string]any, keys ...string) []any {
	for _, key := range keys {
		if values := shortcutArray(body[key]); len(values) > 0 {
			return values
		}
	}
	return nil
}

func shortcutArray(value any) []any {
	switch items := value.(type) {
	case []any:
		return items
	case []map[string]any:
		result := make([]any, 0, len(items))
		for _, item := range items {
			result = append(result, item)
		}
		return result
	default:
		return nil
	}
}

func shortcutMap(value any) map[string]any {
	if item, ok := value.(map[string]any); ok {
		return item
	}
	return nil
}

func reportDeleteShortcutBody(args []string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return nil, fmt.Errorf("cloudcc delete report <projectPath> <reportId> [confirmdelete]")
	}
	body := map[string]any{"id": strings.TrimSpace(args[0])}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		body["confirmdelete"] = strings.TrimSpace(args[1])
	}
	return body, nil
}

func reportFolderListShortcutBody(args []string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return map[string]any{}, nil
	}
	if body, err := parseObject(args[0], "cloudcc get reportFolder"); err == nil {
		return body, nil
	}
	return map[string]any{"searchKeyWord": strings.TrimSpace(args[0])}, nil
}

func reportFolderDetailShortcutBody(args []string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return nil, fmt.Errorf("cloudcc detail reportFolder <projectPath> <folderId|encodedBodyJson>")
	}
	if body, err := parseObject(args[0], "cloudcc detail reportFolder"); err == nil {
		return body, nil
	}
	return map[string]any{"id": strings.TrimSpace(args[0])}, nil
}

func reportFolderCreateShortcutBody(args []string, requireID bool) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		if requireID {
			return nil, fmt.Errorf("cloudcc update reportFolder <projectPath> <folderId> <encodedOptionsJson>")
		}
		return nil, fmt.Errorf("cloudcc create reportFolder <projectPath> <name> [encodedOptionsJson]")
	}
	body := map[string]any{}
	if requireID {
		body["id"] = strings.TrimSpace(args[0])
		if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
			options, err := parseObject(args[1], "cloudcc update reportFolder")
			if err != nil {
				return nil, err
			}
			for key, value := range options {
				body[key] = value
			}
		}
		return body, nil
	}
	if len(args) == 1 && looksLikeJSONArg(args[0]) {
		options, err := parseObject(args[0], "cloudcc create reportFolder")
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(firstShortcutValue(options, "name")) == "" {
			return nil, fmt.Errorf("cloudcc create reportFolder JSON requires name")
		}
		return options, nil
	}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		options, err := parseObject(args[1], "cloudcc create reportFolder")
		if err != nil {
			return nil, err
		}
		for key, value := range options {
			body[key] = value
		}
	}
	body["name"] = strings.TrimSpace(args[0])
	return body, nil
}

func reportFolderDeleteShortcutBody(args []string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return nil, fmt.Errorf("cloudcc delete reportFolder <projectPath> <folderId>")
	}
	return map[string]any{"id": strings.TrimSpace(args[0])}, nil
}

func profileShortcutValue(args []string, required bool) (string, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		if required {
			return "", fmt.Errorf("profile selector is required (id, name, or apiName)")
		}
		return "", nil
	}
	value := strings.TrimSpace(args[0])
	if !looksLikeJSONArg(value) {
		return value, nil
	}
	body, err := parseObject(value, "profile selector/filter")
	if err != nil {
		return "", err
	}
	resolved := firstShortcutValue(body, "selector", "id", "profileId", "apiName", "profilename", "profileName", "name", "filter")
	if resolved == "" && required {
		return "", fmt.Errorf("profile selector JSON must contain id, profileId, apiName, profilename, profileName, or name")
	}
	return resolved, nil
}

func profileListPath(filter string, selector string) string {
	values := url.Values{}
	if strings.TrimSpace(filter) != "" {
		values.Set("filter", strings.TrimSpace(filter))
	}
	if strings.TrimSpace(selector) != "" {
		values.Set("selector", strings.TrimSpace(selector))
	}
	if len(values) == 0 {
		return "/metadata/v1/profiles"
	}
	return "/metadata/v1/profiles?" + values.Encode()
}

func (c *client) resolveUniqueProfile(selector string) (map[string]any, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil, fmt.Errorf("profile selector is required (id, name, or apiName)")
	}
	response, err := c.requestJSONMap(http.MethodGet, profileListPath("", selector), nil)
	if err != nil {
		return nil, err
	}
	rows, _ := response["profiles"].([]any)
	if len(rows) == 0 {
		return nil, fmt.Errorf("profile selector %q matched 0 profiles", selector)
	}
	if len(rows) > 1 {
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			if item, ok := row.(map[string]any); ok {
				ids = append(ids, strings.TrimSpace(fmt.Sprint(item["id"])))
			}
		}
		return nil, fmt.Errorf("profile selector %q matched %d profiles (%s); use a unique profile id or apiName", selector, len(rows), strings.Join(ids, ", "))
	}
	profile, ok := rows[0].(map[string]any)
	if !ok || strings.TrimSpace(fmt.Sprint(profile["id"])) == "" {
		return nil, fmt.Errorf("profile selector %q returned a row without id", selector)
	}
	return profile, nil
}

func isShortcutRead(action string) bool {
	switch strings.TrimSpace(action) {
	case "get", "detail", "getList", "newInfo", "editInfo", "validDelete", "runtime":
		return true
	default:
		return false
	}
}

func isFiscalYearShortcutResource(resource string) bool {
	switch strings.TrimSpace(resource) {
	case "fiscalYear", "fiscal-year", "fiscalYears", "fiscalyears", "fiscal-years",
		"companyFiscalYear", "company-fiscal-year":
		return true
	default:
		return false
	}
}

func isAreaShortcutResource(resource string) bool {
	switch strings.TrimSpace(resource) {
	case "area", "areas", "hierarchicalStructure", "hierarchical-structure", "region":
		return true
	default:
		return false
	}
}

func isCurrencyShortcutResource(resource string) bool {
	switch strings.TrimSpace(resource) {
	case "currency", "currencies", "companyCurrency", "company-currency", "companyCurrencySet",
		"currencyManage", "currency-management":
		return true
	default:
		return false
	}
}

func shortcutProjectPath(args []string, cwd string) (string, []string) {
	if len(args) == 0 {
		return cwd, nil
	}
	first := strings.TrimSpace(args[0])
	if first == "" {
		return cwd, args[1:]
	}
	if looksLikeJSONArg(first) {
		return cwd, args
	}
	return first, args[1:]
}

func shortcutPlanSpec(action string, resource string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, resource)
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "market-seas" {
		action = strings.TrimSpace(action)
		switch action {
		case "create":
			if len(args) != 1 || !looksLikeJSONArg(args[0]) {
				return nil, "", fmt.Errorf("cloudcc create marketSea <projectPath> <@pool-create.json>")
			}
			body, err := parseObject(args[0], "cloudcc create marketSea")
			return body, "create", err
		case "update", "assign":
			if len(args) != 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" || !looksLikeJSONArg(args[2]) {
				return nil, "", fmt.Errorf("cloudcc %s marketSea <projectPath> <Account|Lead> <pool-selector> <@spec.json>", action)
			}
			body, err := parseObject(args[2], "cloudcc "+action+" marketSea")
			if err != nil {
				return nil, "", err
			}
			body["object"] = strings.TrimSpace(args[0])
			body["selector"] = strings.TrimSpace(args[1])
			return body, action, nil
		case "delete":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return nil, "", fmt.Errorf("cloudcc delete marketSea <projectPath> <Account|Lead> <pool-selector>")
			}
			return map[string]any{"object": strings.TrimSpace(args[0]), "selector": strings.TrimSpace(args[1])}, "delete", nil
		case "configureLimits", "configure-limits":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || !looksLikeJSONArg(args[1]) {
				return nil, "", fmt.Errorf("cloudcc configureLimits marketSea <projectPath> <Account|Lead> <@limits.json>")
			}
			body, err := parseObject(args[1], "cloudcc configureLimits marketSea")
			if err != nil {
				return nil, "", err
			}
			body["object"] = strings.TrimSpace(args[0])
			return body, "configure-limits", nil
		case "upsertLimit", "upsert-limit":
			if len(args) != 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return nil, "", fmt.Errorf("cloudcc upsertLimit marketSea <projectPath> <Account|Lead> <user-selector> <limit>")
			}
			limit, err := strconv.Atoi(strings.TrimSpace(args[2]))
			if err != nil || limit <= 0 {
				return nil, "", fmt.Errorf("limit must be a positive integer")
			}
			return map[string]any{"object": strings.TrimSpace(args[0]), "user": strings.TrimSpace(args[1]), "limit": limit}, "upsert-limit", nil
		case "deleteLimit", "delete-limit":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return nil, "", fmt.Errorf("cloudcc deleteLimit marketSea <projectPath> <Account|Lead> <user-selector>")
			}
			return map[string]any{"object": strings.TrimSpace(args[0]), "user": strings.TrimSpace(args[1])}, "delete-limit", nil
		case "setSwitch", "set-switch":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" {
				return nil, "", fmt.Errorf("cloudcc setSwitch marketSea <projectPath> <Account|Lead> <true|false>")
			}
			enabled, err := strconv.ParseBool(strings.TrimSpace(args[1]))
			if err != nil {
				return nil, "", fmt.Errorf("enabled must be true or false")
			}
			return map[string]any{"object": strings.TrimSpace(args[0]), "enabled": enabled}, "set-switch", nil
		}
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "dupe-catchers" {
		switch strings.TrimSpace(action) {
		case "create-rule", "createRule":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || !looksLikeJSONArg(args[1]) {
				return nil, "", fmt.Errorf("cloudcc create-rule dupeCatcher <projectPath> <filterId> <@rule.json>")
			}
			rule, err := parseObject(args[1], "cloudcc create-rule dupeCatcher")
			if err != nil {
				return nil, "", err
			}
			return map[string]any{"filterId": strings.TrimSpace(args[0]), "rule": rule}, "create-rule", nil
		case "update-rule", "updateRule":
			if len(args) != 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" || !looksLikeJSONArg(args[2]) {
				return nil, "", fmt.Errorf("cloudcc update-rule dupeCatcher <projectPath> <filterId> <ruleId> <@patch.json>")
			}
			rule, err := parseObject(args[2], "cloudcc update-rule dupeCatcher")
			if err != nil {
				return nil, "", err
			}
			rule["ruleId"] = strings.TrimSpace(args[1])
			return map[string]any{"filterId": strings.TrimSpace(args[0]), "rule": rule}, "update-rule", nil
		case "delete-rule", "deleteRule":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return nil, "", fmt.Errorf("cloudcc delete-rule dupeCatcher <projectPath> <filterId> <ruleId>")
			}
			return map[string]any{"filterId": strings.TrimSpace(args[0]), "ruleId": strings.TrimSpace(args[1])}, "delete-rule", nil
		}
	}
	if isWorkflowActionDomain(lowCodeShortcutDomains[strings.TrimSpace(resource)]) {
		switch strings.TrimSpace(action) {
		case "update", "save":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || !looksLikeJSONArg(args[1]) {
				return nil, "", fmt.Errorf("cloudcc %s %s <projectPath> <selector> <@spec.json>", action, resource)
			}
			body, err := parseObject(args[1], "cloudcc "+action+" "+resource)
			if err != nil {
				return nil, "", err
			}
			body["selector"] = strings.TrimSpace(args[0])
			return body, "update", nil
		case "delete", "remove":
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return nil, "", fmt.Errorf("cloudcc delete %s <projectPath> <selector>", resource)
			}
			return map[string]any{"selector": strings.TrimSpace(args[0])}, "delete", nil
		default:
			body, _, err := shortcutBodySpec(action, resource, args)
			return body, operation, err
		}
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "email-templates" {
		folder := strings.TrimSpace(resource) == "emailTemplateFolder"
		action = strings.TrimSpace(action)
		if action == "delete" {
			if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
				return nil, "", fmt.Errorf("cloudcc delete %s <projectPath> <selector> [--cascade-templates]", resource)
			}
			body := map[string]any{"selector": strings.TrimSpace(args[0])}
			if len(args) == 2 {
				if !folder || strings.TrimSpace(args[1]) != "--cascade-templates" {
					return nil, "", fmt.Errorf("unsupported delete option: %s", args[1])
				}
				body["cascadeTemplates"] = true
			}
			if folder {
				return body, "delete-folder", nil
			}
			return body, "delete", nil
		}
		if action == "update" || action == "save" || action == "assign" {
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || !looksLikeJSONArg(args[1]) {
				return nil, "", fmt.Errorf("cloudcc %s %s <projectPath> <selector> <@spec.json>", action, resource)
			}
			body, err := parseObject(args[1], "cloudcc "+action+" "+resource)
			if err != nil {
				return nil, "", err
			}
			body["selector"] = strings.TrimSpace(args[0])
			if !folder {
				if err := expandEmailTemplateContent(body, args[1]); err != nil {
					return nil, "", err
				}
				return body, "update", nil
			}
			if action == "assign" {
				return body, "assign-folder-access", nil
			}
			return body, "update-folder", nil
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		if err != nil {
			return nil, "", err
		}
		if !folder {
			if err := expandEmailTemplateContent(body, firstShortcutArg(args, 0)); err != nil {
				return nil, "", err
			}
			return body, "create", nil
		}
		return body, "create-folder", nil
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "queues" {
		switch strings.TrimSpace(action) {
		case "update", "save", "assign":
			if len(args) == 2 && strings.TrimSpace(args[0]) != "" && looksLikeJSONArg(args[1]) {
				body, err := parseObject(args[1], "cloudcc "+action+" queue")
				if err != nil {
					return nil, "", err
				}
				body["selector"] = strings.TrimSpace(args[0])
				return body, map[bool]string{true: "assign", false: "update"}[strings.TrimSpace(action) == "assign"], nil
			}
		case "delete":
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				return map[string]any{"selector": strings.TrimSpace(args[0])}, "delete", nil
			}
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, operation, err
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "public-groups" {
		switch strings.TrimSpace(action) {
		case "update", "save", "assign":
			if len(args) == 2 && strings.TrimSpace(args[0]) != "" && looksLikeJSONArg(args[1]) {
				body, err := parseObject(args[1], "cloudcc "+action+" publicGroup")
				if err != nil {
					return nil, "", err
				}
				body["selector"] = strings.TrimSpace(args[0])
				if strings.TrimSpace(action) == "assign" {
					return body, "assign", nil
				}
				return body, "update", nil
			}
		case "delete":
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" && !looksLikeJSONArg(args[0]) {
				return map[string]any{"selector": strings.TrimSpace(args[0])}, "delete", nil
			}
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, operation, err
	}
	if resource == "role" {
		switch strings.TrimSpace(action) {
		case "move":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return nil, "", fmt.Errorf("cloudcc move role <projectPath> <role-selector> <new-parent-selector>")
			}
			return map[string]any{"selector": strings.TrimSpace(args[0]), "newParentSelector": strings.TrimSpace(args[1])}, "move", nil
		case "update", "assign":
			if len(args) == 2 && strings.TrimSpace(args[0]) != "" && looksLikeJSONArg(args[1]) {
				body, err := parseObject(args[1], "cloudcc "+action+" role")
				if err != nil {
					return nil, "", err
				}
				body["selector"] = strings.TrimSpace(args[0])
				return body, strings.TrimSpace(action), nil
			}
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, operation, err
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "search-layouts" {
		if strings.TrimSpace(action) != "update" && strings.TrimSpace(action) != "save" {
			return nil, "", fmt.Errorf("cloudcc update searchLayout <projectPath> <@spec.json>")
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, "update", err
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "master-detail-adds" {
		action = strings.TrimSpace(action)
		switch action {
		case "create":
			if len(args) != 1 || !looksLikeJSONArg(args[0]) {
				return nil, "", fmt.Errorf("cloudcc create masterDetailAdd <projectPath> <@spec.json>")
			}
			body, err := parseObject(args[0], "cloudcc create masterDetailAdd")
			return body, "create", err
		case "update":
			if len(args) != 3 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" || !looksLikeJSONArg(args[2]) {
				return nil, "", fmt.Errorf("cloudcc update masterDetailAdd <projectPath> <object> <id-or-related-field> <@patch.json>")
			}
			body, err := parseObject(args[2], "cloudcc update masterDetailAdd")
			if err != nil {
				return nil, "", err
			}
			body["object"] = strings.TrimSpace(args[0])
			body["selector"] = strings.TrimSpace(args[1])
			return body, "update", nil
		case "delete":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return nil, "", fmt.Errorf("cloudcc delete masterDetailAdd <projectPath> <object> <id-or-related-field>")
			}
			return map[string]any{"object": strings.TrimSpace(args[0]), "selector": strings.TrimSpace(args[1])}, "delete", nil
		case "reorder":
			if len(args) != 2 || strings.TrimSpace(args[0]) == "" || !looksLikeJSONArg(args[1]) {
				return nil, "", fmt.Errorf("cloudcc reorder masterDetailAdd <projectPath> <object> <@order.json>")
			}
			body, err := parseObject(args[1], "cloudcc reorder masterDetailAdd")
			if err != nil {
				return nil, "", err
			}
			body["object"] = strings.TrimSpace(args[0])
			return body, "reorder", nil
		default:
			return nil, "", fmt.Errorf("unsupported masterDetailAdd write action: %s", action)
		}
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "field-tracking" {
		if strings.TrimSpace(action) == "clear" {
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return nil, "", fmt.Errorf("cloudcc clear fieldTracking <projectPath> <object>")
			}
			return map[string]any{"object": strings.TrimSpace(args[0])}, "clear", nil
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, "update", err
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "detail-page-reports" {
		switch strings.TrimSpace(action) {
		case "delete", "remove":
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" && !looksLikeJSONArg(args[0]) {
				return map[string]any{"id": strings.TrimSpace(args[0])}, "delete", nil
			}
		case "update", "modify", "save":
			if len(args) == 2 && strings.TrimSpace(args[0]) != "" && looksLikeJSONArg(args[1]) {
				body, err := parseObject(args[1], "cloudcc "+action+" detailPageReport")
				if err != nil {
					return nil, "", err
				}
				body["id"] = strings.TrimSpace(args[0])
				return body, "update", nil
			}
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, operation, err
	}
	if resource == "fieldDependency" || resource == "field-dependency" || resource == "field-dependencies" {
		fieldPairAction := strings.TrimSpace(action) == "delete" || strings.TrimSpace(action) == "applyGlobalDependency" || strings.TrimSpace(action) == "apply-global"
		if fieldPairAction && len(args) == 3 {
			body := map[string]any{
				"object":         strings.TrimSpace(args[0]),
				"controlField":   strings.TrimSpace(args[1]),
				"dependentField": strings.TrimSpace(args[2]),
			}
			if strings.TrimSpace(action) == "applyGlobalDependency" || strings.TrimSpace(action) == "apply-global" {
				body["mode"] = "global"
				operation = "apply-global"
			}
			return body, operation, nil
		}
		if fieldPairAction && (len(args) == 0 || !looksLikeJSONArg(args[0])) {
			return nil, "", fmt.Errorf("cloudcc %s fieldDependency <projectPath> <object> <control-field> <dependent-field> or <@spec.json>", action)
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		if strings.TrimSpace(action) == "applyGlobalDependency" || strings.TrimSpace(action) == "apply-global" {
			operation = "apply-global"
		}
		return body, operation, err
	}
	if resource == "lookupFilter" || resource == "lookup-filter" || resource == "lookup-filters" {
		if (strings.TrimSpace(action) == "delete" || strings.TrimSpace(action) == "remove") && len(args) == 2 {
			return map[string]any{"object": strings.TrimSpace(args[0]), "field": strings.TrimSpace(args[1])}, "delete", nil
		}
		body, _, err := shortcutBodySpec(action, resource, args)
		return body, operation, err
	}
	if resource == "object" {
		if operation == "create" {
			var accessable string
			var err error
			args, accessable, err = extractObjectCreateAccessableFlag(args)
			if err != nil {
				return nil, "", err
			}
			if len(args) > 0 && looksLikeJSONArg(args[0]) {
				body, err := parseObject(args[0], "cloudcc "+action+" object")
				if err == nil && accessable != "" {
					body["accessable"] = accessable
				}
				normalizeObjectShortcutSpec(body)
				return body, operation, err
			}
			spec := objectShortcutSpec(action, args)
			if accessable != "" {
				spec["accessable"] = accessable
			}
			return spec, operation, nil
		}
		if len(args) > 0 && looksLikeJSONArg(args[0]) {
			body, err := parseObject(args[0], "cloudcc "+action+" object")
			normalizeObjectShortcutSpec(body)
			return body, operation, err
		}
		return objectShortcutSpec(action, args), operation, nil
	}
	if resource == "validationRule" {
		return validationRuleShortcutSpec(action, args)
	}
	if resource == "workflow" || resource == "workflowRule" {
		return workflowShortcutSpec(action, args)
	}
	if isFiscalYearShortcutResource(resource) {
		return fiscalYearShortcutSpec(action, args)
	}
	if isAreaShortcutResource(resource) {
		return areaShortcutSpec(action, args)
	}
	if isCurrencyShortcutResource(resource) {
		return currencyShortcutSpec(action, args)
	}
	if resource == "recordType" && isRecordTypeDependencyAction(action) {
		body, _, err := shortcutBodySpec(action, resource, args)
		if err != nil {
			return nil, "", err
		}
		return body, "save-dependency", nil
	}
	if resource == "fields" && strings.TrimSpace(action) == "delete" {
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc delete fields <projectPath> <fieldId> [objectId] now creates a MetadataService delete plan")
		}
		field := map[string]any{"id": args[0]}
		if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
			field["objectId"] = args[1]
		}
		return map[string]any{"fields": []any{field}}, operation, nil
	}
	if resource == "pagelayout" {
		return pageLayoutShortcutSpec(action, args)
	}
	body, _, err := shortcutBodySpec(action, resource, args)
	if err != nil {
		return nil, "", err
	}
	return body, operation, nil
}

func isRecordTypeDependencyAction(action string) bool {
	switch strings.TrimSpace(action) {
	case "saveDependency", "save-dependency", "assignPicklistValues", "assign-picklist-values":
		return true
	default:
		return false
	}
}

func pageLayoutShortcutSpec(action string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, "pagelayout")
	if strings.TrimSpace(action) == "assign" {
		operation = "assign"
	}
	if len(args) > 0 {
		if kind := normalizePageLayoutKind(args[0]); kind != "" {
			return pageLayoutKindShortcutSpec(action, kind, args[1:])
		}
	}
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" pagelayout")
		return body, operation, err
	}
	if len(args) > 1 && looksLikeJSONArg(args[1]) {
		body, err := parseObject(args[1], "cloudcc "+action+" pagelayout")
		if err != nil {
			return nil, "", err
		}
		if _, ok := body["objectId"]; !ok && strings.TrimSpace(args[0]) != "" {
			body["objectId"] = args[0]
		}
		return body, operation, nil
	}

	filtered, assignmentFlags, err := extractPageLayoutAssignmentFlags(args)
	if err != nil {
		return nil, "", err
	}
	switch strings.TrimSpace(action) {
	case "create":
		if len(filtered) < 2 || strings.TrimSpace(filtered[0]) == "" || strings.TrimSpace(filtered[1]) == "" {
			return nil, "", fmt.Errorf("cloudcc create pagelayout <projectPath> <object-id-apiName-or-prefix> <layoutName> [sourceLayoutId] [isCloneDynamic] [--assign] [--profile <profileId>]... [--record-type <recordTypeId>]... [--include-main-record-type]")
		}
		spec := map[string]any{
			"objectId":   strings.TrimSpace(filtered[0]),
			"layoutName": strings.TrimSpace(filtered[1]),
		}
		if len(filtered) > 2 && strings.TrimSpace(filtered[2]) != "" {
			spec["sourceLayoutId"] = strings.TrimSpace(filtered[2])
		}
		if len(filtered) > 3 && strings.TrimSpace(filtered[3]) != "" {
			spec["isCloneDynamic"] = strings.TrimSpace(filtered[3])
		}
		if len(filtered) > 4 {
			return nil, "", fmt.Errorf("cloudcc create pagelayout received too many positional arguments; use JSON for advanced layout specs")
		}
		if assignmentFlags.hasSelectors() && !assignmentFlags.enabled {
			return nil, "", fmt.Errorf("page-layout create assignment selectors require --assign")
		}
		if assignmentFlags.enabled {
			assignment := map[string]any{"enabled": true}
			if len(assignmentFlags.profiles) > 0 {
				assignment["profileIds"] = uniqueStrings(assignmentFlags.profiles)
			}
			if len(assignmentFlags.recordTypes) > 0 {
				assignment["recordTypeIds"] = uniqueStrings(assignmentFlags.recordTypes)
			}
			if assignmentFlags.includeMain {
				assignment["includeMainRecordType"] = true
			}
			spec["assignment"] = assignment
		}
		return spec, "create", nil
	case "assign":
		if len(filtered) < 2 || strings.TrimSpace(filtered[0]) == "" || strings.TrimSpace(filtered[1]) == "" {
			return nil, "", fmt.Errorf("cloudcc assign pagelayout <projectPath> <object-id-apiName-or-prefix> <layout-id-apiName-or-name> --profile <profileId>... [--record-type <recordTypeId>]... [--include-main-record-type]")
		}
		if len(assignmentFlags.profiles) == 0 {
			return nil, "", fmt.Errorf("cloudcc assign pagelayout requires at least one --profile <profileId>")
		}
		objectId := strings.TrimSpace(filtered[0])
		layoutId := strings.TrimSpace(filtered[1])
		profiles := uniqueStrings(assignmentFlags.profiles)
		recordTypes := uniqueStrings(assignmentFlags.recordTypes)
		assignments := make([]map[string]any, 0)
		for _, profile := range profiles {
			if len(recordTypes) == 0 || assignmentFlags.includeMain {
				assignments = append(assignments, map[string]any{
					"profileId": profile, "objectId": objectId, "layoutId": layoutId,
				})
			}
			for _, recordType := range recordTypes {
				assignments = append(assignments, map[string]any{
					"profileId": profile, "recordTypeId": recordType,
					"objectId": objectId, "layoutId": layoutId,
				})
			}
		}
		return map[string]any{
			"objectId":    objectId,
			"layoutId":    layoutId,
			"assignments": assignments,
		}, "assign", nil
	default:
		return shortcutBodySpec(action, "pagelayout", args)
	}
}

func pageLayoutKindShortcutSpec(action string, kind string, args []string) (map[string]any, string, error) {
	action = strings.TrimSpace(action)
	switch kind {
	case "mobile":
		if action != "update" && action != "save" {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout mobile only supports update/save in MetadataService plan shortcuts", action)
		}
		if len(args) < 2 {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout <projectPath> mobile <layoutId> <encodedLayoutJSON>", action)
		}
		body, err := parseObject(args[1], "cloudcc "+action+" pagelayout mobile")
		if err != nil {
			return nil, "", err
		}
		body["layoutId"] = strings.TrimSpace(args[0])
		body["layoutCapability"] = "mobile"
		body["type"] = "mobile"
		return body, "update", nil
	case "row":
		if action != "update" && action != "save" {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout row only supports update/save in MetadataService plan shortcuts", action)
		}
		if len(args) < 3 {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout <projectPath> row <layoutId> <requiredFieldIds> <optionalFieldIds>", action)
		}
		return map[string]any{
			"layoutCapability":       "row",
			"layoutId":               strings.TrimSpace(args[0]),
			"requiredFieldIds":       strings.TrimSpace(args[1]),
			"optionalFieldIds":       strings.TrimSpace(args[2]),
			"selectedFieldIds":       strings.TrimSpace(args[2]),
			"selectedrequiredFields": strings.TrimSpace(args[1]),
		}, "update", nil
	case "hover":
		if action != "update" && action != "save" {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout hover only supports update/save in MetadataService plan shortcuts", action)
		}
		if len(args) < 2 {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout <projectPath> hover <layoutId> <fieldIds> [miniRelationlistJSON]", action)
		}
		spec := map[string]any{
			"layoutCapability": "hover",
			"layoutId":         strings.TrimSpace(args[0]),
			"fieldIds":         strings.TrimSpace(args[1]),
			"selectedFieldIds": strings.TrimSpace(args[1]),
		}
		if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
			spec["miniRelationlistjson"] = strings.TrimSpace(args[2])
		}
		return spec, "update", nil
	case "dynamic", "dynamic-main-condition", "dynamic-second-condition", "dynamic-action":
		if len(args) == 0 {
			return nil, "", fmt.Errorf("cloudcc %s pagelayout %s requires an id or encoded JSON body", action, kind)
		}
		spec := map[string]any{"layoutCapability": kind}
		if looksLikeJSONArg(args[0]) {
			body, err := dynamiclayout.ParseBody(args[0], "cloudcc "+action+" pagelayout "+kind)
			if err != nil {
				return nil, "", err
			}
			for key, value := range body {
				spec[key] = value
			}
		} else if len(args) > 1 && looksLikeJSONArg(args[1]) {
			body, err := dynamiclayout.ParseBody(args[1], "cloudcc "+action+" pagelayout "+kind)
			if err != nil {
				return nil, "", err
			}
			for key, value := range body {
				spec[key] = value
			}
			if kind == "dynamic" {
				spec["layoutId"] = strings.TrimSpace(args[0])
			}
		} else {
			spec["id"] = strings.TrimSpace(args[0])
		}
		if action == "create" || action == "add" {
			if kind == "dynamic-main-condition" {
				if err := dynamiclayout.Condition(spec, "mainCondition", 1); err != nil {
					return nil, "", err
				}
			}
			if kind == "dynamic" {
				rules, err := dynamiclayout.Rows(spec, "dynamicLayouts")
				if err != nil {
					return nil, "", err
				}
				if len(rules) == 0 {
					rules = []map[string]any{spec}
				}
				for _, rule := range rules {
					rows, err := dynamiclayout.MainConditions(rule)
					if err != nil {
						return nil, "", err
					}
					for _, key := range []string{"mainCondition", "fieldId", "operator", "value"} {
						delete(rule, key)
					}
					rule["mainConditions"] = rows
				}
			}
		}
		switch action {
		case "enable", "activate":
			spec["isActive"] = true
		case "disable", "deactivate":
			spec["isActive"] = false
		}
		return spec, shortcutOperation(action, "pagelayout"), nil
	default:
		return nil, "", fmt.Errorf("unsupported pagelayout kind: %s", kind)
	}
}

type pageLayoutAssignmentFlags struct {
	enabled     bool
	includeMain bool
	profiles    []string
	recordTypes []string
}

func (flags pageLayoutAssignmentFlags) hasSelectors() bool {
	return flags.includeMain || len(flags.profiles) > 0 || len(flags.recordTypes) > 0
}

func extractPageLayoutAssignmentFlags(args []string) ([]string, pageLayoutAssignmentFlags, error) {
	filtered := make([]string, 0, len(args))
	flags := pageLayoutAssignmentFlags{}
	for i := 0; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		switch {
		case arg == "--assign":
			flags.enabled = true
		case arg == "--include-main-record-type":
			flags.includeMain = true
		case arg == "--profile" || arg == "--profile-id" || arg == "--profileId":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" {
				return nil, pageLayoutAssignmentFlags{}, fmt.Errorf("%s requires a profile id", arg)
			}
			i++
			flags.profiles = append(flags.profiles, strings.TrimSpace(args[i]))
		case strings.HasPrefix(arg, "--profile="):
			flags.profiles = append(flags.profiles, strings.TrimSpace(strings.TrimPrefix(arg, "--profile=")))
		case strings.HasPrefix(arg, "--profile-id="):
			flags.profiles = append(flags.profiles, strings.TrimSpace(strings.TrimPrefix(arg, "--profile-id=")))
		case strings.HasPrefix(arg, "--profileId="):
			flags.profiles = append(flags.profiles, strings.TrimSpace(strings.TrimPrefix(arg, "--profileId=")))
		case arg == "--record-type" || arg == "--recordtype" || arg == "--recordTypeId":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" {
				return nil, pageLayoutAssignmentFlags{}, fmt.Errorf("%s requires a record type id", arg)
			}
			i++
			flags.recordTypes = append(flags.recordTypes, strings.TrimSpace(args[i]))
		case strings.HasPrefix(arg, "--record-type="):
			flags.recordTypes = append(flags.recordTypes, strings.TrimSpace(strings.TrimPrefix(arg, "--record-type=")))
		case strings.HasPrefix(arg, "--recordtype="):
			flags.recordTypes = append(flags.recordTypes, strings.TrimSpace(strings.TrimPrefix(arg, "--recordtype=")))
		case strings.HasPrefix(arg, "--recordTypeId="):
			flags.recordTypes = append(flags.recordTypes, strings.TrimSpace(strings.TrimPrefix(arg, "--recordTypeId=")))
		default:
			filtered = append(filtered, args[i])
		}
	}
	for _, profile := range flags.profiles {
		if strings.TrimSpace(profile) == "" {
			return nil, pageLayoutAssignmentFlags{}, fmt.Errorf("--profile requires a non-empty profile id")
		}
	}
	for _, recordType := range flags.recordTypes {
		if strings.TrimSpace(recordType) == "" {
			return nil, pageLayoutAssignmentFlags{}, fmt.Errorf("--record-type requires a non-empty record type id")
		}
	}
	return filtered, flags, nil
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func objectShortcutSpec(action string, args []string) map[string]any {
	switch strings.TrimSpace(action) {
	case "create":
		label := firstShortcutArg(args, 0)
		apiName := firstShortcutArg(args, 1)
		description := firstShortcutArg(args, 2)
		if len(args) == 2 {
			apiName = ""
			description = args[1]
		}
		spec := map[string]any{
			"label": label,
		}
		if apiName != "" {
			spec["apiName"] = apiName
			spec["name"] = apiName
			spec["schemetableName"] = apiName
		}
		if description != "" {
			spec["description"] = description
			spec["remark"] = description
		}
		normalizeObjectShortcutSpec(spec)
		return spec
	case "delete", "purge":
		return map[string]any{"id": firstShortcutArg(args, 0)}
	default:
		if len(args) > 0 && looksLikeJSONArg(args[0]) {
			if body, err := parseObject(args[0], "cloudcc "+action+" object"); err == nil {
				return body
			}
		}
		return map[string]any{"id": firstShortcutArg(args, 0)}
	}
}

func normalizeObjectShortcutSpec(spec map[string]any) {
	if spec == nil {
		return
	}
	apiName := firstShortcutValue(spec, "apiName", "name", "schemetableName")
	if apiName != "" {
		normalized := normalizeObjectAPIName(apiName, spec)
		spec["apiName"] = normalized
		spec["name"] = normalized
		spec["schemetableName"] = normalized
	}
	label := firstShortcutValue(spec, "label", "displayName")
	description := firstShortcutValue(spec, "description", "remark")
	if label != "" && (description == "" || !containsCJK(description)) {
		description = "用于管理" + label + "业务数据。"
		spec["description"] = description
		spec["remark"] = description
	}
}

func normalizeObjectAPIName(apiName string, spec map[string]any) string {
	apiName = strings.TrimSpace(apiName)
	if apiName == "" || shortcutBool(spec, "preserveApiPrefix", "keepApiPrefix") ||
		firstShortcutValue(spec, "apiPrefix", "namespacePrefix", "packagePrefix") != "" {
		return apiName
	}
	for _, prefix := range implicitObjectAPIPrefixes(spec) {
		prefix = strings.Trim(strings.ToLower(prefix), "_")
		if prefix == "" {
			continue
		}
		lowerAPIName := strings.ToLower(apiName)
		if strings.HasPrefix(lowerAPIName, prefix+"_") && len(apiName) > len(prefix)+1 {
			return strings.TrimSpace(apiName[len(prefix)+1:])
		}
	}
	return apiName
}

func implicitObjectAPIPrefixes(spec map[string]any) []string {
	prefixes := []string{"sun"}
	for _, key := range []string{"implicitApiPrefix", "customerPrefix", "projectPrefix", "tenantPrefix"} {
		value := firstShortcutValue(spec, key)
		if value != "" {
			prefixes = append(prefixes, value)
		}
	}
	return prefixes
}

func extractObjectCreateAccessableFlag(args []string) ([]string, string, error) {
	filtered := make([]string, 0, len(args))
	accessable := ""
	for i := 0; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		switch {
		case arg == "--accessable":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("cloudcc create object --accessable requires one of 0, 1, or 2")
			}
			i++
			value, err := normalizeObjectCreateAccessable(args[i])
			if err != nil {
				return nil, "", err
			}
			accessable = value
		case strings.HasPrefix(arg, "--accessable="):
			value, err := normalizeObjectCreateAccessable(strings.TrimPrefix(arg, "--accessable="))
			if err != nil {
				return nil, "", err
			}
			accessable = value
		default:
			filtered = append(filtered, args[i])
		}
	}
	return filtered, accessable, nil
}

func normalizeObjectCreateAccessable(value string) (string, error) {
	value = strings.TrimSpace(value)
	switch value {
	case "0", "1", "2":
		return value, nil
	default:
		return "", fmt.Errorf("cloudcc create object --accessable only supports 0 (private), 1 (public read), or 2 (public read/write)")
	}
}

func firstShortcutValue(spec map[string]any, keys ...string) string {
	for _, key := range keys {
		value := strings.TrimSpace(fmt.Sprint(spec[key]))
		if value != "" && value != "<nil>" {
			return value
		}
	}
	return ""
}

func shortcutBool(spec map[string]any, keys ...string) bool {
	for _, key := range keys {
		switch value := spec[key].(type) {
		case bool:
			if value {
				return true
			}
		case string:
			switch strings.ToLower(strings.TrimSpace(value)) {
			case "true", "1", "yes", "y":
				return true
			}
		}
	}
	return false
}

func containsCJK(value string) bool {
	for _, r := range value {
		if (r >= '\u4e00' && r <= '\u9fff') || (r >= '\u3400' && r <= '\u4dbf') {
			return true
		}
	}
	return false
}

func validationRuleShortcutSpec(action string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, "validationRule")
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" validationRule")
		return body, operation, err
	}
	switch strings.TrimSpace(action) {
	case "create":
		if len(args) < 4 {
			return nil, "", fmt.Errorf("cloudcc create validationRule <projectPath> <objectPrefix> <ruleName> <ruleContent> <errorMessage> now creates a MetadataService plan")
		}
		rule := map[string]any{
			"objectId":     args[0],
			"objectPrefix": args[0],
			"name":         args[1],
			"apiName":      args[1],
			"formula":      args[2],
			"errorMessage": args[3],
			"active":       false,
		}
		return map[string]any{"validationRules": []any{rule}}, operation, nil
	case "delete":
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc delete validationRule <projectPath> <ruleId> now creates a MetadataService delete plan")
		}
		return map[string]any{"validationRules": []any{map[string]any{"id": args[0]}}}, operation, nil
	default:
		return shortcutBodySpec(action, "validationRule", args)
	}
}

func fiscalYearShortcutSpec(action string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, "fiscalYear")
	normalizedAction := strings.TrimSpace(action)
	switch normalizedAction {
	case "createQuarter", "create-quarter", "createFiscalQuarter", "create-fiscal-quarter",
		"saveFiscalQuarter", "save-fiscal-quarter":
		operation = "saveFiscalQuarter"
	case "updateQuarter", "update-quarter", "updateFiscalQuarter", "update-fiscal-quarter":
		operation = "updateFiscalQuarter"
	case "deleteQuarter", "delete-quarter", "deleteFiscalQuarter", "delete-fiscal-quarter",
		"delFiscalQuarter", "del-fiscal-quarter":
		operation = "delete-quarter"
	}
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" fiscalYear")
		return body, operation, err
	}
	switch normalizedAction {
	case "create":
		if len(args) < 3 {
			return nil, "", fmt.Errorf("cloudcc create fiscalYear <projectPath> <year-name> <startDate> <endDate> [description] now creates a MetadataService plan")
		}
		body := map[string]any{
			"name":      args[0],
			"startDate": args[1],
			"endDate":   args[2],
		}
		if len(args) > 3 && strings.TrimSpace(args[3]) != "" {
			body["description"] = args[3]
		}
		return body, operation, nil
	case "createQuarter", "create-quarter", "createFiscalQuarter", "create-fiscal-quarter",
		"saveFiscalQuarter", "save-fiscal-quarter", "updateQuarter", "update-quarter",
		"updateFiscalQuarter", "update-fiscal-quarter":
		if len(args) < 4 {
			return nil, "", fmt.Errorf("cloudcc %s fiscalYear <projectPath> <fiscal-year-id> <quarter-name> <startDate> <endDate> [description] [quarter-id] now creates a MetadataService quarter plan", action)
		}
		body := map[string]any{
			"fiscalYearId": args[0],
			"name":         args[1],
			"startDate":    args[2],
			"endDate":      args[3],
		}
		if len(args) > 4 && strings.TrimSpace(args[4]) != "" {
			body["description"] = args[4]
		}
		if len(args) > 5 && strings.TrimSpace(args[5]) != "" {
			body["id"] = strings.TrimSpace(args[5])
		}
		return body, operation, nil
	case "delete":
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc delete fiscalYear <projectPath> <fiscal-year-id> now creates a MetadataService delete plan")
		}
		return map[string]any{"id": strings.TrimSpace(args[0])}, operation, nil
	case "deleteQuarter", "delete-quarter", "deleteFiscalQuarter", "delete-fiscal-quarter",
		"delFiscalQuarter", "del-fiscal-quarter":
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc %s fiscalYear <projectPath> <quarter-id> now creates a MetadataService quarter delete plan", action)
		}
		return map[string]any{"quarterId": strings.TrimSpace(args[0])}, operation, nil
	default:
		return shortcutBodySpec(action, "fiscalYear", args)
	}
}

func areaShortcutSpec(action string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, "area")
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" area")
		return body, operation, err
	}
	switch strings.TrimSpace(action) {
	case "create":
		if len(args) < 1 {
			return nil, "", fmt.Errorf("cloudcc create area <projectPath> <name> [parentAreaId] [areaId] now creates a MetadataService plan")
		}
		body := map[string]any{"name": args[0]}
		if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
			body["parentId"] = strings.TrimSpace(args[1])
		}
		if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
			body["areaId"] = strings.TrimSpace(args[2])
		}
		return body, operation, nil
	case "delete":
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc delete area <projectPath> <area-id> now creates a MetadataService delete plan")
		}
		return map[string]any{"areaId": strings.TrimSpace(args[0])}, operation, nil
	default:
		return shortcutBodySpec(action, "area", args)
	}
}

func currencyShortcutSpec(action string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, "currency")
	normalizedAction := strings.TrimSpace(action)
	switch normalizedAction {
	case "updateRate", "update-rate", "updateRates", "update-rates":
		operation = "update-rates"
	case "createDatedRate", "create-dated-rate":
		operation = "create-dated-rate"
	case "updateDatedRate", "update-dated-rate":
		operation = "update-dated-rate"
	case "deleteDatedRate", "delete-dated-rate":
		operation = "delete-dated-rate"
	case "enableAdvanced", "enable-advanced":
		operation = "enable-advanced"
	case "disableAdvanced", "disable-advanced":
		operation = "disable-advanced"
	case "changeCorporate", "change-corporate":
		operation = "change-corporate"
	}
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" currency")
		return body, operation, err
	}
	switch normalizedAction {
	case "create":
		if len(args) < 3 {
			return nil, "", fmt.Errorf("cloudcc create currency <projectPath> <currencyCode> <rate> <decimalDigits> now creates a MetadataService plan")
		}
		return map[string]any{
			"currencyCode":  strings.TrimSpace(args[0]),
			"rate":          strings.TrimSpace(args[1]),
			"decimalDigits": strings.TrimSpace(args[2]),
		}, operation, nil
	case "update", "modify", "editSave", "save":
		if len(args) < 2 {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <currencyCode-or-id> <decimalDigits> now creates a MetadataService plan", action)
		}
		return map[string]any{
			"currencyCode":  strings.TrimSpace(args[0]),
			"decimalDigits": strings.TrimSpace(args[1]),
		}, operation, nil
	case "activate", "enable", "deactivate", "disable":
		if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <currencyCode-or-id> [fallbackCorporateCurrencyCode] now creates a MetadataService plan", action)
		}
		body := map[string]any{"currencyCode": strings.TrimSpace(args[0])}
		if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
			body["fallbackCurrencyCode"] = strings.TrimSpace(args[1])
		}
		return body, operation, nil
	case "updateRate", "update-rate", "updateRates", "update-rates":
		if len(args) < 2 {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <currencyCode-or-id> <rate> now creates a MetadataService plan", action)
		}
		return map[string]any{
			"currencyCode": strings.TrimSpace(args[0]),
			"rate":         strings.TrimSpace(args[1]),
		}, operation, nil
	case "createDatedRate", "create-dated-rate":
		if len(args) < 3 {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <beginDate> <currencyCode> <rate> now creates a MetadataService dated-rate plan", action)
		}
		return map[string]any{
			"beginDate": strings.TrimSpace(args[0]),
			"rates": []map[string]any{{
				"currencyCode": strings.TrimSpace(args[1]),
				"rate":         strings.TrimSpace(args[2]),
			}},
		}, operation, nil
	case "updateDatedRate", "update-dated-rate":
		if len(args) < 2 {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <dated-rate-id> <rate> now creates a MetadataService dated-rate plan", action)
		}
		return map[string]any{
			"id":   strings.TrimSpace(args[0]),
			"rate": strings.TrimSpace(args[1]),
		}, operation, nil
	case "deleteDatedRate", "delete-dated-rate":
		if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <dated-rate-id> now creates a MetadataService dated-rate delete plan", action)
		}
		return map[string]any{"id": strings.TrimSpace(args[0])}, operation, nil
	case "enableAdvanced", "enable-advanced":
		return map[string]any{"enableAdvanceCurrency": "1"}, operation, nil
	case "disableAdvanced", "disable-advanced":
		return map[string]any{"enableAdvanceCurrency": "0"}, operation, nil
	case "changeCorporate", "change-corporate":
		if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc %s currency <projectPath> <newCurrencyCode> requires rebased rates in JSON for apply-safe plans", action)
		}
		return map[string]any{"currencyCode": strings.TrimSpace(args[0])}, operation, nil
	default:
		return shortcutBodySpec(action, "currency", args)
	}
}

func isWorkflowActionDomain(domain string) bool {
	switch strings.TrimSpace(domain) {
	case "workflow-tasks", "workflow-email-alerts", "workflow-field-updates":
		return true
	default:
		return false
	}
}

func handleWorkflowActionReadShortcut(action string, resource string, domain string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	base := "/metadata/v1/" + domain
	switch action {
	case "capabilities":
		if len(args) != 0 {
			return fmt.Errorf("cloudcc capabilities %s <projectPath>", resource)
		}
		return c.getJSON(stdout, base+"/capabilities")
	case "candidates":
		if len(args) > 1 {
			return fmt.Errorf("cloudcc candidates %s <projectPath> [object-selector]", resource)
		}
		path := base + "/candidates"
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			path += "?object=" + url.QueryEscape(strings.TrimSpace(args[0]))
		}
		return c.getJSON(stdout, path)
	case "impact":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc impact %s <projectPath> <id-or-apiName>", resource)
		}
		return c.getJSON(stdout, base+"/"+url.PathEscape(strings.TrimSpace(args[0]))+"/references")
	case "detail", "editInfo", "validDelete":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s %s <projectPath> <id-or-apiName>", action, resource)
		}
		return c.getJSON(stdout, base+"/"+url.PathEscape(strings.TrimSpace(args[0])))
	default:
		if len(args) > 1 {
			return fmt.Errorf("cloudcc %s %s <projectPath> [filter]", action, resource)
		}
		path := base
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			path += "?filter=" + url.QueryEscape(strings.TrimSpace(args[0]))
		}
		return c.getJSON(stdout, path)
	}
}

func handleWorkflowReadShortcut(action string, projectPath string, args []string, stdout io.Writer, cwd string) error {
	action = strings.TrimSpace(action)
	c, _, err := newClient([]string{projectPath}, cwd)
	if err != nil {
		return err
	}
	if action == "detail" || action == "editInfo" || action == "validDelete" {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return fmt.Errorf("cloudcc %s workflow <projectPath> <workflow-id>", action)
		}
		return c.getJSON(stdout, "/metadata/v1/workflows/"+url.PathEscape(strings.TrimSpace(args[0])))
	}
	if len(args) > 1 {
		return fmt.Errorf("cloudcc %s workflow <projectPath> [object-id-or-filter]", action)
	}
	path := "/metadata/v1/workflows"
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
		values := url.Values{}
		values.Set("filter", strings.TrimSpace(args[0]))
		path += "?" + values.Encode()
	}
	return c.getJSON(stdout, path)
}

func workflowShortcutSpec(action string, args []string) (map[string]any, string, error) {
	operation := shortcutOperation(action, "workflow")
	workflowOperations := map[string]string{
		"bindAction": "bind-existing-action", "bind-action": "bind-existing-action",
		"createAction": "create-and-bind-action", "create-action": "create-and-bind-action",
		"unbindAction": "unbind-action", "unbind-action": "unbind-action",
		"createTimeTrigger": "create-time-trigger", "updateTimeTrigger": "update-time-trigger", "deleteTimeTrigger": "delete-time-trigger",
		"createRecurringTrigger": "create-recurring-trigger", "updateRecurringTrigger": "update-recurring-trigger", "deleteRecurringTrigger": "delete-recurring-trigger",
	}
	if mapped, ok := workflowOperations[strings.TrimSpace(action)]; ok {
		if len(args) != 1 || !looksLikeJSONArg(args[0]) {
			return nil, "", fmt.Errorf("cloudcc %s workflow <projectPath> <@spec.json>", action)
		}
		body, err := parseObject(args[0], "cloudcc "+action+" workflow")
		return body, mapped, err
	}
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" workflow")
		return body, operation, err
	}
	switch strings.TrimSpace(action) {
	case "create":
		if len(args) < 3 {
			return nil, "", fmt.Errorf("cloudcc create workflow <projectPath> <targetObjectId> <name> <encodedOptionsJson> now creates a MetadataService plan")
		}
		options, err := parseObject(args[2], "cloudcc create workflow")
		if err != nil {
			return nil, "", err
		}
		options["targetobjectid"] = strings.TrimSpace(args[0])
		options["targetObjectId"] = strings.TrimSpace(args[0])
		options["name"] = strings.TrimSpace(args[1])
		return options, operation, nil
	case "update", "modify", "editSave", "save":
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc %s workflow <projectPath> <workflowId|encodedWorkflowJson> [encodedOptionsJson] now creates a MetadataService plan", action)
		}
		if len(args) > 1 && looksLikeJSONArg(args[1]) {
			body, err := parseObject(args[1], "cloudcc "+action+" workflow")
			if err != nil {
				return nil, "", err
			}
			if firstShortcutValue(body, "id", "workflowId", "objid") == "" {
				body["id"] = strings.TrimSpace(args[0])
			}
			return body, operation, nil
		}
		return map[string]any{"id": strings.TrimSpace(args[0])}, operation, nil
	case "delete", "remove", "enable", "disable", "activate", "deactivate":
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc %s workflow <projectPath> <workflowId> now creates a MetadataService plan", action)
		}
		return map[string]any{"id": strings.TrimSpace(args[0])}, operation, nil
	default:
		return shortcutBodySpec(action, "workflow", args)
	}
}

func shortcutBodySpec(action string, resource string, args []string) (map[string]any, string, error) {
	if len(args) > 0 && looksLikeJSONArg(args[0]) {
		body, err := parseObject(args[0], "cloudcc "+action+" "+resource)
		return body, shortcutOperation(action, resource), err
	}
	if len(args) > 1 && looksLikeJSONArg(args[1]) {
		body, err := parseObject(args[1], "cloudcc "+action+" "+resource)
		if err != nil {
			return nil, "", err
		}
		if _, ok := body["id"]; !ok && strings.TrimSpace(args[0]) != "" {
			body["id"] = args[0]
		}
		return body, shortcutOperation(action, resource), nil
	}
	if strings.TrimSpace(action) == "delete" {
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			return nil, "", fmt.Errorf("cloudcc delete %s <projectPath> <id> now creates a MetadataService delete plan", resource)
		}
		body := map[string]any{"id": args[0]}
		if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
			body["objectId"] = args[1]
		}
		if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
			body["replaceId"] = args[2]
		}
		return body, shortcutOperation(action, resource), nil
	}
	return nil, "", fmt.Errorf("cloudcc %s %s legacy setup-svc shortcut is closed; provide a MetadataService spec JSON or use cloudcc plan msapi <projectPath> %s @spec.json", action, resource, lowCodeShortcutDomains[resource])
}

func shortcutOperation(action string, resource string) string {
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "market-seas" {
		switch strings.TrimSpace(action) {
		case "configureLimits", "configure-limits":
			return "configure-limits"
		case "upsertLimit", "upsert-limit":
			return "upsert-limit"
		case "deleteLimit", "delete-limit":
			return "delete-limit"
		case "setSwitch", "set-switch":
			return "set-switch"
		case "update", "save", "modify", "editSave":
			return "update"
		case "assign":
			return "assign"
		case "delete", "remove":
			return "delete"
		case "create":
			return "create"
		}
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "email-templates" {
		folder := strings.TrimSpace(resource) == "emailTemplateFolder"
		switch strings.TrimSpace(action) {
		case "create":
			if folder {
				return "create-folder"
			}
			return "create"
		case "update", "save":
			if folder {
				return "update-folder"
			}
			return "update"
		case "assign":
			return "assign-folder-access"
		case "delete":
			if folder {
				return "delete-folder"
			}
			return "delete"
		}
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "queues" {
		switch strings.TrimSpace(action) {
		case "update", "modify", "editSave", "save":
			return "update"
		case "assign":
			return "assign"
		}
	}
	if lowCodeShortcutDomains[strings.TrimSpace(resource)] == "public-groups" {
		switch strings.TrimSpace(action) {
		case "update", "modify", "editSave", "save":
			return "update"
		case "assign":
			return "assign"
		}
	}
	if resource == "role" {
		switch strings.TrimSpace(action) {
		case "update", "modify", "editSave", "save":
			return "update"
		case "assign":
			return "assign"
		case "move":
			return "move"
		}
	}
	if resource == "object" && strings.TrimSpace(action) == "purge" {
		return "physical-purge"
	}
	if resource == "object" &&
		(strings.TrimSpace(action) == "update" || strings.TrimSpace(action) == "modify" || strings.TrimSpace(action) == "editSave") {
		return "update"
	}
	if resource == "view" && (strings.TrimSpace(action) == "update" || strings.TrimSpace(action) == "editSave" || strings.TrimSpace(action) == "modify") {
		return "update"
	}
	if resource == "view" && strings.TrimSpace(action) == "copy" {
		return "copy"
	}
	if isApiRegistrarShortcutResource(resource) &&
		(strings.TrimSpace(action) == "update" || strings.TrimSpace(action) == "modify" || strings.TrimSpace(action) == "save") {
		return "update"
	}
	if resource == "validationRule" &&
		(strings.TrimSpace(action) == "update" || strings.TrimSpace(action) == "modify" || strings.TrimSpace(action) == "editSave" || strings.TrimSpace(action) == "save") {
		return "update"
	}
	if resource == "customSetting" &&
		(strings.TrimSpace(action) == "update" || strings.TrimSpace(action) == "modify" || strings.TrimSpace(action) == "editSave" || strings.TrimSpace(action) == "save") {
		return "update"
	}
	switch strings.TrimSpace(action) {
	case "create", "register":
		return "create"
	case "enable", "activate":
		return "activate"
	case "disable", "deactivate":
		return "deactivate"
	case "delete", "remove":
		return "delete"
	default:
		return "upsert"
	}
}

func expandEmailTemplateContent(spec map[string]any, specArg string) error {
	body, ok := spec["body"].(map[string]any)
	if !ok {
		return nil
	}
	fileValue, hasFile := body["contentFile"].(string)
	_, hasContent := body["content"]
	if !hasFile {
		return nil
	}
	if hasContent {
		return fmt.Errorf("emailTemplate body.content and body.contentFile are mutually exclusive")
	}
	fileValue = strings.TrimSpace(fileValue)
	if fileValue == "" {
		return fmt.Errorf("emailTemplate body.contentFile must not be empty")
	}
	base := ""
	if strings.HasPrefix(strings.TrimSpace(specArg), "@") {
		base = filepath.Dir(strings.TrimPrefix(strings.TrimSpace(specArg), "@"))
	}
	if !filepath.IsAbs(fileValue) && base != "" {
		fileValue = filepath.Join(base, fileValue)
	}
	b, err := os.ReadFile(fileValue)
	if err != nil {
		return fmt.Errorf("read emailTemplate contentFile: %w", err)
	}
	if len(b) > 1024*1024 {
		return fmt.Errorf("emailTemplate contentFile exceeds the 1 MiB CLI safety limit")
	}
	if !utf8.Valid(b) {
		return fmt.Errorf("emailTemplate contentFile must be valid UTF-8")
	}
	body["content"] = string(b)
	delete(body, "contentFile")
	return nil
}

func isApiRegistrarShortcutResource(resource string) bool {
	return lowCodeShortcutDomains[strings.TrimSpace(resource)] == "api-registrars"
}

func looksLikeJSONArg(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, "@") || strings.HasPrefix(value, "{") || strings.Contains(value, "%7B") || strings.Contains(value, "%7b")
}

func firstShortcutArg(args []string, index int) string {
	if index < 0 || index >= len(args) {
		return ""
	}
	return strings.TrimSpace(args[index])
}
