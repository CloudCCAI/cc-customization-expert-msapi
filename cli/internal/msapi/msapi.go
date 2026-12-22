package msapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloudcc-customization-expert-go/internal/config"
	"cloudcc-customization-expert-go/internal/console"
	"cloudcc-customization-expert-go/internal/expressionsyntax"
	"cloudcc-customization-expert-go/internal/horizontal"
	"cloudcc-customization-expert-go/internal/jsonx"
)

const defaultServiceURL = "http://127.0.0.1:8087"

var metadataServicePromptReader io.Reader = os.Stdin
var metadataServicePromptWriter io.Writer = console.Stderr()

type client struct {
	baseURL          string
	setupServiceURL  string
	setupBinding     string
	apiServiceURL    string
	token            string
	cloudccUserToken string
	projectPath      string
	platformMode     string
	horizontalAuth   bool
	language         string
	expressionSyntax expressionsyntax.Syntax
	http             *http.Client
}

// Handle exposes the agent-facing MetadataService API through the normal
// CloudCC CLI shape: cloudcc <action> msapi ... or cloudcc <action> metadata ...
// The legacy setup/UI API commands remain available; this module is the
// explicit plan/apply/rollback path for metadata changes that need a ledger.
func Handle(action string, resource string, args []string, stdout io.Writer, cwd string) error {
	if err := rejectHorizontalRestrictedBeforeClient(action, args, cwd); err != nil {
		return err
	}
	c, remaining, err := newClient(args, cwd)
	if err != nil {
		return err
	}
	switch action {
	case "capabilities", "capability":
		return c.getJSON(stdout, "/metadata/v1/capabilities")
	case "scan":
		return c.scan(stdout, remaining)
	case "resolve", "references":
		body, err := readObjectArg(remaining, 0, "cloudcc resolve "+resource+" <encodedReferencesJson>")
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/references:resolve", body)
	case "normalize", "validate", "plan":
		body, err := planRequest(resource, action, remaining)
		if err != nil {
			return err
		}
		if err := validateFieldCreatePlan(body); err != nil {
			return err
		}
		if err := validateActivitySharedFieldPlan(body); err != nil {
			return err
		}
		if normalizeDomain(stringValue(body["domain"])) == "fields" && strings.EqualFold(stringValue(body["operation"]), "upsert-activity-shared") {
			if err := c.requireActivitySharedFields(); err != nil {
				return err
			}
		}
		if normalizeDomain(stringValue(body["domain"])) == "fields" &&
			(strings.EqualFold(stringValue(body["operation"]), "recompile-rollup") ||
				strings.EqualFold(stringValue(body["mode"]), "recompile-rollup")) {
			if err := c.requireRollupRecompile(); err != nil {
				return err
			}
		}
		if err := validateFormulaFieldPlan(body); err != nil {
			return err
		}
		if normalizeDomain(stringValue(body["domain"])) == "fields" &&
			(strings.EqualFold(stringValue(body["operation"]), "patch-special-options") ||
				strings.EqualFold(stringValue(body["mode"]), "patch-special-options")) {
			if err := c.requireSpecialFieldOptions("patch-special-options"); err != nil {
				return err
			}
		}
		if expressionsyntax.RequiresPlanBody(body) {
			c.expressionSyntax, err = c.resolveExpressionSyntax()
			if err != nil {
				return err
			}
		}
		var formulaValidation *validationRuleFormulaResult
		if action != "normalize" {
			formulaValidation, err = c.validateValidationRuleRequest(body)
			if err != nil {
				return err
			}
		}
		path := "/metadata/v1/plans"
		if action == "normalize" {
			path = "/metadata/v1/intents:normalize"
		} else if action == "validate" {
			path = "/metadata/v1/intents:validate"
		}
		if action == "validate" && formulaValidation != nil {
			metadataValidation, err := c.requestJSONMap(http.MethodPost, path, body)
			if err != nil {
				return err
			}
			result := map[string]any{
				"valid":              formulaValidation.Valid && validationResultValid(metadataValidation),
				"formulaValidation":  formulaValidation,
				"metadataValidation": metadataValidation,
			}
			return writeValidationResult(stdout, result)
		}
		if action == "normalize" || action == "validate" {
			result, err := c.requestJSONMap(http.MethodPost, path, body)
			if err != nil {
				return err
			}
			return writeValidationResult(stdout, result)
		}
		return c.writeJSON(stdout, http.MethodPost, path, body)
	case "apply":
		if len(remaining) > 0 && isSetupSvcLiveReplayPacketMode(remaining[0]) {
			return c.applySetupSvcLiveReplayPacket(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayWorkspaceMode(remaining[0]) {
			return c.applySetupSvcLiveReplayWorkspace(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayCaptureSourceWorkspaceMode(remaining[0]) {
			return c.applySetupSvcLiveReplayCaptureSourceWorkspace(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayNormalizedDiffMode(remaining[0]) {
			return c.applySetupSvcLiveReplayNormalizedDiff(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayManifestSyncMode(remaining[0]) {
			return c.applySetupSvcLiveReplayManifestSync(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayEvidenceBundleMode(remaining[0]) {
			return c.applySetupSvcLiveReplayEvidenceBundle(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayEvidenceImportMode(remaining[0]) {
			return c.applySetupSvcLiveReplayEvidenceImport(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayQueryReadbackCaptureMode(remaining[0]) {
			return c.applySetupSvcLiveReplayQueryReadbackCapture(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayMetadataServiceQueryScanCaptureMode(remaining[0]) {
			return c.applySetupSvcLiveReplayMetadataServiceQueryScanCapture(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayMetadataServiceApplyCaptureMode(remaining[0]) {
			return c.applySetupSvcLiveReplayMetadataServiceApplyCapture(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplaySnapshotFromChangesMode(remaining[0]) {
			return c.applySetupSvcLiveReplaySnapshotFromChanges(stdout, remaining[1:])
		}
		if len(remaining) > 0 && isSetupSvcLiveReplayMatrixPromotionMode(remaining[0]) {
			return c.applySetupSvcLiveReplayMatrixPromotion(stdout, remaining[1:])
		}
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc apply %s <planId> [encodedApplyRequest]", resource)
		}
		if err := c.ensureHorizontalPlanAllowed(remaining[0]); err != nil {
			return err
		}
		body := map[string]any{}
		if len(remaining) > 1 && strings.TrimSpace(remaining[1]) != "" {
			body, err = parseObject(remaining[1], "cloudcc apply "+resource)
			if err != nil {
				return err
			}
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/plans/"+url.PathEscape(remaining[0])+":apply", body)
	case "operation", "get":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc operation %s <operationId>", resource)
		}
		return c.getJSON(stdout, "/metadata/v1/operations/"+url.PathEscape(remaining[0]))
	case "changes":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc changes %s <operationId>", resource)
		}
		return c.getJSON(stdout, "/metadata/v1/operations/"+url.PathEscape(remaining[0])+"/changes")
	case "rollback-plan":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc rollback-plan %s <operationId>", resource)
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/operations/"+url.PathEscape(remaining[0])+":rollback-plan", map[string]any{})
	case "rollback":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc rollback %s <operationId>", resource)
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/operations/"+url.PathEscape(remaining[0])+":rollback", map[string]any{})
	case "mutate":
		body, err := mutationRequest(resource, remaining)
		if err != nil {
			return err
		}
		if expressionsyntax.RequiresPlanBody(body) {
			c.expressionSyntax, err = c.resolveExpressionSyntax()
			if err != nil {
				return err
			}
		}
		domain, _ := body["domain"].(string)
		delete(body, "domain")
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/"+url.PathEscape(domain)+":mutate", body)
	case "draft-create":
		body, err := draftCreateRequest(remaining)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/drafts", body)
	case "draft-update":
		if len(remaining) < 2 {
			return fmt.Errorf("cloudcc draft-update %s <draftId> <encodedPatchJson>", resource)
		}
		body, err := parseObject(remaining[1], "cloudcc draft-update "+resource)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPatch, "/metadata/v1/drafts/"+url.PathEscape(remaining[0]), body)
	case "draft-validate", "draft-plan":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc %s %s <draftId>", action, resource)
		}
		suffix := ":validate"
		if action == "draft-plan" {
			suffix = ":plan"
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/drafts/"+url.PathEscape(remaining[0])+suffix, map[string]any{})
	case "draft-delete":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc draft-delete %s <draftId>", resource)
		}
		return c.writeJSON(stdout, http.MethodDelete, "/metadata/v1/drafts/"+url.PathEscape(remaining[0]), nil)
	default:
		return fmt.Errorf("unsupported MetadataService command: cloudcc %s %s", action, resource)
	}
}

var supportedFormulaResultTypes = map[string]bool{
	"S": true, "c": true, "D": true, "F": true,
	"N": true, "P": true, "U": true, "L": true,
}

var fieldCreateServerOwnedKeys = map[string]string{
	"datafieldref":       "dataFieldRef",
	"schemefieldname":    "schemefieldName",
	"fieldstate":         "fieldState",
	"state":              "fieldState",
	"iscustom":           "iscustom",
	"custom":             "iscustom",
	"name":               "name",
	"expression":         "expression",
	"expressiontype":     "expressionType",
	"executeexpression":  "executeExpression",
	"compiledexpression": "executeExpression",
}

var fieldCreateServerOwnedSummaryKeys = map[string]string{
	"hasfilter":        "hasFilter",
	"aggcondition":     "aggCondition",
	"aggconditiondis":  "aggConditiondis",
	"summaryfieldtype": "summaryfieldtype",
	"decimalplaces":    "decimalPlaces",
	"displaythousands": "displayThousands",
}

func validateFieldCreatePlan(body map[string]any) error {
	operation := strings.ToLower(strings.TrimSpace(stringValue(body["operation"])))
	if operation != "create" && operation != "add" {
		return nil
	}
	domain := normalizeDomain(stringValue(body["domain"]))
	if domain != "fields" && domain != "objects" {
		return nil
	}
	spec, _ := body["spec"].(map[string]any)
	if spec == nil {
		return nil
	}
	fields := []map[string]any{}
	if rawFields, ok := spec["fields"].([]any); ok {
		for _, raw := range rawFields {
			if field, ok := raw.(map[string]any); ok {
				fields = append(fields, field)
			}
		}
	}
	if domain == "fields" && len(fields) == 0 {
		fields = append(fields, spec)
	}
	for index, field := range fields {
		fieldType := fieldCreateType(field)
		if err := rejectFieldCreateServerOwnedObject(field, fieldType, fmt.Sprintf("field[%d]", index)); err != nil {
			return err
		}
		for key, value := range field {
			if normalizeFieldCreateKey(key) == "obj" {
				if setupObject, ok := value.(map[string]any); ok {
					if err := rejectFieldCreateServerOwnedObject(setupObject, fieldType,
						fmt.Sprintf("field[%d].%s", index, key)); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func validateActivitySharedFieldPlan(body map[string]any) error {
	if normalizeDomain(stringValue(body["domain"])) != "fields" ||
		!strings.EqualFold(strings.TrimSpace(stringValue(body["operation"])), "upsert-activity-shared") {
		return nil
	}
	spec, _ := body["spec"].(map[string]any)
	if spec == nil {
		return fmt.Errorf("activity_shared_field_members_invalid: spec must be a JSON object")
	}
	logicalAPI := strings.TrimSpace(stringValue(spec["logicalFieldApi"]))
	if logicalAPI == "" {
		return fmt.Errorf("activity_shared_field_api_required: logicalFieldApi is required")
	}
	rawMembers, ok := spec["members"].([]any)
	if !ok || len(rawMembers) < 2 || len(rawMembers) > 3 {
		return fmt.Errorf("activity_shared_field_members_invalid: members must contain two or three fields")
	}
	objects := map[string]bool{}
	sharedType := ""
	for index, raw := range rawMembers {
		member, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("activity_shared_field_members_invalid: member[%d] must be an object", index)
		}
		objectID := strings.ToLower(strings.TrimSpace(stringValue(member["objectId"])))
		if objectID != "activity" && objectID != "event" && objectID != "task" {
			return fmt.Errorf("activity_shared_field_object_invalid: member[%d].objectId must be activity, event, or task", index)
		}
		if objects[objectID] {
			return fmt.Errorf("activity_shared_field_member_duplicate: object %s is duplicated", objectID)
		}
		objects[objectID] = true
		if strings.TrimSpace(stringValue(member["apiName"])) != logicalAPI {
			return fmt.Errorf("activity_shared_field_api_mismatch: member[%d].apiName must equal %s", index, logicalAPI)
		}
		fieldType := fieldCreateType(member)
		if fieldType == "" {
			return fmt.Errorf("activity_shared_field_type_mismatch: member[%d] requires an explicit type", index)
		}
		if fieldType == "Z" || fieldType == "C" || fieldType == "AD" || fieldType == "LT" {
			return fmt.Errorf("activity_shared_field_virtual_type_unsupported: member[%d] type %s has no shared slot", index, fieldType)
		}
		if sharedType != "" && fieldType != sharedType {
			return fmt.Errorf("activity_shared_field_type_mismatch: all members must use type %s", sharedType)
		}
		sharedType = fieldType
		if err := rejectFieldCreateServerOwnedObject(member, fieldType, fmt.Sprintf("member[%d]", index)); err != nil {
			return fmt.Errorf("activity_shared_field_server_owned_value: %w", err)
		}
	}
	validMemberSet := objects["activity"] && ((len(objects) == 2 && objects["event"] != objects["task"]) ||
		(len(objects) == 3 && objects["event"] && objects["task"]))
	if !validMemberSet {
		return fmt.Errorf("activity_shared_field_member_set_unsupported: use activity+event, activity+task, or all three objects")
	}
	return nil
}

func rejectFieldCreateServerOwnedObject(input map[string]any, fieldType string, path string) error {
	for key, value := range input {
		if normalizeFieldCreateKey(key) == "columns" {
			if columns, ok := value.(map[string]any); ok {
				for columnKey := range columns {
					if err := rejectFieldCreateServerOwnedKey(columnKey, fieldType, path+"."+key+"."+columnKey); err != nil {
						return err
					}
				}
			}
			continue
		}
		if err := rejectFieldCreateServerOwnedKey(key, fieldType, path+"."+key); err != nil {
			return err
		}
	}
	return nil
}

func rejectFieldCreateServerOwnedKey(key string, fieldType string, path string) error {
	normalized := normalizeFieldCreateKey(key)
	canonical := fieldCreateServerOwnedKeys[normalized]
	if canonical == "" && fieldType == "C" {
		canonical = fieldCreateServerOwnedSummaryKeys[normalized]
	}
	if canonical == "" {
		return nil
	}
	return fmt.Errorf("field_create_server_owned_value: %s supplies server-owned value %s; provide semantic field settings and let MetadataService derive it", path, canonical)
}

func fieldCreateType(field map[string]any) string {
	for key, value := range field {
		switch normalizeFieldCreateKey(key) {
		case "type", "fieldtype", "schemefieldtype", "fdtype", "datatype":
			if fieldType := strings.TrimSpace(stringValue(value)); fieldType != "" {
				return fieldType
			}
		}
	}
	for key, value := range field {
		if normalizeFieldCreateKey(key) != "columns" {
			continue
		}
		if columns, ok := value.(map[string]any); ok {
			if fieldType := fieldCreateType(columns); fieldType != "" {
				return fieldType
			}
		}
	}
	return "S"
}

func normalizeFieldCreateKey(key string) string {
	return strings.ToLower(strings.ReplaceAll(key, "_", ""))
}

func validateFormulaFieldPlan(body map[string]any) error {
	if normalizeDomain(stringValue(body["domain"])) != "fields" {
		return nil
	}
	spec, _ := body["spec"].(map[string]any)
	if spec == nil {
		return nil
	}
	fields := []map[string]any{spec}
	if batch, ok := spec["fields"].([]any); ok {
		fields = fields[:0]
		for _, raw := range batch {
			if field, ok := raw.(map[string]any); ok {
				fields = append(fields, field)
			}
		}
	}
	for _, field := range fields {
		fieldType := formulaFirstNonBlank(
			stringValue(field["type"]), stringValue(field["fieldType"]),
			stringValue(field["fdtype"]), stringValue(field["schemefieldType"]))
		if fieldType != "Z" {
			continue
		}
		formulaType := formulaFirstNonBlank(
			stringValue(field["formulaType"]), stringValue(field["expressionType"]))
		if formulaType != "" && !supportedFormulaResultTypes[formulaType] {
			return fmt.Errorf("formula_result_type_unsupported: formulaType %s is not supported; use one of S, c, D, F, N, P, U, or L", formulaType)
		}
		if _, supplied := field["executeExpression"]; supplied {
			return fmt.Errorf("formula_execute_expression_internal: provide formulaText and formulaType; do not supply executeExpression")
		}
	}
	return nil
}

func formulaFirstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func rejectHorizontalRestrictedBeforeClient(action string, args []string, cwd string) error {
	if action != "plan" && action != "mutate" {
		return nil
	}
	projectPath := cwd
	remaining := args
	if len(remaining) > 0 && isProjectPath(remaining[0]) {
		projectPath = remaining[0]
		remaining = remaining[1:]
	}
	mode, err := config.ProjectPlatformMode(projectPath)
	if err != nil || mode != config.PlatformHorizontal || len(remaining) == 0 {
		return err
	}
	domain := remaining[0]
	if strings.HasPrefix(strings.TrimSpace(domain), "{") {
		body, parseErr := parseObject(domain, "horizontal "+action+" preflight")
		if parseErr != nil {
			return parseErr
		}
		domain = stringValue(body["domain"])
	}
	return rejectHorizontalRestrictedDomain(domain)
}

func rejectHorizontalRestrictedDomain(domain string) error {
	switch normalizeDomain(domain) {
	case "reports", "dashboards":
		return fmt.Errorf("horizontal %s writes are pending a verified main-app persistence projection", normalizeDomain(domain))
	default:
		return nil
	}
}

func (c *client) ensureHorizontalPlanAllowed(planID string) error {
	if c.platformMode != config.PlatformHorizontal {
		return nil
	}
	plan, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/plans/"+url.PathEscape(strings.TrimSpace(planID)), nil)
	if err != nil {
		return fmt.Errorf("cannot verify horizontal plan domain before apply: %w", err)
	}
	return rejectHorizontalRestrictedDomain(stringValue(plan["domain"]))
}

func IsDataIndexDomain(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "dataIndex")
}

func IsDataBulkDomain(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "dataBulk")
}

func ProjectPath(args []string, cwd string) string {
	if len(args) > 0 && isProjectPath(args[0]) {
		return args[0]
	}
	return cwd
}

func HandleDataIndexDomain(action string, args []string, stdout io.Writer, cwd string) error {
	c, remaining, err := newClient(args, cwd)
	if err != nil {
		return err
	}
	switch action {
	case "get", "list":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc get dataIndex [projectPath] <object>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/data/objects/"+
			url.PathEscape(strings.TrimSpace(remaining[0]))+"/indexes")
	case "plan", "create":
		command, err := dataIndexCommand(action, "dataIndex", remaining)
		if err != nil {
			return err
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.runDataIndex(stdout, action, command)
	case "analyze":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc analyze dataIndex [projectPath] <object>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/data/objects/"+
			url.PathEscape(strings.TrimSpace(remaining[0]))+"/indexes:analyze", map[string]any{})
	case "optimization-plan":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc optimization-plan dataIndex [projectPath] <planId>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/data/index-optimization-plans/"+
			url.PathEscape(strings.TrimSpace(remaining[0])))
	case "plan-delete":
		return c.runDataIndexDeletePlan(stdout, remaining)
	case "delete-plan":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc delete-plan dataIndex [projectPath] <planId>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/data/index-delete-plans/"+
			url.PathEscape(strings.TrimSpace(remaining[0])))
	case "approve-delete":
		return c.runDataIndexDeleteApproval(stdout, remaining)
	case "delete-events":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc delete-events dataIndex [projectPath] <planId>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/data/index-delete-plans/"+
			url.PathEscape(strings.TrimSpace(remaining[0]))+"/events")
	case "optimize":
		return c.runDataIndexOptimization(stdout, remaining)
	case "status":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc status dataIndex [projectPath] <jobId>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		jobID := strings.TrimSpace(remaining[0])
		path := "/metadata/v1/data/index-jobs/" + url.PathEscape(jobID)
		if strings.HasPrefix(strings.ToLower(jobID), "dio") {
			path = "/metadata/v1/data/index-optimization-jobs/" + url.PathEscape(jobID)
		}
		if strings.HasPrefix(strings.ToLower(jobID), "dij") {
			path = "/metadata/v1/data/index-delete-jobs/" + url.PathEscape(jobID)
		}
		return c.getJSON(stdout, path)
	default:
		return fmt.Errorf("unsupported dataIndex domain action: %s", action)
	}
}

func HandleDataBulkDomain(action string, args []string, stdout io.Writer, cwd string) error {
	c, remaining, err := newClient(args, cwd)
	if err != nil {
		return err
	}
	switch action {
	case "schema":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc schema dataBulk [projectPath] <object>")
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.getJSON(stdout, "/metadata/v1/data/objects/"+
			url.PathEscape(strings.TrimSpace(remaining[0]))+"/write-schema")
	case "submit":
		request, err := bulkJobCommand(remaining)
		if err != nil {
			return err
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		return c.runBulk(stdout, request)
	case "status", "results", "resume", "retry", "cancel":
		if len(remaining) < 1 || strings.TrimSpace(remaining[0]) == "" {
			return fmt.Errorf("cloudcc %s dataBulk [projectPath] <jobId>", action)
		}
		if err := c.ensureCloudccAccessToken(); err != nil {
			return err
		}
		jobPath := "/metadata/v1/data/bulk/jobs/" + url.PathEscape(strings.TrimSpace(remaining[0]))
		if action == "status" {
			return c.getJSON(stdout, jobPath)
		}
		if action == "results" {
			return c.getJSON(stdout, jobPath+"/results")
		}
		suffix := map[string]string{"resume": ":resume", "retry": ":retryFailed", "cancel": ":cancel"}[action]
		return c.writeJSON(stdout, http.MethodPost, jobPath+suffix, nil)
	default:
		return fmt.Errorf("unsupported dataBulk Domain action: %s", action)
	}
}

type dataIndexCLICommand struct {
	object       string
	body         map[string]any
	wait         bool
	pollInterval time.Duration
}

func dataIndexCommand(action string, resource string, args []string) (*dataIndexCLICommand, error) {
	usage := "cloudcc " + action + " " + resource + " <object> --fields <field1,field2> [--name <name>] [--prefix-length <field>=<characters>[,...]]"
	if action == "create" {
		usage += " --confirm [--wait] [--poll-interval-ms <n>]"
	}
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return nil, fmt.Errorf("%s", usage)
	}
	fields := []string{}
	prefixLengths := map[string]int{}
	name := ""
	confirmed := false
	wait := false
	pollInterval := time.Second
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--fields":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("%s: --fields requires a comma-separated field list", usage)
			}
			for _, field := range strings.Split(args[i], ",") {
				if value := strings.TrimSpace(field); value != "" {
					fields = append(fields, value)
				}
			}
		case "--name":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return nil, fmt.Errorf("%s: --name requires an index name", usage)
			}
			name = strings.TrimSpace(args[i])
		case "--prefix-length":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return nil, fmt.Errorf("%s: --prefix-length requires field=positive-integer entries", usage)
			}
			for _, raw := range strings.Split(args[i], ",") {
				parts := strings.SplitN(strings.TrimSpace(raw), "=", 2)
				if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
					return nil, fmt.Errorf("%s: --prefix-length requires field=positive-integer entries", usage)
				}
				field := strings.TrimSpace(parts[0])
				value, err := strconv.Atoi(strings.TrimSpace(parts[1]))
				if err != nil || value <= 0 {
					return nil, fmt.Errorf("%s: --prefix-length requires field=positive-integer entries", usage)
				}
				key := strings.ToLower(strings.ReplaceAll(field, "_", ""))
				for existing := range prefixLengths {
					if strings.ToLower(strings.ReplaceAll(existing, "_", "")) == key {
						return nil, fmt.Errorf("%s: duplicate prefix-length field %s", usage, field)
					}
				}
				prefixLengths[field] = value
			}
		case "--confirm":
			confirmed = true
		case "--wait":
			wait = true
		case "--poll-interval-ms":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("%s: --poll-interval-ms requires a positive integer", usage)
			}
			value, err := strconv.Atoi(strings.TrimSpace(args[i]))
			if err != nil || value <= 0 {
				return nil, fmt.Errorf("%s: --poll-interval-ms requires a positive integer", usage)
			}
			pollInterval = time.Duration(value) * time.Millisecond
		default:
			return nil, fmt.Errorf("%s: unsupported option %s", usage, args[i])
		}
	}
	if len(fields) == 0 || len(fields) > 4 {
		return nil, fmt.Errorf("%s: --fields requires one to four fields", usage)
	}
	if action == "create" && !confirmed {
		return nil, fmt.Errorf("%s: --confirm is required because index creation changes the tenant database schema", usage)
	}
	if action == "plan" && (confirmed || wait) {
		return nil, fmt.Errorf("%s: --confirm and --wait apply only to create dataIndex", usage)
	}
	body := map[string]any{"fields": fields, "unique": false}
	if name != "" {
		body["name"] = name
	}
	if len(prefixLengths) > 0 {
		body["prefixLengths"] = prefixLengths
	}
	return &dataIndexCLICommand{object: strings.TrimSpace(args[0]), body: body, wait: wait, pollInterval: pollInterval}, nil
}

func (c *client) runDataIndex(stdout io.Writer, action string, command *dataIndexCLICommand) error {
	path := "/metadata/v1/data/objects/" + url.PathEscape(command.object) + "/indexes"
	if action == "plan" {
		return c.writeJSON(stdout, http.MethodPost, path+":plan", command.body)
	}
	job, err := c.requestJSONMap(http.MethodPost, path, command.body)
	if err != nil {
		return err
	}
	if !command.wait {
		return writePrettyJSON(stdout, job)
	}
	jobID := strings.TrimSpace(stringValue(job["jobId"]))
	if jobID == "" {
		return fmt.Errorf("business data index response did not include jobId")
	}
	for {
		status := strings.ToUpper(strings.TrimSpace(stringValue(job["status"])))
		if contains([]string{"SUCCEEDED", "FAILED"}, status) {
			return writePrettyJSON(stdout, job)
		}
		time.Sleep(command.pollInterval)
		job, err = c.requestJSONMap(http.MethodGet,
			"/metadata/v1/data/index-jobs/"+url.PathEscape(jobID), nil)
		if err != nil {
			return err
		}
	}
}

func (c *client) runDataIndexOptimization(stdout io.Writer, args []string) error {
	return fmt.Errorf("cloudcc optimize dataIndex no longer deletes indexes; use plan-delete, review the plan, then approve-delete with a human approval credential")
}

func (c *client) runDataIndexDeletePlan(stdout io.Writer, args []string) error {
	const usage = "cloudcc plan-delete dataIndex [projectPath] <object> --indexes <indexRef,...> --reason <text> [--ticket <id>]"
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf(usage)
	}
	refs := []string{}
	reason := ""
	ticket := ""
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--indexes":
			i++
			if i >= len(args) {
				return fmt.Errorf("%s: --indexes requires comma-separated indexRef values", usage)
			}
			for _, value := range strings.Split(args[i], ",") {
				if value = strings.TrimSpace(value); value != "" {
					refs = append(refs, value)
				}
			}
		case "--reason":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return fmt.Errorf("%s: --reason is required", usage)
			}
			reason = strings.TrimSpace(args[i])
		case "--ticket":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return fmt.Errorf("%s: --ticket requires a value", usage)
			}
			ticket = strings.TrimSpace(args[i])
		default:
			return fmt.Errorf("%s: unsupported option %s", usage, args[i])
		}
	}
	if len(refs) == 0 || reason == "" {
		return fmt.Errorf("%s: --indexes and --reason are required", usage)
	}
	body := map[string]any{"indexRefs": refs, "reason": reason}
	if ticket != "" {
		body["ticketId"] = ticket
	}
	if err := c.ensureCloudccAccessToken(); err != nil {
		return err
	}
	return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/data/objects/"+
		url.PathEscape(strings.TrimSpace(args[0]))+"/indexes:delete-plan", body)
}

func (c *client) runDataIndexDeleteApproval(stdout io.Writer, args []string) error {
	const usage = "cloudcc approve-delete dataIndex [projectPath] <planId> --challenge <value> --fingerprint <value> [--wait] [--poll-interval-ms <n>]"
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf(usage)
	}
	planID := strings.TrimSpace(args[0])
	challenge := ""
	fingerprint := ""
	wait := false
	pollInterval := time.Second
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--challenge":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return fmt.Errorf("%s: --challenge is required", usage)
			}
			challenge = strings.TrimSpace(args[i])
		case "--fingerprint":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return fmt.Errorf("%s: --fingerprint is required", usage)
			}
			fingerprint = strings.TrimSpace(args[i])
		case "--wait":
			wait = true
		case "--poll-interval-ms":
			i++
			if i >= len(args) {
				return fmt.Errorf("%s: --poll-interval-ms requires a positive integer", usage)
			}
			value, err := strconv.Atoi(strings.TrimSpace(args[i]))
			if err != nil || value <= 0 {
				return fmt.Errorf("%s: --poll-interval-ms requires a positive integer", usage)
			}
			pollInterval = time.Duration(value) * time.Millisecond
		default:
			return fmt.Errorf("%s: unsupported option %s", usage, args[i])
		}
	}
	if challenge == "" || fingerprint == "" {
		return fmt.Errorf("%s: --challenge and --fingerprint are required after human review", usage)
	}
	if err := c.ensureCloudccAccessToken(); err != nil {
		return err
	}
	job, err := c.requestJSONMap(http.MethodPost, "/metadata/v1/data/index-delete-plans/"+
		url.PathEscape(planID)+":approve", map[string]any{
		"approvalChallenge": challenge, "expectedFingerprint": fingerprint, "confirmed": true,
	})
	if err != nil {
		return err
	}
	if !wait {
		return writePrettyJSON(stdout, job)
	}
	jobID := strings.TrimSpace(stringValue(job["jobId"]))
	if jobID == "" {
		return fmt.Errorf("dataIndex delete approval response did not include jobId")
	}
	for {
		status := strings.ToUpper(strings.TrimSpace(stringValue(job["status"])))
		if contains([]string{"VERIFIED", "PARTIAL", "FAILED"}, status) {
			return writePrettyJSON(stdout, job)
		}
		time.Sleep(pollInterval)
		job, err = c.requestJSONMap(http.MethodGet,
			"/metadata/v1/data/index-delete-jobs/"+url.PathEscape(jobID), nil)
		if err != nil {
			return err
		}
	}
}

type bulkCommand struct {
	body         map[string]any
	records      []any
	chunkSize    int
	wait         bool
	pollInterval time.Duration
	outputDir    string
	operation    string
	objectName   string
	autoChunk    bool
	format       string
	sourcePath   string
}

func bulkJobRequest(args []string) (map[string]any, error) {
	command, err := bulkJobCommandWithMode(args, true)
	if err != nil {
		return nil, err
	}
	return command.body, nil
}

func bulkJobCommand(args []string) (*bulkCommand, error) {
	return bulkJobCommandWithMode(args, false)
}

func bulkJobCommandWithMode(args []string, eager bool) (*bulkCommand, error) {
	const usage = "cloudcc submit dataBulk [projectPath] <object> <operation> <recordsJson|@file> [--format json|ndjson|csv] [--external-key-field <apiName>] [--chunk-size <n>] [--wait] [--poll-interval-ms <n>] [--output-dir <dir>]"
	if len(args) < 3 {
		return nil, fmt.Errorf(usage)
	}
	objectName := strings.TrimSpace(args[0])
	operation := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(args[1]), "-", "_"))
	if objectName == "" || operation == "" {
		return nil, fmt.Errorf(usage)
	}
	if !contains([]string{"INSERT", "UPDATE_BY_ID", "UPSERT_BY_ID", "UPSERT_BY_EXTERNAL_KEY", "DELETE_BY_ID"}, operation) {
		return nil, fmt.Errorf("%s: unsupported operation %s", usage, operation)
	}
	format := "json"
	chunkSize := 0
	wait := false
	pollInterval := time.Second
	outputDir := ""
	for i := 3; i < len(args); i++ {
		switch args[i] {
		case "--format":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("%s: --format requires json, ndjson, or csv", usage)
			}
			format = strings.ToLower(strings.TrimSpace(args[i]))
		case "--chunk-size":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("%s: --chunk-size requires a positive integer", usage)
			}
			n, err := strconv.Atoi(strings.TrimSpace(args[i]))
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("%s: --chunk-size requires a positive integer", usage)
			}
			chunkSize = n
		case "--wait":
			wait = true
		case "--poll-interval-ms":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("%s: --poll-interval-ms requires a positive integer", usage)
			}
			n, err := strconv.Atoi(strings.TrimSpace(args[i]))
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("%s: --poll-interval-ms requires a positive integer", usage)
			}
			pollInterval = time.Duration(n) * time.Millisecond
		case "--output-dir":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return nil, fmt.Errorf("%s: --output-dir requires a directory", usage)
			}
			outputDir = strings.TrimSpace(args[i])
		}
	}
	sourcePath := ""
	var records []any
	if strings.HasPrefix(strings.TrimSpace(args[2]), "@") && contains([]string{"ndjson", "csv"}, format) && chunkSize <= 0 && !eager {
		sourcePath = strings.TrimPrefix(strings.TrimSpace(args[2]), "@")
		if strings.TrimSpace(sourcePath) == "" {
			return nil, fmt.Errorf("%s: @file path is required", usage)
		}
	} else {
		payload, err := readBulkValue(args[2], format, usage)
		if err != nil {
			return nil, err
		}
		var ok bool
		records, ok = payload.([]any)
		if !ok {
			if wrapper, wrapped := payload.(map[string]any); wrapped {
				records, ok = wrapper["records"].([]any)
			}
		}
		if !ok || len(records) == 0 {
			return nil, fmt.Errorf("%s: records payload must be a non-empty JSON array or an object containing records[]", usage)
		}
	}
	body := map[string]any{"object": objectName, "operation": operation, "records": records}
	for i := 3; i < len(args); i++ {
		switch args[i] {
		case "--external-key-field":
			i++
			if i >= len(args) || strings.TrimSpace(args[i]) == "" {
				return nil, fmt.Errorf("%s: --external-key-field requires a field API name", usage)
			}
			body["externalKeyField"] = strings.TrimSpace(args[i])
		case "--format":
			i++
			if i >= len(args) || !contains([]string{"json", "ndjson", "csv"}, strings.ToLower(args[i])) {
				return nil, fmt.Errorf("%s: --format requires json, ndjson, or csv", usage)
			}
		case "--chunk-size", "--poll-interval-ms", "--output-dir":
			i++
		case "--wait":
		default:
			return nil, fmt.Errorf("%s: unsupported option %s", usage, args[i])
		}
	}
	if operation == "UPSERT_BY_EXTERNAL_KEY" {
		if _, ok := body["externalKeyField"]; !ok {
			return nil, fmt.Errorf("%s: --external-key-field is required for UPSERT_BY_EXTERNAL_KEY", usage)
		}
	}
	return &bulkCommand{
		body: body, records: records, chunkSize: chunkSize, wait: wait, pollInterval: pollInterval,
		outputDir: outputDir, operation: operation, objectName: objectName, autoChunk: chunkSize == 0,
		format: format, sourcePath: sourcePath,
	}, nil
}

func readBulkValue(value string, format string, label string) (any, error) {
	if !contains([]string{"json", "ndjson", "csv"}, format) {
		return nil, fmt.Errorf("%s: unsupported format %s", label, format)
	}
	value = strings.TrimSpace(value)
	var raw []byte
	var err error
	if strings.HasPrefix(value, "@") {
		raw, err = os.ReadFile(strings.TrimPrefix(value, "@"))
		if err != nil {
			return nil, err
		}
	} else {
		raw = []byte(value)
	}
	if format == "json" {
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("%s: JSON is invalid: %w", label, err)
		}
		return out, nil
	}
	if format == "ndjson" {
		var records []any
		scanner := bufio.NewScanner(bytes.NewReader(raw))
		line := 0
		for scanner.Scan() {
			line++
			if strings.TrimSpace(scanner.Text()) == "" {
				continue
			}
			var record map[string]any
			if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
				return nil, fmt.Errorf("%s: invalid NDJSON object at line %d: %w", label, line, err)
			}
			records = append(records, record)
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
		return records, nil
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: CSV is invalid: %w", label, err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("%s: CSV must contain a header and at least one record", label)
	}
	headers := rows[0]
	records := make([]any, 0, len(rows)-1)
	for rowIndex, row := range rows[1:] {
		if len(row) != len(headers) {
			return nil, fmt.Errorf("%s: CSV row %d has %d columns; expected %d", label, rowIndex+2, len(row), len(headers))
		}
		record := map[string]any{}
		for column, header := range headers {
			header = strings.TrimSpace(header)
			if header == "" {
				return nil, fmt.Errorf("%s: CSV header contains a blank field name", label)
			}
			if _, duplicate := record[header]; duplicate {
				return nil, fmt.Errorf("%s: CSV header contains duplicate field %s", label, header)
			}
			record[header] = row[column]
		}
		records = append(records, record)
	}
	return records, nil
}

func (c *client) runBulk(stdout io.Writer, command *bulkCommand) error {
	if strings.TrimSpace(command.sourcePath) != "" {
		return c.runStreamingBulk(stdout, command)
	}
	if command.chunkSize <= 0 && !command.wait && strings.TrimSpace(command.outputDir) == "" &&
		len(command.records) <= 200 {
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/data/bulk/jobs", command.body)
	}
	limit := command.chunkSize
	if limit <= 0 {
		if schema, err := c.requestJSONMap(http.MethodGet,
			"/metadata/v1/data/objects/"+url.PathEscape(command.objectName)+"/write-schema", nil); err == nil {
			limit = intFromAny(schema["maxInlineRecords"])
		}
	}
	if limit <= 0 {
		limit = 200
	}
	if len(command.records) <= limit && !command.wait && strings.TrimSpace(command.outputDir) == "" {
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/data/bulk/jobs", command.body)
	}
	if len(command.records) > limit {
		command.wait = true
	}
	started := time.Now()
	var jobs []map[string]any
	for first := 0; first < len(command.records); first += limit {
		last := first + limit
		if last > len(command.records) {
			last = len(command.records)
		}
		body := map[string]any{
			"object":    command.body["object"],
			"operation": command.body["operation"],
			"records":   command.records[first:last],
		}
		if externalKey, ok := command.body["externalKeyField"]; ok {
			body["externalKeyField"] = externalKey
		}
		job, err := c.requestJSONMap(http.MethodPost, "/metadata/v1/data/bulk/jobs", body)
		if err != nil {
			return err
		}
		job["chunkFirstRow"] = first + 1
		job["chunkLastRow"] = last
		jobs = append(jobs, job)
	}
	statuses := jobs
	if command.wait {
		finalStatuses, err := c.waitBulkJobs(jobs, command.pollInterval)
		if err != nil {
			return err
		}
		statuses = finalStatuses
	}
	summary, results, err := c.bulkSummary(command, statuses, started)
	if err != nil {
		return err
	}
	if strings.TrimSpace(command.outputDir) != "" {
		if err := c.writeBulkOutputFiles(command, summary, results); err != nil {
			return err
		}
	}
	return writePrettyJSON(stdout, summary)
}

func (c *client) runStreamingBulk(stdout io.Writer, command *bulkCommand) error {
	started := time.Now()
	contentType := "application/x-ndjson"
	endpoint := "ndjson"
	if command.format == "csv" {
		contentType = "text/csv"
		endpoint = "csv"
	}
	query := url.Values{}
	query.Set("object", command.objectName)
	query.Set("operation", command.operation)
	if externalKey, ok := command.body["externalKeyField"]; ok && strings.TrimSpace(stringFromAny(externalKey)) != "" {
		query.Set("externalKeyField", stringFromAny(externalKey))
	}
	job, err := c.requestFileJSONMap(
		http.MethodPost,
		"/metadata/v1/data/bulk/jobs/stream/"+endpoint+"?"+query.Encode(),
		command.sourcePath,
		contentType)
	if err != nil {
		return err
	}
	job["chunkFirstRow"] = 1
	job["chunkLastRow"] = job["totalRecords"]
	statuses := []map[string]any{job}
	if command.wait || strings.TrimSpace(command.outputDir) != "" {
		finalStatuses, err := c.waitBulkJobs(statuses, command.pollInterval)
		if err != nil {
			return err
		}
		statuses = finalStatuses
	}
	summary, results, err := c.bulkSummary(command, statuses, started)
	if err != nil {
		return err
	}
	if strings.TrimSpace(command.outputDir) != "" {
		if err := c.writeBulkOutputFiles(command, summary, results); err != nil {
			return err
		}
	}
	return writePrettyJSON(stdout, summary)
}

func (c *client) waitBulkJobs(jobs []map[string]any, interval time.Duration) ([]map[string]any, error) {
	if interval <= 0 {
		interval = time.Second
	}
	statuses := make([]map[string]any, len(jobs))
	for {
		allTerminal := true
		for i, job := range jobs {
			jobId := stringFromAny(job["jobId"])
			if jobId == "" {
				return nil, fmt.Errorf("Bulk job response did not include jobId")
			}
			status, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/data/bulk/jobs/"+url.PathEscape(jobId), nil)
			if err != nil {
				return nil, err
			}
			status["chunkFirstRow"] = job["chunkFirstRow"]
			status["chunkLastRow"] = job["chunkLastRow"]
			statuses[i] = status
			if !bulkTerminalStatus(stringFromAny(status["status"])) {
				allTerminal = false
			}
		}
		if allTerminal {
			return statuses, nil
		}
		time.Sleep(interval)
	}
}

func (c *client) bulkSummary(command *bulkCommand, statuses []map[string]any, started time.Time) (map[string]any, []any, error) {
	jobs := make([]map[string]any, 0, len(statuses))
	total, successful, failed := 0, 0, 0
	var allResults []any
	for _, status := range statuses {
		job := map[string]any{
			"jobId":             status["jobId"],
			"status":            status["status"],
			"totalRecords":      status["totalRecords"],
			"successfulRecords": status["successfulRecords"],
			"failedRecords":     status["failedRecords"],
			"chunkFirstRow":     status["chunkFirstRow"],
			"chunkLastRow":      status["chunkLastRow"],
		}
		jobs = append(jobs, job)
		total += intFromAny(status["totalRecords"])
		successful += intFromAny(status["successfulRecords"])
		failed += intFromAny(status["failedRecords"])
		if jobId := stringFromAny(status["jobId"]); jobId != "" && bulkTerminalStatus(stringFromAny(status["status"])) {
			results, err := c.requestJSONValue(http.MethodGet, "/metadata/v1/data/bulk/jobs/"+url.PathEscape(jobId)+"/results", nil)
			if err != nil {
				return nil, nil, err
			}
			if rows, ok := results.([]any); ok {
				for _, row := range rows {
					if m, ok := row.(map[string]any); ok {
						m["jobId"] = jobId
						m["absoluteRowNumber"] = intFromAny(status["chunkFirstRow"]) + intFromAny(m["rowNumber"]) - 1
						allResults = append(allResults, m)
					} else {
						allResults = append(allResults, row)
					}
				}
			}
		}
	}
	elapsed := time.Since(started)
	throughput := 0.0
	if elapsed > 0 {
		throughput = float64(total) / elapsed.Seconds()
	}
	return map[string]any{
		"object":            command.objectName,
		"operation":         command.operation,
		"submittedJobs":     len(statuses),
		"totalRecords":      total,
		"successfulRecords": successful,
		"failedRecords":     failed,
		"resultRecords":     len(allResults),
		"elapsedMs":         elapsed.Milliseconds(),
		"throughputPerSec":  throughput,
		"jobs":              jobs,
	}, allResults, nil
}

func (c *client) writeBulkOutputFiles(command *bulkCommand, summary map[string]any, results []any) error {
	dir := strings.TrimSpace(command.outputDir)
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	prefix := strings.NewReplacer("/", "_", "\\", "_", ":", "_").Replace(command.objectName + "_" + command.operation)
	if err := writeJSONFile(filepath.Join(dir, prefix+"_summary.json"), summary); err != nil {
		return err
	}
	var succeeded []any
	var failed []any
	for _, row := range results {
		if m, ok := row.(map[string]any); ok && stringFromAny(m["status"]) == "SUCCEEDED" {
			succeeded = append(succeeded, row)
		} else {
			failed = append(failed, row)
		}
	}
	if err := writeJSONFile(filepath.Join(dir, prefix+"_success.json"), succeeded); err != nil {
		return err
	}
	if err := writeJSONFile(filepath.Join(dir, prefix+"_failed.json"), failed); err != nil {
		return err
	}
	return nil
}

func writeJSONFile(path string, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

func bulkTerminalStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "SUCCEEDED", "FAILED", "PARTIAL_SUCCESS", "CANCELED":
		return true
	default:
		return false
	}
}

func stringFromAny(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func intFromAny(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(v))
		return n
	default:
		return 0
	}
}

func writePrettyJSON(stdout io.Writer, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, string(b))
	return nil
}

func writeValidationResult(stdout io.Writer, result map[string]any) error {
	if err := writePrettyJSON(stdout, result); err != nil {
		return err
	}
	if validationResultValid(result) {
		return nil
	}
	code := validationFailureCode(result)
	if code == "" {
		code = "validation_failed"
	}
	return fmt.Errorf("metadata validation failed: %s", code)
}

func validationResultValid(result map[string]any) bool {
	valid, ok := result["valid"].(bool)
	return ok && valid
}

func validationFailureCode(result map[string]any) string {
	if issues, ok := result["issues"].([]any); ok && len(issues) > 0 {
		if issue, ok := issues[0].(map[string]any); ok {
			return stringValue(issue["code"])
		}
	}
	if nested, ok := result["metadataValidation"].(map[string]any); ok {
		return validationFailureCode(nested)
	}
	return ""
}

func contains(values []string, requested string) bool {
	for _, value := range values {
		if value == requested {
			return true
		}
	}
	return false
}

func readJSONValue(value string, label string) (any, error) {
	value = strings.TrimSpace(value)
	var raw []byte
	if strings.HasPrefix(value, "@") {
		var err error
		raw, err = os.ReadFile(strings.TrimPrefix(value, "@"))
		if err != nil {
			return nil, err
		}
	} else {
		raw = []byte(value)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%s: JSON is invalid: %w", label, err)
	}
	return out, nil
}

func newClient(args []string, cwd string) (*client, []string, error) {
	projectPath := cwd
	remaining := append([]string{}, args...)
	if len(remaining) > 0 && isProjectPath(remaining[0]) {
		projectPath = remaining[0]
		remaining = remaining[1:]
	}
	platformMode, err := config.ProjectPlatformMode(projectPath)
	if err != nil {
		return nil, nil, err
	}
	baseURL, err := configuredServiceURL(projectPath)
	if err != nil {
		return nil, nil, err
	}
	token, err := accessToken(projectPath)
	if err != nil {
		return nil, nil, err
	}
	userToken, err := cloudccUserToken(projectPath)
	if err != nil {
		return nil, nil, err
	}
	setupServiceURL := ""
	setupBinding := ""
	apiServiceURL := ""
	language := "zh"
	if cfg, cfgErr := config.Load(projectPath); cfgErr == nil {
		setupServiceURL = config.SetupServiceRequestTarget(cfg)
		setupBinding = strings.TrimSpace(config.String(cfg, "binding"))
		apiServiceURL = config.APIServiceRequestTarget(cfg)
		if configuredLanguage := strings.TrimSpace(config.String(cfg, "language")); configuredLanguage != "" {
			language = configuredLanguage
		}
	}
	horizontalAuth := false
	if platformMode == config.PlatformHorizontal && (token == "" || userToken == "") {
		sessionToken, sessionErr := horizontalSessionToken(projectPath)
		if sessionErr != nil {
			return nil, nil, sessionErr
		}
		if token == "" {
			token = sessionToken
			horizontalAuth = true
		}
		if userToken == "" {
			userToken = sessionToken
		}
	}
	return &client{
		baseURL:          strings.TrimRight(baseURL, "/"),
		setupServiceURL:  setupServiceURL,
		setupBinding:     setupBinding,
		apiServiceURL:    apiServiceURL,
		token:            token,
		cloudccUserToken: userToken,
		projectPath:      projectPath,
		platformMode:     platformMode,
		horizontalAuth:   horizontalAuth,
		language:         language,
		http:             &http.Client{Timeout: 180 * time.Second},
	}, remaining, nil
}

func horizontalSessionToken(projectPath string) (string, error) {
	cfg, err := config.Load(projectPath)
	if err != nil {
		return "", err
	}
	client, err := horizontal.New(config.String(cfg, "mainAppUrl"))
	if err != nil {
		return "", err
	}
	session, err := client.AcquireSession(context.Background(), projectPath, cfg)
	if err != nil {
		return "", err
	}
	token := trimBearer(session.Token)
	if token == "" {
		return "", fmt.Errorf("horizontal login did not return a token usable by MetadataService")
	}
	return token, nil
}

func serviceURL(projectPath string) (string, error) {
	if value, err := configuredServiceURL(projectPath); err != nil {
		return "", err
	} else if value != "" {
		return value, nil
	}
	root, err := config.Root(projectPath)
	if err != nil {
		return "", fmt.Errorf("MetadataService/MSAPI URL is required before calling msapi; cannot read %s: %w. Run cloudcc create project <name|.>, add metadataService.url to the active env, or set CLOUDCC_METADATA_SERVICE_URL", filepath.Join(projectPath, "cloudcc-cli.config.json"), err)
	}
	use, _ := root["use"].(string)
	if strings.TrimSpace(use) == "" {
		return "", fmt.Errorf("MetadataService/MSAPI URL is required before calling msapi; cloudcc-cli.config.json missing active use env")
	}
	active, _ := root[use].(map[string]any)
	if active == nil {
		return "", fmt.Errorf("MetadataService/MSAPI URL is required before calling msapi; cloudcc-cli.config.json missing env %s", use)
	}
	return promptAndSaveMetadataServiceURL(projectPath, root, use, active)
}

func configuredServiceURL(projectPath string) (string, error) {
	if value := strings.TrimSpace(os.Getenv("CLOUDCC_METADATA_SERVICE_URL")); value != "" {
		return strings.TrimRight(value, "/"), validateMetadataServiceURL(value)
	}
	root, err := config.Root(projectPath)
	if err != nil {
		return "", nil
	}
	use, _ := root["use"].(string)
	active, _ := root[use].(map[string]any)
	if active == nil {
		return "", nil
	}
	if value := stringValue(active["metadataServiceUrl"]); value != "" {
		return strings.TrimRight(value, "/"), validateMetadataServiceURL(value)
	}
	if value := stringValue(active["metadata_service_url"]); value != "" {
		return strings.TrimRight(value, "/"), validateMetadataServiceURL(value)
	}
	if ms, _ := active["metadataService"].(map[string]any); ms != nil {
		if value := stringValue(ms["url"]); value != "" {
			return strings.TrimRight(value, "/"), validateMetadataServiceURL(value)
		}
	}
	return "", nil
}

func promptAndSaveMetadataServiceURL(projectPath string, root map[string]any, use string, active map[string]any) (string, error) {
	if metadataServicePromptReader == os.Stdin && !stdinIsInteractive() {
		return "", fmt.Errorf("MetadataService/MSAPI URL is required before calling msapi; add metadataService.url to %s env %q or set CLOUDCC_METADATA_SERVICE_URL", filepath.Join(projectPath, "cloudcc-cli.config.json"), use)
	}
	fmt.Fprint(metadataServicePromptWriter, "请输入 MetadataService/MSAPI 地址（例如 http://127.0.0.1:8087）：")
	reader := bufio.NewReader(metadataServicePromptReader)
	value, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("cannot read MetadataService/MSAPI URL: %w", err)
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("MetadataService/MSAPI URL is required before calling msapi; add metadataService.url to %s env %q or set CLOUDCC_METADATA_SERVICE_URL", filepath.Join(projectPath, "cloudcc-cli.config.json"), use)
	}
	if err := validateMetadataServiceURL(value); err != nil {
		return "", err
	}
	metadataService, _ := active["metadataService"].(map[string]any)
	if metadataService == nil {
		metadataService = map[string]any{}
		active["metadataService"] = metadataService
	}
	metadataService["url"] = value
	root[use] = active
	if err := jsonx.WriteObjectFile(filepath.Join(projectPath, "cloudcc-cli.config.json"), root); err != nil {
		return "", fmt.Errorf("cannot save MetadataService/MSAPI URL to cloudcc-cli.config.json: %w", err)
	}
	fmt.Fprintln(metadataServicePromptWriter, "已保存到当前环境的 metadataService.url。")
	return value, nil
}

func stdinIsInteractive() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func validateMetadataServiceURL(value string) error {
	u, err := url.Parse(value)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("MetadataService/MSAPI URL must be an absolute http(s) URL, got %q", value)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("MetadataService/MSAPI URL must use http or https, got %q", value)
	}
	return nil
}

func accessToken(projectPath string) (string, error) {
	if value := strings.TrimSpace(os.Getenv("CLOUDCC_METADATA_SERVICE_ACCESS_TOKEN")); value != "" {
		return trimBearer(value), nil
	}
	root, rootErr := config.Root(projectPath)
	if rootErr == nil {
		use, _ := root["use"].(string)
		active, _ := root[use].(map[string]any)
		if value := tokenFromMap(active); value != "" {
			return trimBearer(value), nil
		}
	} else if os.IsNotExist(rootErr) {
		return "", nil
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return "", err
	}
	return trimBearer(firstString(
		config.String(cfg, "metadataServiceAccessToken"),
		config.String(cfg, "accessToken"),
		config.String(cfg, "token"),
	)), nil
}

func (c *client) ensureCloudccAccessToken() error {
	if strings.TrimSpace(c.token) != "" {
		return nil
	}
	refreshed, err := config.RefreshAccessToken(c.projectPath)
	if err != nil {
		return err
	}
	token := trimBearer(firstString(
		config.String(refreshed, "metadataServiceAccessToken"),
		config.String(refreshed, "accessToken"),
		config.String(refreshed, "token"),
	))
	if token == "" {
		return fmt.Errorf("CloudCC accessToken refresh did not return a usable token")
	}
	c.token = token
	c.cloudccUserToken = token
	return nil
}

func cloudccUserToken(projectPath string) (string, error) {
	root, rootErr := config.Root(projectPath)
	if rootErr == nil {
		use, _ := root["use"].(string)
		active, _ := root[use].(map[string]any)
		if value := firstString(stringValue(active["accessToken"]), stringValue(active["token"])); value != "" {
			return trimBearer(value), nil
		}
	} else if os.IsNotExist(rootErr) {
		return "", nil
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return "", err
	}
	return trimBearer(firstString(
		config.String(cfg, "accessToken"),
		config.String(cfg, "token"),
	)), nil
}

func tokenFromMap(active map[string]any) string {
	if active == nil {
		return ""
	}
	if ms, _ := active["metadataService"].(map[string]any); ms != nil {
		if value := stringValue(ms["accessToken"]); value != "" {
			return value
		}
		if value := stringValue(ms["token"]); value != "" {
			return value
		}
	}
	return firstString(
		stringValue(active["metadataServiceAccessToken"]),
		stringValue(active["accessToken"]),
		stringValue(active["token"]),
	)
}

func trimBearer(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		return strings.TrimSpace(value[7:])
	}
	return value
}

func isProjectPath(value string) bool {
	if value == "." {
		return true
	}
	if strings.HasPrefix(value, "@") {
		return false
	}
	if strings.HasPrefix(strings.TrimSpace(value), "{") {
		return false
	}
	if strings.Contains(value, "%7B") || strings.Contains(value, "%7b") {
		return false
	}
	info, err := os.Stat(value)
	if err != nil || !info.IsDir() {
		return false
	}
	if _, err := os.Stat(filepath.Join(value, "cloudcc-cli.config.json")); err == nil {
		return true
	}
	return false
}

func planRequest(resource string, action string, args []string) (map[string]any, error) {
	if len(args) == 1 {
		body, err := parseObject(args[0], "cloudcc "+action+" "+resource)
		if err != nil {
			return nil, err
		}
		if err := rejectHighCodeMetadataBody(body, action); err != nil {
			return nil, err
		}
		applyRoleExternalIdempotency(body)
		return body, nil
	}
	if len(args) < 2 {
		return nil, fmt.Errorf("cloudcc %s %s <domain> <encodedSpecJson> [operation]", action, resource)
	}
	if err := rejectHighCodeMetadataDomain(args[0], action); err != nil {
		return nil, err
	}
	spec, err := parseObject(args[1], "cloudcc "+action+" "+resource)
	if err != nil {
		return nil, err
	}
	operation := "upsert"
	if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
		operation = args[2]
	}
	body := map[string]any{
		"domain":    normalizeDomain(args[0]),
		"operation": operation,
		"mode":      operation,
		"spec":      spec,
		"context":   defaultContext(),
	}
	applyRoleExternalIdempotency(body)
	return body, nil
}

func applyRoleExternalIdempotency(body map[string]any) {
	if normalizeDomain(stringValue(body["domain"])) != "roles" {
		return
	}
	spec, ok := body["spec"].(map[string]any)
	if !ok {
		return
	}
	externalKey := stringValue(spec["externalKey"])
	if externalKey == "" {
		return
	}
	sourceSystem := strings.ToLower(stringValue(spec["sourceSystem"]))
	if sourceSystem == "" {
		sourceSystem = "external"
	}
	contextValue, ok := body["context"].(map[string]any)
	if !ok || contextValue == nil {
		contextValue = defaultContext()
		body["context"] = contextValue
	}
	if stringValue(contextValue["idempotencyKey"]) == "" {
		contextValue["idempotencyKey"] = "roles:" + sourceSystem + ":" + externalKey
	}
}

func mutationRequest(resource string, args []string) (map[string]any, error) {
	if len(args) == 1 {
		body, err := parseObject(args[0], "cloudcc mutate "+resource)
		if err != nil {
			return nil, err
		}
		if err := rejectHighCodeMetadataBody(body, "mutate"); err != nil {
			return nil, err
		}
		return body, nil
	}
	if len(args) < 3 {
		return nil, fmt.Errorf("cloudcc mutate %s <domain> <mutation> <encodedPatchOrSpecJson>", resource)
	}
	if err := rejectHighCodeMetadataDomain(args[0], "mutate"); err != nil {
		return nil, err
	}
	patch, err := parseObject(args[2], "cloudcc mutate "+resource)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"domain":   normalizeDomain(args[0]),
		"mutation": args[1],
		"patch":    patch,
		"context":  defaultContext(),
	}, nil
}

func draftCreateRequest(args []string) (map[string]any, error) {
	if len(args) == 1 {
		body, err := parseObject(args[0], "cloudcc draft-create msapi")
		if err != nil {
			return nil, err
		}
		if err := rejectHighCodeMetadataBody(body, "draft-create"); err != nil {
			return nil, err
		}
		return body, nil
	}
	if len(args) < 3 {
		return nil, fmt.Errorf("cloudcc draft-create msapi <domain> <operation> <encodedDraftJson>")
	}
	if err := rejectHighCodeMetadataDomain(args[0], "draft-create"); err != nil {
		return nil, err
	}
	draft, err := parseObject(args[2], "cloudcc draft-create msapi")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"domain":    normalizeDomain(args[0]),
		"operation": args[1],
		"draft":     draft,
		"context":   defaultContext(),
	}, nil
}

func (c *client) scan(stdout io.Writer, args []string) error {
	if len(args) == 0 || strings.EqualFold(strings.TrimSpace(args[0]), "summary") {
		return c.getJSON(stdout, "/metadata/v1/scans/summary")
	}
	mode := strings.TrimSpace(args[0])
	if strings.HasPrefix(mode, "@") || strings.HasPrefix(mode, "{") || strings.Contains(mode, "%7B") || strings.Contains(mode, "%7b") {
		body, err := parseObject(mode, "cloudcc scan msapi")
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/scans:compare", body)
	}
	if strings.EqualFold(mode, "compare") && len(args) > 1 {
		body, err := parseObject(args[1], "cloudcc scan msapi compare")
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/scans:compare", body)
	}
	switch strings.ToLower(mode) {
	case "standard-catalog", "standard-capability-catalog", "standard-objects", "catalog":
		return c.getJSON(stdout, "/metadata/v1/scans/standard-catalog")
	case "highcode", "local", "project-local":
		result, err := scanHighCodeProject(c.projectPath)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-readiness", "setup-svc-parity-replay-readiness", "live-setup-svc-replay-readiness", "parity-live-replay-readiness":
		result := setupSvcLiveReplayReadinessResult(c.projectPath, c.baseURL)
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-environment", "setup-svc-live-replay-env", "setup-svc-parity-replay-environment", "parity-live-replay-environment":
		result := buildSetupSvcLiveReplayEnvironmentResult(c.projectPath, c.baseURL)
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-packet", "setup-svc-parity-replay-packet", "live-setup-svc-replay-packet", "parity-live-replay-packet":
		result := buildSetupSvcLiveReplayPacket(c.projectPath)
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-coverage", "setup-svc-live-replay-coverage-audit", "setup-svc-parity-replay-coverage", "parity-live-replay-coverage":
		result := buildSetupSvcLiveReplayCoverageResult(c.projectPath)
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-preflight", "setup-svc-live-replay-preflight-audit", "setup-svc-parity-replay-preflight", "parity-live-replay-preflight":
		result := buildSetupSvcLiveReplayPreflightResult(c.projectPath, c.baseURL)
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-evidence", "setup-svc-live-replay-verify", "setup-svc-parity-replay-evidence", "parity-live-replay-evidence":
		manifestArg := ""
		if len(args) > 1 {
			manifestArg = args[1]
		}
		result, err := buildSetupSvcLiveReplayEvidenceResult(c.projectPath, manifestArg)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-gaps", "setup-svc-live-replay-gap", "setup-svc-live-replay-status", "setup-svc-parity-replay-gaps", "parity-live-replay-gaps":
		result, err := buildSetupSvcLiveReplayGapResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-capture-plan", "setup-svc-live-replay-captures", "setup-svc-parity-replay-capture-plan", "parity-live-replay-capture-plan":
		result, err := buildSetupSvcLiveReplayCapturePlanResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-worklist", "setup-svc-live-replay-evidence-worklist", "setup-svc-parity-replay-worklist", "parity-live-replay-worklist":
		result, err := buildSetupSvcLiveReplayWorklistResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-source-checklist", "setup-svc-live-replay-capture-checklist", "setup-svc-live-replay-source-captures", "setup-svc-parity-replay-source-checklist", "parity-live-replay-source-checklist":
		result, err := buildSetupSvcLiveReplaySourceChecklistResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-source-health", "setup-svc-live-replay-capture-health", "setup-svc-parity-replay-source-health", "parity-live-replay-source-health":
		result, err := buildSetupSvcLiveReplaySourceHealthResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-source-validate", "setup-svc-live-replay-capture-validate", "setup-svc-parity-replay-source-validate", "parity-live-replay-source-validate":
		result, err := buildSetupSvcLiveReplaySourceValidateResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-source-execution-packet", "setup-svc-live-replay-source-capture-execution-packet", "setup-svc-live-replay-execution-packet", "setup-svc-parity-replay-source-execution-packet", "parity-live-replay-source-execution-packet":
		result, err := buildSetupSvcLiveReplaySourceExecutionPacketResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-query-readback-capture-plan", "setup-svc-live-replay-query-capture-plan", "setup-svc-parity-replay-query-readback-capture-plan", "parity-live-replay-query-readback-capture-plan":
		result, err := buildSetupSvcLiveReplayQueryReadbackCapturePlanResult(c.projectPath, "", args[1:]...)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-evidence-bundle", "setup-svc-live-replay-bundle", "setup-svc-live-replay-checksum", "setup-svc-parity-replay-evidence-bundle", "parity-live-replay-evidence-bundle":
		return c.scanSetupSvcLiveReplayEvidenceBundle(stdout, args[1:])
	case "setup-svc-live-replay-promotion", "setup-svc-live-replay-audit", "setup-svc-live-replay-matrix", "setup-svc-parity-replay-promotion", "parity-live-replay-promotion":
		manifestArg := ""
		if len(args) > 1 {
			manifestArg = args[1]
		}
		result, err := buildSetupSvcLiveReplayPromotionResult(c.projectPath, manifestArg)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "setup-svc-live-replay-completion-audit", "setup-svc-live-replay-completion", "setup-svc-live-replay-final-audit", "setup-svc-parity-replay-completion-audit", "parity-live-replay-completion-audit":
		manifestArg := ""
		if len(args) > 1 {
			manifestArg = args[1]
		}
		result := buildSetupSvcLiveReplayCompletionAuditResult(c.projectPath, manifestArg)
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "online-highcode", "remote-highcode", "deployments":
		result, err := scanOnlineHighCodeProject(c.projectPath)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(b))
		return nil
	case "field-api-map", "field-map":
		body, err := projectFieldMapRequest(c.projectPath)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/scans/field-map", body)
	case "project":
		body, err := projectScanRequest(c.projectPath)
		if err != nil {
			return err
		}
		return c.writeJSON(stdout, http.MethodPost, "/metadata/v1/scans:compare", body)
	default:
		return fmt.Errorf("cloudcc scan msapi [summary|standard-catalog|project|field-map|highcode|online-highcode|setup-svc-live-replay-readiness|setup-svc-live-replay-environment|setup-svc-live-replay-packet|setup-svc-live-replay-coverage|setup-svc-live-replay-preflight|setup-svc-live-replay-evidence|setup-svc-live-replay-gaps|setup-svc-live-replay-capture-plan|setup-svc-live-replay-worklist|setup-svc-live-replay-source-checklist|setup-svc-live-replay-source-health|setup-svc-live-replay-source-validate|setup-svc-live-replay-source-execution-packet|setup-svc-live-replay-query-readback-capture-plan|setup-svc-live-replay-evidence-bundle|setup-svc-live-replay-promotion|setup-svc-live-replay-completion-audit|local|@compareRequest.json]")
	}
}

func projectFieldMapRequest(projectPath string) (map[string]any, error) {
	configDir := filepath.Join(projectPath, "config")
	planPath := filepath.Join(configDir, "cloudcc-metadata-plan.json")
	metadataPlan, err := readJSONFile(planPath)
	planAvailable := true
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		metadataPlan = map[string]any{}
		planAvailable = false
	}
	objects := []map[string]any{}
	for _, object := range mapList(metadataPlan["objects"]) {
		key := firstMapString(object, "key")
		label := firstMapString(object, "label", "name")
		if key == "" && label == "" {
			continue
		}
		item := map[string]any{
			"key":              key,
			"phase":            firstMapString(object, "phase"),
			"action":           firstMapString(object, "action"),
			"label":            label,
			"apiName":          firstMapString(object, "apiName"),
			"generatedApiName": firstMapString(object, "generatedApiName"),
			"existingApiName":  firstMapString(object, "existingApiName"),
			"prefix":           firstMapString(object, "prefix", "keyPrefix"),
			"fields":           expandedFieldSpecs(object, metadataPlan),
		}
		objects = append(objects, item)
	}
	if len(objects) == 0 && planAvailable {
		return nil, fmt.Errorf("field-map scan requires config/cloudcc-metadata-plan.json objects")
	}
	return map[string]any{
		"source":         "field-map:" + filepath.Base(projectPath),
		"objects":        objects,
		"planAvailable":  planAvailable,
		"planSourcePath": filepath.ToSlash(planPath),
	}, nil
}

func projectScanRequest(projectPath string) (map[string]any, error) {
	configDir := filepath.Join(projectPath, "config")
	metadataPlan, err := readJSONFile(filepath.Join(configDir, "cloudcc-metadata-plan.json"))
	if err != nil {
		return nil, err
	}
	businessPlan, err := readJSONFile(filepath.Join(configDir, "cloudcc-business-config-plan.json"))
	if err != nil {
		return nil, err
	}
	navigationPlan, err := readJSONFile(filepath.Join(configDir, "cloudcc-navigation-plan.json"))
	if err != nil {
		return nil, err
	}
	fieldAPIMap, _ := readJSONFile(filepath.Join(configDir, "cloudcc-field-api-map.json"))

	objectLabels := []string{}
	objectAPINames := []string{}
	fieldLabels := []string{}
	objectLabelsByKey := map[string]string{}
	objectAPINamesByKey := map[string]string{}
	for _, object := range mapList(metadataPlan["objects"]) {
		key := firstMapString(object, "key")
		label := firstMapString(object, "label", "name")
		apiName := firstMapString(object, "apiName", "generatedApiName", "existingApiName")
		if key != "" && label != "" {
			objectLabelsByKey[key] = label
		}
		if key != "" && apiName != "" {
			objectAPINamesByKey[key] = apiName
		}
		objectLabels = appendIfPresent(objectLabels, label)
		objectAPINames = appendIfPresent(objectAPINames, apiName)
		fieldLabels = append(fieldLabels, expandedFieldLabels(object, metadataPlan)...)
	}

	recordTypeNames := []string{}
	layoutNames := []string{}
	for _, group := range mapList(businessPlan["recordTypes"]) {
		objectKey := firstMapString(group, "objectKey")
		objectLabel := objectLabelsByKey[objectKey]
		for _, item := range mapList(group["items"]) {
			name := firstMapString(item, "name", "label")
			recordTypeNames = appendIfPresent(recordTypeNames, name)
			if objectLabel != "" && name != "" {
				layoutNames = append(layoutNames, objectLabel+"-"+name+"布局")
			}
		}
	}

	validationRuleNames := []string{}
	for _, rule := range mapList(businessPlan["validationRules"]) {
		validationRuleNames = appendIfPresent(validationRuleNames, firstMapString(rule, "name", "label"))
	}

	applicationLabels := []string{}
	applicationAPINames := []string{}
	if application, ok := navigationPlan["application"].(map[string]any); ok {
		applicationLabels = appendIfPresent(applicationLabels, firstMapString(application, "label", "name"))
		applicationAPINames = appendIfPresent(applicationAPINames, firstMapString(application, "apiName", "appName"))
	}

	menuLabels := []string{}
	menuObjectAPINames := []string{}
	for _, group := range mapList(navigationPlan["groups"]) {
		for _, objectKey := range stringList(group["objects"]) {
			menuLabels = appendIfPresent(menuLabels, objectLabelsByKey[objectKey])
			menuObjectAPINames = appendIfPresent(menuObjectAPINames, objectAPINamesByKey[objectKey])
		}
	}

	checks := []map[string]any{}
	checks = addInformationalScanCheck(checks, "project object labels", "objects", "tp_sys_object",
		[]string{"LABEL", "OBJLABEL", "NAME", "OBJNAME"}, objectLabels)
	checks = addScanCheck(checks, "project object API names", "objects", "tp_sys_object",
		[]string{"SCHEMETABLE_NAME", "OBJNAME", "APINAME", "NAME"}, objectAPINames)
	checks = addScanCheck(checks, "project planned field labels", "fields", "tp_sys_schemetable",
		[]string{"SCHEMEFIELD_NAME", "FIELDNAME", "LABEL", "NAME"}, fieldLabels)
	checks = addRecordScanCheck(checks, "project object-scoped field API names", "fields", "tp_sys_schemetable",
		[]map[string]any{
			{"key": "objectId", "matchColumns": []string{"SCHEMETABLE_ID", "OBJ_ID", "OBJECT_ID"}},
			{"key": "fieldApiName", "matchColumns": []string{"APINAME", "api_name"}},
		},
		objectScopedFieldAPIRecords(fieldAPIMap))
	checks = addScanCheck(checks, "project record type names", "record-types", "tp_sys_recordtype",
		[]string{"NAME", "LABEL", "RECORDTYPE_NAME", "RECORDTYPENAME", "APICODE", "APINAME"}, recordTypeNames)
	checks = addScanCheck(checks, "project page layout names", "layouts", "tp_sys_layout",
		[]string{"NAME", "LABEL", "LAYOUTNAME"}, layoutNames)
	checks = addScanCheck(checks, "project validation rule names", "validation-rules", "tp_sys_validaterule",
		[]string{"NAME", "LABEL", "RULE_NAME", "VALIDATE_NAME"}, validationRuleNames)
	checks = addScanCheck(checks, "project application labels", "applications", "tp_sys_app",
		[]string{"APP_LABEL", "APPLABEL", "LABEL", "NAME"}, applicationLabels)
	checks = addScanCheck(checks, "project application API names", "applications", "tp_sys_app",
		[]string{"APP_NAME", "APPNAME", "APINAME", "NAME"}, applicationAPINames)
	checks = addInformationalScanCheck(checks, "project menu labels", "applications", "tp_sys_tab",
		[]string{"TAB_LABEL", "TABLABEL", "LABEL", "NAME"}, menuLabels)
	checks = addScanCheck(checks, "project menu object API names", "applications", "tp_sys_tab",
		[]string{"TAB_NAME", "api_name", "NAME", "OBJ_ID"}, menuObjectAPINames)

	return map[string]any{
		"source":           "project:" + filepath.Base(projectPath),
		"maxMissingValues": 200,
		"checks":           checks,
	}, nil
}

func readJSONFile(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("%s: JSON file is invalid: %w", path, err)
	}
	return out, nil
}

func expandedFieldLabels(object map[string]any, metadataPlan map[string]any) []string {
	labels := []string{}
	fieldSets, _ := metadataPlan["fieldSets"].(map[string]any)
	for _, fieldSetKey := range stringList(object["fieldSets"]) {
		for _, field := range mapList(fieldSets[fieldSetKey]) {
			labels = appendIfPresent(labels, firstMapString(field, "label", "fieldname", "name"))
		}
	}
	for _, field := range mapList(object["fields"]) {
		labels = appendIfPresent(labels, firstMapString(field, "label", "fieldname", "name"))
	}
	return labels
}

func expandedFieldSpecs(object map[string]any, metadataPlan map[string]any) []map[string]any {
	fields := []map[string]any{}
	fieldSets, _ := metadataPlan["fieldSets"].(map[string]any)
	for _, fieldSetKey := range stringList(object["fieldSets"]) {
		for _, field := range mapList(fieldSets[fieldSetKey]) {
			fields = append(fields, fieldSpec(field, "fieldSet:"+fieldSetKey))
		}
	}
	for _, field := range mapList(object["fields"]) {
		fields = append(fields, fieldSpec(field, "object.fields"))
	}
	return fields
}

func fieldSpec(field map[string]any, source string) map[string]any {
	return map[string]any{
		"label":  firstMapString(field, "label", "fieldname", "name"),
		"type":   firstMapString(field, "type", "fieldType", "schemefieldType"),
		"source": source,
		"remark": firstMapString(field, "remark", "description"),
	}
}

func addScanCheck(checks []map[string]any, label string, domain string, table string, matchColumns []string, values []string) []map[string]any {
	values = nonEmptyStrings(values)
	if len(values) == 0 {
		return checks
	}
	return append(checks, map[string]any{
		"label":        label,
		"domain":       domain,
		"table":        table,
		"matchColumns": matchColumns,
		"values":       values,
	})
}

func addInformationalScanCheck(checks []map[string]any, label string, domain string, table string, matchColumns []string, values []string) []map[string]any {
	values = nonEmptyStrings(values)
	if len(values) == 0 {
		return checks
	}
	return append(checks, map[string]any{
		"label":         label,
		"domain":        domain,
		"table":         table,
		"matchColumns":  matchColumns,
		"values":        values,
		"missingStatus": "informational_gap",
	})
}

func addRecordScanCheck(checks []map[string]any, label string, domain string, table string, recordColumns []map[string]any, records []map[string]any) []map[string]any {
	if len(recordColumns) == 0 || len(records) == 0 {
		return checks
	}
	return append(checks, map[string]any{
		"label":         label,
		"domain":        domain,
		"table":         table,
		"recordColumns": recordColumns,
		"records":       records,
	})
}

func objectScopedFieldAPIRecords(fieldAPIMap map[string]any) []map[string]any {
	records := []map[string]any{}
	for _, object := range mapList(fieldAPIMap["objects"]) {
		objectID := firstMapString(object, "objectId", "id")
		if objectID == "" {
			continue
		}
		planned, _ := object["plannedApiByLabel"].(map[string]any)
		labels := make([]string, 0, len(planned))
		for label := range planned {
			labels = append(labels, label)
		}
		sort.Strings(labels)
		for _, label := range labels {
			field, _ := planned[label].(map[string]any)
			apiName := firstMapString(field, "apiName", "api_name")
			if apiName == "" {
				continue
			}
			records = append(records, map[string]any{
				"objectId":     objectID,
				"fieldApiName": apiName,
				"fieldLabel":   label,
			})
		}
	}
	return records
}

func mapList(value any) []map[string]any {
	switch items := value.(type) {
	case []map[string]any:
		return items
	case []any:
		out := make([]map[string]any, 0, len(items))
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func stringList(value any) []string {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = appendIfPresent(out, stringValue(item))
	}
	return out
}

func firstMapString(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if value := stringValue(values[key]); value != "" {
			return value
		}
	}
	return ""
}

func appendIfPresent(values []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" || value == "<nil>" {
		return values
	}
	return append(values, value)
}

func nonEmptyStrings(values []string) []string {
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || value == "<nil>" {
			continue
		}
		out = append(out, value)
	}
	return out
}

func readObjectArg(args []string, index int, usage string) (map[string]any, error) {
	if len(args) <= index || strings.TrimSpace(args[index]) == "" {
		return nil, fmt.Errorf(usage)
	}
	return parseObject(args[index], usage)
}

func parseObject(value string, label string) (map[string]any, error) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "@") {
		b, err := os.ReadFile(strings.TrimPrefix(value, "@"))
		if err != nil {
			return nil, err
		}
		var out map[string]any
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, fmt.Errorf("%s: JSON file is invalid: %w", label, err)
		}
		return out, nil
	}
	if strings.HasPrefix(value, "{") {
		var out map[string]any
		if err := json.Unmarshal([]byte(value), &out); err != nil {
			return nil, fmt.Errorf("%s: JSON is invalid: %w", label, err)
		}
		return out, nil
	}
	return jsonx.ParseEncodedObject(value, label)
}

func (c *client) getJSON(stdout io.Writer, path string) error {
	return c.writeJSON(stdout, http.MethodGet, path, nil)
}

func (c *client) requireSpecialFieldOptions(operation string) error {
	capabilities, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/capabilities", nil)
	if err != nil {
		return err
	}
	domains, _ := capabilities["domainOperations"].(map[string]any)
	for _, item := range shortcutArray(domains["fields"]) {
		if stringValue(item) == operation {
			return nil
		}
	}
	return fmt.Errorf("MetadataService does not advertise fields %s. Special field options require MetadataService 1.2.34+", operation)
}

func (c *client) requireRollupRecompile() error {
	capabilities, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/capabilities", nil)
	if err != nil {
		return err
	}
	details, _ := capabilities["domainDetails"].(map[string]any)
	fields, _ := details["fields"].(map[string]any)
	if stringValue(fields["nestedRollupOperation"]) == "recompile-rollup" {
		return nil
	}
	return fmt.Errorf("summary_backend_upgrade_required: recompile-rollup requires MetadataService 1.2.41+")
}

func (c *client) requireActivitySharedFields() error {
	capabilities, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/capabilities", nil)
	if err != nil {
		return err
	}
	details, _ := capabilities["domainDetails"].(map[string]any)
	fields, _ := details["fields"].(map[string]any)
	if stringValue(fields["activitySharedFieldContractVersion"]) == "2" {
		return nil
	}
	return fmt.Errorf("activity_shared_field_backend_upgrade_required: shared publication requires MetadataService 1.2.40+ with activitySharedFieldContractVersion=2; upgrade the backend before planning")
}

func (c *client) writeJSON(stdout io.Writer, method string, path string, body any) error {
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = b
	}
	resBody, statusCode, err := c.doJSON(method, path, payload)
	if err != nil {
		return err
	}
	if statusCode < 200 || statusCode >= 300 {
		if refreshed, refreshErr := c.refreshTokenAfterInvalidToken(statusCode, resBody); refreshErr != nil {
			return refreshErr
		} else if refreshed {
			resBody, statusCode, err = c.doJSON(method, path, payload)
			if err != nil {
				return err
			}
		}
		if c.shouldRefreshExpressionSyntax(method, path, statusCode, resBody) {
			if err = c.refreshExpressionSyntax(); err != nil {
				return err
			}
			resBody, statusCode, err = c.doJSON(method, path, payload)
			if err != nil {
				return err
			}
		}
		if statusCode < 200 || statusCode >= 300 {
			c.clearCacheIfInvalidToken(statusCode, resBody)
			return fmt.Errorf("metadata service http %d: %s", statusCode, string(resBody))
		}
	}
	if len(strings.TrimSpace(string(resBody))) == 0 {
		fmt.Fprintln(stdout, "{}")
		return nil
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, resBody, "", "  ") == nil {
		fmt.Fprintln(stdout, pretty.String())
		return nil
	}
	fmt.Fprintln(stdout, string(resBody))
	return nil
}

func (c *client) requestJSONMap(method string, path string, body any) (map[string]any, error) {
	value, err := c.requestJSONValue(method, path, body)
	if err != nil {
		return nil, err
	}
	if out, ok := value.(map[string]any); ok {
		return out, nil
	}
	return nil, fmt.Errorf("metadata service response is not a JSON object")
}

func (c *client) resolveExpressionSyntax() (expressionsyntax.Syntax, error) {
	return expressionsyntax.ResolveMSAPI(c.projectPath, func() (expressionsyntax.Syntax, error) {
		response, err := c.requestJSONMap(http.MethodGet, "/metadata/v1/expression-syntax", nil)
		if err != nil {
			return expressionsyntax.Syntax{}, err
		}
		return expressionsyntax.ParseRemote(response)
	})
}

func (c *client) shouldRefreshExpressionSyntax(method string, path string, statusCode int, body []byte) bool {
	if statusCode != http.StatusConflict || !strings.Contains(string(body), "expression_field_suffix_stale") {
		return false
	}
	return method == http.MethodGet || path == "/metadata/v1/plans" ||
		path == "/metadata/v1/intents:normalize" || path == "/metadata/v1/intents:validate"
}

func (c *client) refreshExpressionSyntax() error {
	expressionsyntax.Invalidate(c.projectPath)
	c.expressionSyntax = expressionsyntax.Syntax{}
	resolved, err := c.resolveExpressionSyntax()
	if err != nil {
		return err
	}
	c.expressionSyntax = resolved
	return nil
}

func (c *client) requestFileJSONMap(method string, path string, filePath string, contentType string) (map[string]any, error) {
	resBody, statusCode, err := c.doFile(method, path, filePath, contentType)
	if err != nil {
		return nil, err
	}
	if statusCode < 200 || statusCode >= 300 {
		if refreshed, refreshErr := c.refreshTokenAfterInvalidToken(statusCode, resBody); refreshErr != nil {
			return nil, refreshErr
		} else if refreshed {
			resBody, statusCode, err = c.doFile(method, path, filePath, contentType)
			if err != nil {
				return nil, err
			}
		}
		if statusCode < 200 || statusCode >= 300 {
			c.clearCacheIfInvalidToken(statusCode, resBody)
			return nil, fmt.Errorf("metadata service http %d: %s", statusCode, string(resBody))
		}
	}
	var out map[string]any
	if err := json.Unmarshal(resBody, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *client) requestJSONValue(method string, path string, body any) (any, error) {
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = b
	}
	resBody, statusCode, err := c.doJSON(method, path, payload)
	if err != nil {
		return nil, err
	}
	if statusCode < 200 || statusCode >= 300 {
		if refreshed, refreshErr := c.refreshTokenAfterInvalidToken(statusCode, resBody); refreshErr != nil {
			return nil, refreshErr
		} else if refreshed {
			resBody, statusCode, err = c.doJSON(method, path, payload)
			if err != nil {
				return nil, err
			}
		}
		if c.shouldRefreshExpressionSyntax(method, path, statusCode, resBody) {
			if err = c.refreshExpressionSyntax(); err != nil {
				return nil, err
			}
			resBody, statusCode, err = c.doJSON(method, path, payload)
			if err != nil {
				return nil, err
			}
		}
		if statusCode < 200 || statusCode >= 300 {
			c.clearCacheIfInvalidToken(statusCode, resBody)
			return nil, fmt.Errorf("metadata service http %d: %s", statusCode, string(resBody))
		}
	}
	if len(strings.TrimSpace(string(resBody))) == 0 {
		return map[string]any{}, nil
	}
	var out any
	if err := json.Unmarshal(resBody, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *client) doJSON(method string, path string, payload []byte) ([]byte, int, error) {
	if strings.TrimSpace(c.baseURL) == "" {
		baseURL, err := serviceURL(c.projectPath)
		if err != nil {
			return nil, 0, err
		}
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if c.token != "" {
		req.Header.Set("accessToken", c.token)
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.cloudccUserToken != "" {
		req.Header.Set("X-CloudCC-User-AccessToken", c.cloudccUserToken)
	}
	if c.setupServiceURL != "" {
		req.Header.Set("X-CloudCC-Setup-Service-Base-URL", c.setupServiceURL)
	}
	if c.setupBinding != "" {
		req.Header.Set("X-CloudCC-Setup-Binding", c.setupBinding)
	}
	if c.expressionSyntax.FieldSuffix != "" {
		req.Header.Set(expressionsyntax.RequestHeader, c.expressionSyntax.FieldSuffix)
	}
	if c.apiServiceURL != "" {
		req.Header.Set("X-CloudCC-API-Service-Base-URL", c.apiServiceURL)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, 0, err
	}
	return resBody, res.StatusCode, nil
}

func (c *client) doFile(method string, path string, filePath string, contentType string) ([]byte, int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	return c.doReader(method, path, file, contentType)
}

func (c *client) doReader(method string, path string, reader io.Reader, contentType string) ([]byte, int, error) {
	if strings.TrimSpace(c.baseURL) == "" {
		baseURL, err := serviceURL(c.projectPath)
		if err != nil {
			return nil, 0, err
		}
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.token != "" {
		req.Header.Set("accessToken", c.token)
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.cloudccUserToken != "" {
		req.Header.Set("X-CloudCC-User-AccessToken", c.cloudccUserToken)
	}
	if c.setupServiceURL != "" {
		req.Header.Set("X-CloudCC-Setup-Service-Base-URL", c.setupServiceURL)
	}
	if c.setupBinding != "" {
		req.Header.Set("X-CloudCC-Setup-Binding", c.setupBinding)
	}
	if c.expressionSyntax.FieldSuffix != "" {
		req.Header.Set(expressionsyntax.RequestHeader, c.expressionSyntax.FieldSuffix)
	}
	if c.apiServiceURL != "" {
		req.Header.Set("X-CloudCC-API-Service-Base-URL", c.apiServiceURL)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, 0, err
	}
	return resBody, res.StatusCode, nil
}

func (c *client) refreshTokenAfterInvalidToken(statusCode int, resBody []byte) (bool, error) {
	if statusCode != http.StatusUnauthorized || !isInvalidTokenResponse(resBody) {
		return false, nil
	}
	if strings.TrimSpace(os.Getenv("CLOUDCC_METADATA_SERVICE_ACCESS_TOKEN")) != "" {
		return false, nil
	}
	if c.platformMode == config.PlatformHorizontal && !c.horizontalAuth {
		return false, nil
	}
	if err := config.ClearCacheEntry(c.projectPath); err != nil {
		return false, nil
	}
	if c.platformMode == config.PlatformHorizontal {
		token, err := horizontalSessionToken(c.projectPath)
		if err != nil {
			return false, fmt.Errorf("metadata service rejected the horizontal session token, and session refresh failed: %w", err)
		}
		c.token = token
		c.cloudccUserToken = token
		return true, nil
	}
	cfg, err := config.RefreshAccessToken(c.projectPath)
	if err != nil {
		return false, fmt.Errorf("metadata service rejected the cached accessToken, and CloudCC accessToken refresh failed: %w", err)
	}
	token := trimBearer(firstString(
		config.String(cfg, "metadataServiceAccessToken"),
		config.String(cfg, "accessToken"),
		config.String(cfg, "token"),
	))
	if token == "" {
		return false, nil
	}
	c.token = token
	return true, nil
}

func (c *client) clearCacheIfInvalidToken(statusCode int, resBody []byte) {
	if statusCode != http.StatusUnauthorized || !isInvalidTokenResponse(resBody) {
		return
	}
	if strings.TrimSpace(os.Getenv("CLOUDCC_METADATA_SERVICE_ACCESS_TOKEN")) != "" {
		return
	}
	_ = config.ClearCacheEntry(c.projectPath)
}

func isInvalidTokenResponse(resBody []byte) bool {
	var body map[string]any
	if err := json.Unmarshal(resBody, &body); err == nil {
		if config.AccessTokenErrorMessage(body) != "" {
			return true
		}
	}
	return config.AccessTokenErrorMessage(string(resBody)) != ""
}

func IsMetadataDomainAction(action string) bool {
	switch strings.TrimSpace(action) {
	case "normalize", "validate", "plan", "mutate", "draft-create":
		return true
	default:
		return false
	}
}

func IsMetadataDomain(value string) bool {
	return normalizeDomain(value) != strings.TrimSpace(value) || isCanonicalDomain(value)
}

func rejectHighCodeMetadataBody(body map[string]any, action string) error {
	if body == nil {
		return nil
	}
	if domain := stringValue(body["domain"]); domain != "" {
		return rejectHighCodeMetadataDomain(domain, action)
	}
	return nil
}

func rejectHighCodeMetadataDomain(domain string, action string) error {
	if !isHighCodeResourceDomain(domain) {
		return nil
	}
	return fmt.Errorf("high-code writes stay on existing CloudCC resource/API paths; %q is not a MetadataService domain for cloudcc %s msapi", strings.TrimSpace(domain), action)
}

func isHighCodeResourceDomain(value string) bool {
	key := strings.ToLower(strings.TrimSpace(value))
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ReplaceAll(key, "_", "")
	key = strings.ReplaceAll(key, " ", "")
	switch key {
	case "class", "classes", "trigger", "triggers", "timer", "schedule", "schedulejob", "schedulejobs", "script", "clientscript",
		"html", "htmlcomponent", "staticresource", "staticresources", "pagecomponent", "pagecomponents",
		"custompage", "custompages", "sidecar":
		return true
	default:
		return false
	}
}

func isCanonicalDomain(value string) bool {
	switch strings.TrimSpace(value) {
	case "objects", "fields", "field-dependencies", "lookup-filters", "search-layouts", "master-detail-adds", "compact-layouts", "field-tracking", "ccchat", "mobile-settings", "detail-page-reports", "global-select-lists", "record-types", "layouts", "profiles", "permissions",
		"sharing-rules", "validation-rules", "applications", "menus", "buttons", "roles", "public-groups", "queues", "market-seas", "custom-settings", "dupe-catchers",
		"single-sign-ons", "identity-providers", "approval-processes", "reports", "dashboards", "object-views", "api-registrars",
		"fiscal-years", "areas":
		return true
	default:
		return false
	}
}

func normalizeDomain(value string) string {
	switch strings.TrimSpace(value) {
	case "object":
		return "objects"
	case "field":
		return "fields"
	case "fieldDependency", "field-dependency", "field_dependency", "fielddependencies", "field-dependencies":
		return "field-dependencies"
	case "lookupFilter", "lookup-filter", "lookup_filter", "lookupfilters", "lookup-filters":
		return "lookup-filters"
	case "searchLayout", "search-layout", "search_layout", "searchlayouts", "search-layouts":
		return "search-layouts"
	case "masterDetailAdd", "master-detail-add", "master_detail_add", "masterdetailadd", "master-detail-adds":
		return "master-detail-adds"
	case "fieldTracking", "fieldTrack", "field-tracking", "field_tracking", "fieldtracking":
		return "field-tracking"
	case "ccChat", "cc-chat", "cc_chat", "ccchatSetting", "ccchatFeedTracking", "feedTracking", "ccchat-settings", "ccchat-feed-tracking":
		return "ccchat"
	case "mobileSetting", "mobileSettings", "mobile-setting", "mobile_settings", "mobilesetting", "mobilesettings":
		return "mobile-settings"
	case "marketSea", "marketsea", "market-sea", "market_sea", "market-seas", "pool":
		return "market-seas"
	case "detailPageReport", "detail-page-report", "detail_page_report", "detailpagereport", "detailPageChart", "detail-page-chart":
		return "detail-page-reports"
	case "recordType", "record-type", "record_type":
		return "record-types"
	case "layout", "pagelayout", "page-layout":
		return "layouts"
	case "profile":
		return "profiles"
	case "permission", "system-permission", "systempermission":
		return "permissions"
	case "sharingRule", "sharing-rule", "sharingrule", "sharing-rules", "sharingRules", "sharingrules":
		return "sharing-rules"
	case "approval", "approval-process":
		return "approval-processes"
	case "report":
		return "reports"
	case "dashboard":
		return "dashboards"
	case "view", "object-view":
		return "object-views"
	case "globalSelectList", "global-select-list", "global-select", "globalselectlist", "globalselect", "global-select-lists":
		return "global-select-lists"
	case "validationRule", "validation-rule", "validationrule", "validation-rules":
		return "validation-rules"
	case "application", "app":
		return "applications"
	case "menu", "menus", "tab", "tabs":
		return "menus"
	case "button", "button-link", "buttonLink", "buttonlink":
		return "buttons"
	case "role":
		return "roles"
	case "publicGroup", "publicGroups", "public-group", "public_group", "publicgroup", "public-groups":
		return "public-groups"
	case "queue", "queues":
		return "queues"
	case "compactLayout", "compact-layout", "compact-layouts":
		return "compact-layouts"
	case "customSetting", "custom-setting", "customsetting", "custom-settings":
		return "custom-settings"
	case "dupeCatcher", "dupe-catcher", "dupecatcher", "duplication", "dupe-catchers":
		return "dupe-catchers"
	case "singleSignOn", "single-sign-on", "singleSignOns", "singlesignon", "sso", "single-sign-ons":
		return "single-sign-ons"
	case "identityProvider", "identity-provider", "identityprovider", "idp", "identity-providers":
		return "identity-providers"
	case "apiRegistrar", "apiRegister", "api-registrar", "api-register", "apiregistrar", "apiregister", "api-registrars":
		return "api-registrars"
	case "fiscalYear", "fiscal-year", "fiscalyear", "fiscalyears", "companyFiscalYear", "company-fiscal-year", "fiscal-years":
		return "fiscal-years"
	case "area", "areas", "region", "hierarchicalStructure", "hierarchical-structure":
		return "areas"
	case "currency", "currencies", "companyCurrency", "company-currency", "companycurrency", "companyCurrencySet", "currencyManage", "currency-management":
		return "currencies"
	default:
		return strings.TrimSpace(value)
	}
}

func defaultContext() map[string]any {
	return map[string]any{
		"source": "cli",
		"locale": "zh-CN",
	}
}

func stringValue(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func firstString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" && strings.TrimSpace(value) != "<nil>" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func stableName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var out strings.Builder
	lastUnderscore := false
	for _, r := range value {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			out.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore && out.Len() > 0 {
			out.WriteByte('_')
			lastUnderscore = true
		}
	}
	result := strings.Trim(out.String(), "_")
	if result == "" {
		return "rule"
	}
	return result
}

func boolValue(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "1", "yes", "y":
			return true
		default:
			return false
		}
	case float64:
		return v != 0
	case int:
		return v != 0
	default:
		return false
	}
}
