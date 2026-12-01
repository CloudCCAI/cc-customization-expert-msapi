package modules

import (
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"cloudcc-customization-expert-go/internal/config"
	"cloudcc-customization-expert-go/internal/httpclient"
	"cloudcc-customization-expert-go/internal/jsonx"
)

const marketSeaSetupPath = "/api/accountMarketSeaSetup"
const marketSeaLimitsPath = "/api/accountMarketSeaMemSetup"

func handleMarketSea(action string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	rest := argsAfterProject(args)
	action = strings.TrimSpace(action)
	if action == "create" {
		if len(rest) != 1 {
			return fmt.Errorf("cloudcc create marketSea <projectPath> <@pool-create.json>")
		}
		spec, parseErr := jsonx.ParseEncodedObject(rest[0], "create marketSea")
		if parseErr != nil {
			return parseErr
		}
		object, objectErr := marketSeaObject(fmt.Sprint(spec["object"]))
		if objectErr != nil {
			return objectErr
		}
		delete(spec, "object")
		if err := requireUniqueUIMarketSeaName(projectPath, cfg, object, fmt.Sprint(spec["name"]), ""); err != nil {
			return err
		}
		payload, payloadErr := uiMarketSeaSavePayload(object, "", nil, spec)
		if payloadErr != nil {
			return payloadErr
		}
		var ignored map[string]any
		if postErr := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/save", payload, &ignored); postErr != nil {
			return postErr
		}
		state, readErr := uiMarketSeaDetail(projectPath, cfg, object, strings.TrimSpace(fmt.Sprint(spec["name"])))
		if readErr != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", readErr)
		}
		if err := verifyUIMarketSeaState(state, payload); err != nil {
			return err
		}
		return printJSON(stdout, uiMarketSeaWriteResult(state))
	}
	if len(rest) == 0 {
		return fmt.Errorf("cloudcc %s marketSea <projectPath> <Account|Lead> ...", action)
	}
	object, err := marketSeaObject(rest[0])
	if err != nil {
		return err
	}
	rest = rest[1:]
	switch action {
	case "get", "getList":
		if len(rest) > 1 {
			return fmt.Errorf("cloudcc get marketSea <projectPath> <Account|Lead> [filter]")
		}
		rows, err := uiMarketSeaList(projectPath, cfg, object)
		if err != nil {
			return err
		}
		if len(rest) == 1 {
			rows = filterMarketSeaRows(rows, strings.TrimSpace(rest[0]))
		}
		return printJSON(stdout, map[string]any{"domain": "market-seas", "provider": "uiapi", "object": object, "items": rows, "count": len(rows)})
	case "detail":
		if len(rest) != 1 {
			return fmt.Errorf("cloudcc detail marketSea <projectPath> <Account|Lead> <pool-selector>")
		}
		state, err := uiMarketSeaDetail(projectPath, cfg, object, rest[0])
		if err != nil {
			return err
		}
		return printJSON(stdout, state)
	case "candidates", "capabilities":
		if action == "capabilities" && len(rest) != 0 {
			return fmt.Errorf("cloudcc capabilities marketSea <projectPath> <Account|Lead>")
		}
		if action == "capabilities" {
			return printJSON(stdout, map[string]any{"domain": "market-seas", "provider": "uiapi", "object": object, "operations": []string{"get", "detail", "candidates", "create", "update", "assign", "delete", "limits", "configureLimits", "upsertLimit", "deleteLimit", "switch", "setSwitch"}, "ledger": false, "rollback": false})
		}
		if len(rest) < 1 || len(rest) > 2 {
			return fmt.Errorf("cloudcc candidates marketSea <projectPath> <Account|Lead> <users|fields> [filter]")
		}
		kind := strings.ToLower(strings.TrimSpace(rest[0]))
		if kind != "users" && kind != "members" && kind != "fields" {
			return fmt.Errorf("market_sea_candidate_kind_invalid: candidate kind must be users or fields")
		}
		var response map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/newMksea", map[string]any{"type": object}, &response); err != nil {
			return err
		}
		return printJSON(stdout, normalizeMarketSeaCandidates(response, object, kind, firstString(rest, 1)))
	case "limits":
		if len(rest) != 0 {
			return fmt.Errorf("cloudcc limits marketSea <projectPath> <Account|Lead>")
		}
		state, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return err
		}
		return printJSON(stdout, state)
	case "switch":
		if len(rest) != 0 {
			return fmt.Errorf("cloudcc switch marketSea <projectPath> <Account|Lead>")
		}
		state, err := uiMarketSeaSwitch(cfg, object)
		if err != nil {
			return err
		}
		return printJSON(stdout, state)
	case "update", "assign", "delete", "configureLimits", "configure-limits", "upsertLimit", "upsert-limit", "deleteLimit", "delete-limit", "setSwitch", "set-switch":
		return handleMarketSeaWrite(action, projectPath, cfg, object, rest, stdout)
	default:
		return fmt.Errorf("unsupported marketSea action: %s", action)
	}
}

func handleMarketSeaWrite(action, projectPath string, cfg config.Config, object string, args []string, stdout io.Writer) error {
	switch action {
	case "update", "assign":
		if len(args) != 2 {
			return fmt.Errorf("cloudcc %s marketSea <projectPath> <Account|Lead> <pool-selector> <@spec.json>", action)
		}
		before, err := uiMarketSeaDetail(projectPath, cfg, object, args[0])
		if err != nil {
			return err
		}
		patch, err := jsonx.ParseEncodedObject(args[1], action+" marketSea")
		if err != nil {
			return err
		}
		if name, ok := patch["name"]; ok {
			if err := requireUniqueUIMarketSeaName(projectPath, cfg, object, fmt.Sprint(name), fmt.Sprint(before["id"])); err != nil {
				return err
			}
		}
		payload, err := uiMarketSeaSavePayload(object, fmt.Sprint(before["id"]), before, patch)
		if err != nil {
			return err
		}
		var ignored map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/save", payload, &ignored); err != nil {
			return err
		}
		after, err := uiMarketSeaDetail(projectPath, cfg, object, fmt.Sprint(before["id"]))
		if err != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", err)
		}
		if err := verifyUIMarketSeaState(after, payload); err != nil {
			return err
		}
		return printJSON(stdout, uiMarketSeaWriteResult(after))
	case "delete":
		if len(args) != 1 {
			return fmt.Errorf("cloudcc delete marketSea <projectPath> <Account|Lead> <pool-selector>")
		}
		before, err := uiMarketSeaDetail(projectPath, cfg, object, args[0])
		if err != nil {
			return err
		}
		var ignored map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/del", map[string]any{"type": object, "id": before["id"]}, &ignored); err != nil {
			return err
		}
		rows, err := uiMarketSeaList(projectPath, cfg, object)
		if err != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", err)
		}
		for _, row := range rows {
			if strings.EqualFold(fmt.Sprint(row["id"]), fmt.Sprint(before["id"])) {
				return fmt.Errorf("market_sea_readback_mismatch: deleted pool still exists")
			}
		}
		return printJSON(stdout, uiMarketSeaWriteResult(map[string]any{"domain": "market-seas", "object": object, "id": before["id"], "exists": false}))
	case "configureLimits", "configure-limits":
		if len(args) != 1 {
			return fmt.Errorf("cloudcc configureLimits marketSea <projectPath> <Account|Lead> <@limits.json>")
		}
		patch, err := jsonx.ParseEncodedObject(args[0], "configureLimits marketSea")
		if err != nil {
			return err
		}
		for key := range patch {
			if key != "defaultLimit" && key != "includeSelfCreated" && key != "overrides" && key != "overridesMode" {
				return fmt.Errorf("market_sea_limit_invalid: unknown field %s", key)
			}
		}
		if include, exists := patch["includeSelfCreated"]; exists {
			if _, ok := include.(bool); !ok {
				return fmt.Errorf("market_sea_limit_invalid: includeSelfCreated must be a boolean")
			}
		}
		if raw, exists := patch["overrides"]; exists {
			if _, ok := raw.([]any); !ok {
				return fmt.Errorf("market_sea_limit_invalid: overrides must be an array")
			}
			mode := strings.TrimSpace(fmt.Sprint(firstAny(patch["overridesMode"], "merge")))
			if mode != "merge" && mode != "replace" {
				return fmt.Errorf("market_sea_limit_invalid: overridesMode must be merge or replace")
			}
		} else if _, exists := patch["overridesMode"]; exists {
			return fmt.Errorf("market_sea_limit_invalid: overridesMode requires overrides")
		}
		before, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return err
		}
		var preparedOverrides []any
		if raw, exists := patch["overrides"]; exists {
			preparedOverrides, err = prepareUIMarketSeaOverrides(projectPath, cfg, object, raw.([]any))
			if err != nil {
				return err
			}
		}
		limit := firstAny(patch["defaultLimit"], before["defaultLimit"])
		include := firstAny(patch["includeSelfCreated"], before["includeSelfCreated"])
		if positiveUIInt(limit) <= 0 {
			return fmt.Errorf("market_sea_limit_invalid: defaultLimit must be a positive integer")
		}
		var ignored map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaLimitsPath+"/saveMarketseaMemSetUp", map[string]any{"objid": object, "maximumofrecords": positiveUIInt(limit), "iscontainsselfrecord": map[bool]int{true: 1, false: 0}[truthyAny(include)]}, &ignored); err != nil {
			return err
		}
		if _, exists := patch["overrides"]; exists {
			rows := preparedOverrides
			mode := strings.TrimSpace(fmt.Sprint(firstAny(patch["overridesMode"], "merge")))
			if err := applyUIMarketSeaOverrides(projectPath, cfg, object, before, rows, mode); err != nil {
				return err
			}
		}
		after, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", err)
		}
		if positiveUIInt(after["defaultLimit"]) != positiveUIInt(limit) || truthyAny(after["includeSelfCreated"]) != truthyAny(include) {
			return fmt.Errorf("market_sea_readback_mismatch: default limit state differs")
		}
		if err := verifyUIMarketSeaOverrides(after, patch); err != nil {
			return err
		}
		return printJSON(stdout, uiMarketSeaWriteResult(after))
	case "upsertLimit", "upsert-limit":
		if len(args) != 2 || positiveUIInt(args[1]) <= 0 {
			return fmt.Errorf("cloudcc upsertLimit marketSea <projectPath> <Account|Lead> <user-selector> <limit>")
		}
		before, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return err
		}
		userID, err := uiMarketSeaResolveUser(projectPath, cfg, object, args[0])
		if err != nil {
			return err
		}
		matches := marketSeaOverrideMatches(before, userID)
		if len(matches) > 1 {
			return fmt.Errorf("market_sea_limit_duplicate: user has duplicate override rows")
		}
		id := ""
		if len(matches) == 1 {
			id = fmt.Sprint(matches[0]["rowId"])
		}
		var ignored map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaLimitsPath+"/saveUserListmaximumofrecords", map[string]any{"objid": object, "id": id, "userids": userID, "maxcount": positiveUIInt(args[1])}, &ignored); err != nil {
			return err
		}
		after, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", err)
		}
		matches = marketSeaOverrideMatches(after, userID)
		if len(matches) != 1 || positiveUIInt(matches[0]["limit"]) != positiveUIInt(args[1]) {
			return fmt.Errorf("market_sea_readback_mismatch: user override is not unique")
		}
		return printJSON(stdout, uiMarketSeaWriteResult(after))
	case "deleteLimit", "delete-limit":
		if len(args) != 1 {
			return fmt.Errorf("cloudcc deleteLimit marketSea <projectPath> <Account|Lead> <user-selector>")
		}
		before, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return err
		}
		matches := marketSeaOverrideMatches(before, args[0])
		if len(matches) != 1 {
			return fmt.Errorf("market_sea_limit_not_unique: expected exactly one user override")
		}
		var ignored map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaLimitsPath+"/delUserListmaximumofrecords", map[string]any{"id": matches[0]["rowId"]}, &ignored); err != nil {
			return err
		}
		after, err := uiMarketSeaLimits(projectPath, cfg, object)
		if err != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", err)
		}
		if len(marketSeaOverrideMatches(after, args[0])) != 0 {
			return fmt.Errorf("market_sea_readback_mismatch: deleted override still exists")
		}
		return printJSON(stdout, uiMarketSeaWriteResult(after))
	case "setSwitch", "set-switch":
		if len(args) != 1 {
			return fmt.Errorf("cloudcc setSwitch marketSea <projectPath> <Account|Lead> <true|false>")
		}
		enabled, err := strconv.ParseBool(strings.TrimSpace(args[0]))
		if err != nil {
			return fmt.Errorf("enabled must be true or false")
		}
		if err := uiMarketSeaSetSwitch(cfg, object, enabled); err != nil {
			return err
		}
		state, err := uiMarketSeaSwitch(cfg, object)
		if err != nil {
			return fmt.Errorf("market_sea_submitted_readback_failed: %w", err)
		}
		if state["enabled"] != enabled {
			return fmt.Errorf("market_sea_readback_mismatch: switch state differs")
		}
		return printJSON(stdout, uiMarketSeaWriteResult(state))
	}
	return fmt.Errorf("unsupported marketSea write action: %s", action)
}

func marketSeaObject(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "account", "001":
		return "account", nil
	case "lead", "004":
		return "lead", nil
	}
	return "", fmt.Errorf("market_sea_object_unsupported: only Account and Lead are supported")
}
func marketSeaPost(projectPath string, cfg config.Config, path string, body map[string]any, response *map[string]any) error {
	if err := postClassResponse(projectPath, cfg, "setup", path, body, response); err != nil {
		return err
	}
	if *response == nil {
		return fmt.Errorf("market_sea_setup_response_invalid: empty response")
	}
	if ok, exists := (*response)["result"].(bool); exists && !ok {
		return fmt.Errorf("market_sea_setup_rejected: %v", firstAny((*response)["returnInfo"], (*response)["message"], "request rejected"))
	}
	return nil
}
func marketSeaData(response map[string]any) any {
	if data, ok := response["data"]; ok {
		return data
	}
	return response
}
func uiMarketSeaList(projectPath string, cfg config.Config, object string) ([]map[string]any, error) {
	var response map[string]any
	if err := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/groupList", map[string]any{"type": object}, &response); err != nil {
		return nil, err
	}
	return anyMaps(marketSeaData(response)), nil
}
func filterMarketSeaRows(rows []map[string]any, filter string) []map[string]any {
	filter = strings.ToLower(filter)
	if filter == "" {
		return rows
	}
	out := []map[string]any{}
	for _, r := range rows {
		if strings.Contains(strings.ToLower(fmt.Sprint(r["id"])+" "+fmt.Sprint(r["name"])), filter) {
			out = append(out, r)
		}
	}
	return out
}

func requireUniqueUIMarketSeaName(projectPath string, cfg config.Config, object, name, excludedID string) error {
	name = strings.TrimSpace(name)
	if name == "" || name == "<nil>" {
		return fmt.Errorf("market_sea_spec_invalid: name is required")
	}
	rows, err := uiMarketSeaList(projectPath, cfg, object)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if strings.EqualFold(strings.TrimSpace(fmt.Sprint(row["name"])), name) &&
			!strings.EqualFold(strings.TrimSpace(fmt.Sprint(row["id"])), strings.TrimSpace(excludedID)) {
			return fmt.Errorf("market_sea_name_duplicate: public-pool name already exists: %s", name)
		}
	}
	return nil
}
func uiMarketSeaDetail(projectPath string, cfg config.Config, object, selector string) (map[string]any, error) {
	rows, err := uiMarketSeaList(projectPath, cfg, object)
	if err != nil {
		return nil, err
	}
	matches := filterMarketSeaRows(rows, "")
	exact := []map[string]any{}
	for _, r := range matches {
		if strings.EqualFold(fmt.Sprint(r["id"]), selector) || strings.EqualFold(fmt.Sprint(r["name"]), selector) {
			exact = append(exact, r)
		}
	}
	if len(exact) != 1 {
		return nil, fmt.Errorf("market_sea_selector_not_unique: selector matched %d pools", len(exact))
	}
	var response map[string]any
	if err := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/edit", map[string]any{"type": object, "id": exact[0]["id"]}, &response); err != nil {
		return nil, err
	}
	return normalizeMarketSeaDetail(response, object), nil
}

func normalizeMarketSeaDetail(response map[string]any, object string) map[string]any {
	data, _ := marketSeaData(response).(map[string]any)
	roots := anyMaps(data["marketseas"])
	root := map[string]any{}
	if len(roots) > 0 {
		root = roots[0]
	}
	rules := map[string]any{"noFollowAfterClaimDays": root["notfollowdays"], "noFollowAfterLastActivityDays": root["nextnotfollowdays"], "recycleReminderDays": root["recyclereminddays"], "recycleSelfCreated": truthyAny(root["isrecyclecreatebyself"])}
	if object == "lead" {
		rules["noConversionAfterClaimDays"] = root["getnoconversiondays"]
	} else {
		rules["noOpportunityAfterClaimDays"] = root["noopportunitydays"]
		rules["noWonOpportunityAfterClaimDays"] = root["notwinopportunitydays"]
	}
	return map[string]any{"domain": "market-seas", "provider": "uiapi", "object": object, "id": root["id"], "name": root["name"], "allowSelfClaim": truthyAny(root["isgetbyself"]), "autoRecycleEnabled": truthyAny(root["isautorecycle"]), "recycleRules": rules, "managersMayChangePool": truthyAny(root["iseditseabymanager"]), "allowTransferFromOtherPools": truthyAny(root["istoseafromother"]), "managers": idsFromRows(data["selectedmanmemberList"]), "members": idsFromRows(data["selectedmemberList"]), "managerFields": idsFromRows(data["selectedFieldList"]), "memberFields": idsFromRows(data["selectedMemberfieldFieldList"])}
}
func idsFromRows(value any) []string {
	out := []string{}
	for _, r := range anyMaps(value) {
		id := strings.TrimSpace(fmt.Sprint(firstAny(r["id"], r["userid"], r["fieldid"])))
		if id != "" && id != "<nil>" {
			out = append(out, id)
		}
	}
	return out
}
func normalizeMarketSeaCandidates(response map[string]any, object, kind, filter string) map[string]any {
	data, _ := marketSeaData(response).(map[string]any)
	rows := []map[string]any{}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "users" || kind == "members" {
		kind = "users"
		rows = append(rows, anyMaps(data["unselectedmanmemberList"])...)
		rows = append(rows, anyMaps(data["selectedmanmemberList"])...)
	} else if kind == "fields" {
		rows = append(rows, anyMaps(data["unselectedFieldList"])...)
		rows = append(rows, anyMaps(data["selectedFieldList"])...)
	}
	if filter != "" {
		f := strings.ToLower(filter)
		next := []map[string]any{}
		for _, r := range rows {
			if strings.Contains(strings.ToLower(fmt.Sprint(r)), f) {
				next = append(next, r)
			}
		}
		rows = next
	}
	return map[string]any{"domain": "market-seas", "provider": "uiapi", "object": object, "kind": kind, "candidates": rows, "count": len(rows)}
}

func uiMarketSeaSavePayload(object, id string, before, mapPatch map[string]any) (map[string]any, error) {
	allowed := map[string]bool{"name": true, "allowSelfClaim": true, "autoRecycleEnabled": true,
		"recycleRules": true, "managersMayChangePool": true, "allowTransferFromOtherPools": true,
		"managers": true, "members": true, "managerFields": true, "memberFields": true}
	for key := range mapPatch {
		if !allowed[key] {
			return nil, fmt.Errorf("market_sea_spec_invalid: unknown or server-managed field %s", key)
		}
	}
	state := map[string]any{}
	for k, v := range before {
		state[k] = v
	}
	for k, v := range mapPatch {
		if k == "recycleRules" {
			merged := map[string]any{}
			if existing, ok := state[k].(map[string]any); ok {
				for field, value := range existing {
					merged[field] = value
				}
			}
			patch, ok := v.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("market_sea_spec_invalid: recycleRules must be an object")
			}
			for field, value := range patch {
				merged[field] = value
			}
			state[k] = merged
		} else {
			state[k] = v
		}
	}
	name := strings.TrimSpace(fmt.Sprint(state["name"]))
	if name == "" || name == "<nil>" || utf8.RuneCountInString(name) > 255 {
		return nil, fmt.Errorf("market_sea_spec_invalid: name must contain 1 to 255 characters")
	}
	for _, key := range []string{"allowSelfClaim", "autoRecycleEnabled", "managersMayChangePool", "allowTransferFromOtherPools"} {
		if _, ok := state[key].(bool); !ok {
			return nil, fmt.Errorf("market_sea_spec_invalid: %s must be a boolean", key)
		}
	}
	managersList, e := marketSeaStringArray(state, "managers", 1, -1)
	if e != nil {
		return nil, e
	}
	membersList, e := marketSeaStringArray(state, "members", 0, -1)
	if e != nil {
		return nil, e
	}
	managerFields, e := marketSeaStringArray(state, "managerFields", 1, 15)
	if e != nil {
		return nil, e
	}
	memberFields, e := marketSeaStringArray(state, "memberFields", 1, 15)
	if e != nil {
		return nil, e
	}
	managerSet := stringSet(managersList)
	for _, member := range membersList {
		if managerSet[strings.ToLower(member)] {
			return nil, fmt.Errorf("market_sea_spec_invalid: a user cannot be both manager and normal member")
		}
	}
	rules, ok := state["recycleRules"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("market_sea_spec_invalid: recycleRules must be an object")
	}
	if err := validateUIMarketSeaRules(object, truthyAny(state["autoRecycleEnabled"]), rules); err != nil {
		return nil, err
	}
	payload := map[string]any{"type": object, "objid": object, "id": id, "name": name, "isgetbyself": bitAny(state["allowSelfClaim"]), "isautorecycle": bitAny(state["autoRecycleEnabled"]), "isrecyclecreatebyself": bitAny(rules["recycleSelfCreated"]), "iseditseabymanager": bitAny(state["managersMayChangePool"]), "istoseafromother": bitAny(state["allowTransferFromOtherPools"]), "notfollowdays": numberString(rules["noFollowAfterClaimDays"]), "nextnotfollowdays": numberString(rules["noFollowAfterLastActivityDays"]), "recyclereminddays": numberString(rules["recycleReminderDays"]), "getnoconversiondays": numberString(rules["noConversionAfterClaimDays"]), "noopportunitydays": numberString(rules["noOpportunityAfterClaimDays"]), "notwinopportunitydays": numberString(rules["noWonOpportunityAfterClaimDays"]), "rightmanmemberselectorfield": strings.Join(managersList, ","), "rightmemberselectorfield": strings.Join(membersList, ","), "rightselectorfield": strings.Join(managerFields, ","), "rightmemberfieldselectorfield": strings.Join(memberFields, ",")}
	return payload, nil
}

func marketSeaStringArray(state map[string]any, key string, min, max int) ([]string, error) {
	var values []string
	switch raw := state[key].(type) {
	case []string:
		values = append(values, raw...)
	case []any:
		for _, value := range raw {
			text, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf("market_sea_spec_invalid: %s must contain string selectors", key)
			}
			values = append(values, text)
		}
	default:
		return nil, fmt.Errorf("market_sea_spec_invalid: %s must be an array", key)
	}
	if len(values) < min || (max >= 0 && len(values) > max) {
		if max < 0 {
			return nil, fmt.Errorf("market_sea_spec_invalid: %s must contain at least %d items", key, min)
		}
		return nil, fmt.Errorf("market_sea_spec_invalid: %s must contain %d to %d items", key, min, max)
	}
	seen := map[string]bool{}
	for index, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[strings.ToLower(value)] {
			return nil, fmt.Errorf("market_sea_spec_invalid: %s contains a blank or duplicate selector", key)
		}
		seen[strings.ToLower(value)] = true
		values[index] = value
	}
	return values, nil
}

func stringSet(values []string) map[string]bool {
	result := map[string]bool{}
	for _, value := range values {
		result[strings.ToLower(strings.TrimSpace(value))] = true
	}
	return result
}

func validateUIMarketSeaRules(object string, auto bool, rules map[string]any) error {
	allowed := map[string]bool{"noFollowAfterClaimDays": true, "noFollowAfterLastActivityDays": true,
		"recycleReminderDays": true, "recycleSelfCreated": true}
	if object == "lead" {
		allowed["noConversionAfterClaimDays"] = true
	} else {
		allowed["noOpportunityAfterClaimDays"] = true
		allowed["noWonOpportunityAfterClaimDays"] = true
	}
	values := map[string]int{}
	for key, raw := range rules {
		if !allowed[key] {
			return fmt.Errorf("market_sea_spec_invalid: unsupported recycle rule %s for %s", key, object)
		}
		if key == "recycleSelfCreated" {
			if _, ok := raw.(bool); !ok {
				return fmt.Errorf("market_sea_spec_invalid: recycleSelfCreated must be a boolean")
			}
			continue
		}
		value, ok := nonNegativeUIInt(raw)
		if !ok {
			return fmt.Errorf("market_sea_spec_invalid: %s must be null or a non-negative integer", key)
		}
		values[key] = value
	}
	thresholds := []int{values["noFollowAfterClaimDays"], values["noFollowAfterLastActivityDays"]}
	if object == "lead" {
		thresholds = append(thresholds, values["noConversionAfterClaimDays"])
	} else {
		thresholds = append(thresholds, values["noOpportunityAfterClaimDays"], values["noWonOpportunityAfterClaimDays"])
	}
	hasPositive := false
	for _, value := range thresholds {
		if value > 0 {
			hasPositive = true
		}
	}
	if auto && !hasPositive {
		return fmt.Errorf("market_sea_spec_invalid: auto recycle requires a positive threshold")
	}
	claim, last, reminder := values["noFollowAfterClaimDays"], values["noFollowAfterLastActivityDays"], values["recycleReminderDays"]
	if claim > 0 && last > 0 && last < claim {
		return fmt.Errorf("market_sea_spec_invalid: last-activity threshold must not precede claim threshold")
	}
	for _, value := range thresholds {
		if reminder > 0 && value > 0 && reminder >= value {
			return fmt.Errorf("market_sea_spec_invalid: reminder must be less than every enabled threshold")
		}
	}
	if object == "lead" && claim > 0 && values["noConversionAfterClaimDays"] > 0 && values["noConversionAfterClaimDays"] <= claim {
		return fmt.Errorf("market_sea_spec_invalid: conversion threshold must be greater than claim threshold")
	}
	if object == "account" {
		opportunity, won := values["noOpportunityAfterClaimDays"], values["noWonOpportunityAfterClaimDays"]
		if claim > 0 && opportunity > 0 && opportunity <= claim {
			return fmt.Errorf("market_sea_spec_invalid: opportunity threshold must be greater than claim threshold")
		}
		if opportunity > 0 && won > 0 && won <= opportunity {
			return fmt.Errorf("market_sea_spec_invalid: won-opportunity threshold must be greater than opportunity threshold")
		}
	}
	return nil
}

func nonNegativeUIInt(value any) (int, bool) {
	if value == nil {
		return 0, true
	}
	switch number := value.(type) {
	case float64:
		if number < 0 || math.Trunc(number) != number || number > math.MaxInt {
			return 0, false
		}
		return int(number), true
	case int:
		return number, number >= 0
	case int64:
		return int(number), number >= 0 && number <= math.MaxInt
	default:
		return 0, false
	}
}

func verifyUIMarketSeaState(actual, payload map[string]any) error {
	if strings.TrimSpace(fmt.Sprint(actual["id"])) == "" || strings.TrimSpace(fmt.Sprint(actual["id"])) == "<nil>" {
		return fmt.Errorf("market_sea_readback_mismatch: readback omitted the pool id")
	}
	if strings.TrimSpace(fmt.Sprint(actual["name"])) != strings.TrimSpace(fmt.Sprint(payload["name"])) {
		return fmt.Errorf("market_sea_readback_mismatch: pool name differs")
	}
	for actualKey, payloadKey := range map[string]string{
		"allowSelfClaim": "isgetbyself", "autoRecycleEnabled": "isautorecycle",
		"managersMayChangePool": "iseditseabymanager", "allowTransferFromOtherPools": "istoseafromother"} {
		if truthyAny(actual[actualKey]) != truthyAny(payload[payloadKey]) {
			return fmt.Errorf("market_sea_readback_mismatch: %s differs", actualKey)
		}
	}
	rules, _ := actual["recycleRules"].(map[string]any)
	for rule, payloadKey := range map[string]string{
		"noFollowAfterClaimDays": "notfollowdays", "noFollowAfterLastActivityDays": "nextnotfollowdays",
		"recycleReminderDays": "recyclereminddays", "noConversionAfterClaimDays": "getnoconversiondays",
		"noOpportunityAfterClaimDays": "noopportunitydays", "noWonOpportunityAfterClaimDays": "notwinopportunitydays"} {
		if expected := numberString(payload[payloadKey]); expected != "" && numberString(rules[rule]) != expected {
			return fmt.Errorf("market_sea_readback_mismatch: recycle rule %s differs", rule)
		}
	}
	if truthyAny(rules["recycleSelfCreated"]) != truthyAny(payload["isrecyclecreatebyself"]) {
		return fmt.Errorf("market_sea_readback_mismatch: recycleSelfCreated differs")
	}
	checks := []struct {
		key, payloadKey string
		ordered         bool
	}{
		{"managers", "rightmanmemberselectorfield", false}, {"members", "rightmemberselectorfield", false},
		{"managerFields", "rightselectorfield", true}, {"memberFields", "rightmemberfieldselectorfield", true},
	}
	for _, check := range checks {
		actualValues, err := marketSeaStringArray(actual, check.key, 0, -1)
		if err != nil {
			return fmt.Errorf("market_sea_readback_mismatch: %s", check.key)
		}
		expectedValues := splitMarketSeaCSV(fmt.Sprint(payload[check.payloadKey]))
		if !sameMarketSeaStrings(actualValues, expectedValues, check.ordered) {
			return fmt.Errorf("market_sea_readback_mismatch: %s differs", check.key)
		}
	}
	return nil
}

func splitMarketSeaCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}

func sameMarketSeaStrings(left, right []string, ordered bool) bool {
	if len(left) != len(right) {
		return false
	}
	leftCopy, rightCopy := append([]string(nil), left...), append([]string(nil), right...)
	if !ordered {
		sort.Slice(leftCopy, func(i, j int) bool { return strings.ToLower(leftCopy[i]) < strings.ToLower(leftCopy[j]) })
		sort.Slice(rightCopy, func(i, j int) bool { return strings.ToLower(rightCopy[i]) < strings.ToLower(rightCopy[j]) })
	}
	for index := range leftCopy {
		if !strings.EqualFold(leftCopy[index], rightCopy[index]) {
			return false
		}
	}
	return true
}

func verifyUIMarketSeaOverrides(actual, patch map[string]any) error {
	raw, exists := patch["overrides"]
	if !exists {
		return nil
	}
	rows, ok := raw.([]any)
	if !ok {
		return fmt.Errorf("market_sea_limit_invalid: overrides must be an array")
	}
	mode := strings.TrimSpace(fmt.Sprint(firstAny(patch["overridesMode"], "merge")))
	if mode == "replace" && len(anyMaps(actual["overrides"])) != len(rows) {
		return fmt.Errorf("market_sea_readback_mismatch: replacement override count differs")
	}
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			return fmt.Errorf("market_sea_limit_invalid: every override must be an object")
		}
		matches := marketSeaOverrideMatches(actual, strings.TrimSpace(fmt.Sprint(firstAny(row["userId"], row["user"]))))
		if len(matches) != 1 || positiveUIInt(matches[0]["limit"]) != positiveUIInt(row["limit"]) {
			return fmt.Errorf("market_sea_readback_mismatch: user override differs")
		}
	}
	return nil
}
func bitAny(v any) string {
	if truthyAny(v) {
		return "1"
	}
	return "0"
}
func numberString(v any) string {
	if v == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "<nil>" {
		return ""
	}
	return s
}

func uiMarketSeaLimits(projectPath string, cfg config.Config, object string) (map[string]any, error) {
	var response map[string]any
	if err := marketSeaPost(projectPath, cfg, marketSeaLimitsPath+"/getMarketseaSetUp", map[string]any{"objid": object}, &response); err != nil {
		return nil, err
	}
	data, _ := marketSeaData(response).(map[string]any)
	overrides := []map[string]any{}
	seen := map[string]bool{}
	for _, r := range anyMaps(data["marketseaUserNumSet"]) {
		user := strings.TrimSpace(fmt.Sprint(firstAny(r["userid"], r["userId"])))
		if seen[strings.ToLower(user)] {
			return nil, fmt.Errorf("market_sea_limit_duplicate: duplicate user override %s", user)
		}
		seen[strings.ToLower(user)] = true
		overrides = append(overrides, map[string]any{"rowId": r["id"], "userId": user, "userLabel": firstAny(r["userName"], r["username"]), "limit": positiveUIInt(firstAny(r["maximumofrecords"], r["maxcount"]))})
	}
	sort.Slice(overrides, func(i, j int) bool { return fmt.Sprint(overrides[i]["userId"]) < fmt.Sprint(overrides[j]["userId"]) })
	return map[string]any{"domain": "market-seas", "provider": "uiapi", "object": object, "defaultLimit": positiveUIInt(data["maximumofrecords"]), "includeSelfCreated": truthyAny(data["iscontainsselfrecord"]), "overrides": overrides}, nil
}
func marketSeaOverrideMatches(state map[string]any, selector string) []map[string]any {
	out := []map[string]any{}
	for _, r := range anyMaps(state["overrides"]) {
		if strings.EqualFold(fmt.Sprint(r["userId"]), selector) || strings.EqualFold(fmt.Sprint(r["userLabel"]), selector) {
			out = append(out, r)
		}
	}
	return out
}
func uiMarketSeaResolveUser(projectPath string, cfg config.Config, object, selector string) (string, error) {
	var response map[string]any
	if err := marketSeaPost(projectPath, cfg, marketSeaSetupPath+"/newMksea", map[string]any{"type": object}, &response); err != nil {
		return "", err
	}
	data, _ := marketSeaData(response).(map[string]any)
	matches := map[string]bool{}
	for _, key := range []string{"unselectedmanmemberList", "selectedmanmemberList", "unselectedmemberList", "selectedmemberList"} {
		for _, row := range anyMaps(data[key]) {
			id := strings.TrimSpace(fmt.Sprint(firstAny(row["id"], row["userid"], row["userId"])))
			name := strings.TrimSpace(fmt.Sprint(firstAny(row["name"], row["userName"], row["label"])))
			if id != "" && (strings.EqualFold(id, selector) || strings.EqualFold(name, selector)) {
				matches[id] = true
			}
		}
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("market_sea_user_not_candidate: selector matched %d active users", len(matches))
	}
	for id := range matches {
		return id, nil
	}
	return "", fmt.Errorf("market_sea_user_not_candidate")
}
func applyUIMarketSeaOverrides(projectPath string, cfg config.Config, object string, before map[string]any, rows []any, mode string) error {
	desired := map[string]int{}
	if mode == "merge" {
		for _, row := range anyMaps(before["overrides"]) {
			desired[strings.TrimSpace(fmt.Sprint(row["userId"]))] = positiveUIInt(row["limit"])
		}
	}
	seen := map[string]bool{}
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("market_sea_limit_invalid: every override must be an object")
		}
		selector := strings.TrimSpace(fmt.Sprint(firstAny(row["userId"], row["user"])))
		limit := positiveUIInt(row["limit"])
		if selector == "" || selector == "<nil>" || limit <= 0 {
			return fmt.Errorf("market_sea_limit_invalid: every override requires user and positive limit")
		}
		userID := strings.TrimSpace(fmt.Sprint(row["userId"]))
		if userID == "" || userID == "<nil>" {
			var err error
			userID, err = uiMarketSeaResolveUser(projectPath, cfg, object, selector)
			if err != nil {
				return err
			}
		}
		if seen[userID] {
			return fmt.Errorf("market_sea_limit_duplicate: overrides contains duplicate user %s", userID)
		}
		seen[userID] = true
		desired[userID] = limit
	}
	existing := map[string]map[string]any{}
	for _, row := range anyMaps(before["overrides"]) {
		id := strings.TrimSpace(fmt.Sprint(row["userId"]))
		if _, duplicate := existing[id]; duplicate {
			return fmt.Errorf("market_sea_limit_duplicate: user has duplicate override rows")
		}
		existing[id] = row
	}
	if mode == "replace" {
		for userID, row := range existing {
			if _, keep := desired[userID]; !keep {
				var ignored map[string]any
				if err := marketSeaPost(projectPath, cfg, marketSeaLimitsPath+"/delUserListmaximumofrecords", map[string]any{"id": row["rowId"]}, &ignored); err != nil {
					return err
				}
			}
		}
	}
	for userID, limit := range desired {
		row := existing[userID]
		id := ""
		if row != nil && positiveUIInt(row["limit"]) == limit {
			continue
		}
		if row != nil {
			id = fmt.Sprint(row["rowId"])
		}
		var ignored map[string]any
		if err := marketSeaPost(projectPath, cfg, marketSeaLimitsPath+"/saveUserListmaximumofrecords", map[string]any{"objid": object, "id": id, "userids": userID, "maxcount": limit}, &ignored); err != nil {
			return err
		}
	}
	return nil
}

func prepareUIMarketSeaOverrides(projectPath string, cfg config.Config, object string, rows []any) ([]any, error) {
	prepared := make([]any, 0, len(rows))
	seen := map[string]bool{}
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("market_sea_limit_invalid: every override must be an object")
		}
		selector := strings.TrimSpace(fmt.Sprint(row["user"]))
		limit := positiveUIInt(row["limit"])
		if selector == "" || selector == "<nil>" || limit <= 0 {
			return nil, fmt.Errorf("market_sea_limit_invalid: every override requires user and positive limit")
		}
		userID, err := uiMarketSeaResolveUser(projectPath, cfg, object, selector)
		if err != nil {
			return nil, err
		}
		key := strings.ToLower(userID)
		if seen[key] {
			return nil, fmt.Errorf("market_sea_limit_duplicate: overrides contains duplicate user %s", userID)
		}
		seen[key] = true
		prepared = append(prepared, map[string]any{"userId": userID, "limit": limit})
	}
	return prepared, nil
}
func positiveUIInt(v any) int { n, _ := strconv.Atoi(strings.TrimSpace(fmt.Sprint(v))); return n }

func uiMarketSeaSwitch(cfg config.Config, object string) (map[string]any, error) {
	var response map[string]any
	if err := marketSeaSwitchPost(cfg, "/api/marketseaSwitch/getMarketseaSwitchState", map[string]any{}, &response); err != nil {
		return nil, err
	}
	data := marketSeaData(response)
	enabled := false
	if m, ok := data.(map[string]any); ok {
		enabled = truthyAny(firstAny(m[object], m["isMarketseaState"], m["enabled"]))
	}
	for _, row := range anyMaps(data) {
		if strings.EqualFold(strings.TrimSpace(fmt.Sprint(firstAny(row["objid"], row["obj"]))), object) {
			enabled = truthyAny(firstAny(row["marketseaState"], row["enabled"]))
		}
	}
	return map[string]any{"domain": "market-seas", "provider": "uiapi", "object": object, "enabled": enabled, "jobRegistrationEffect": "mayPersistUntilNextRun"}, nil
}
func uiMarketSeaSetSwitch(cfg config.Config, object string, enabled bool) error {
	var response map[string]any
	return marketSeaSwitchPost(cfg, "/api/marketseaSwitch/setMarketseaSwitchState", map[string]any{"objid": object, "marketseaState": strconv.FormatBool(enabled)}, &response)
}
func marketSeaSwitchPost(cfg config.Config, path string, body map[string]any, response *map[string]any) error {
	if err := requireLightningRemote(cfg, "marketSea switch request"); err != nil {
		return err
	}
	binding := firstNonBlankString(strings.TrimSpace(os.Getenv("CLOUDCC_BINDING")), config.String(cfg, "binding"))
	if binding == "" {
		return fmt.Errorf("market_sea_binding_required: binding is required for switch operations")
	}
	if err := httpclient.New().PostRaw(postClassServiceBase(cfg, "setup")+path, body, map[string]string{"binding": binding}, response); err != nil {
		return err
	}
	if *response == nil {
		return fmt.Errorf("market_sea_setup_response_invalid: empty switch response")
	}
	if ok, exists := (*response)["result"].(bool); exists && !ok {
		return fmt.Errorf("market_sea_setup_rejected: %v", firstAny((*response)["returnInfo"], (*response)["message"], "request rejected"))
	}
	return nil
}
func uiMarketSeaWriteResult(state map[string]any) map[string]any {
	return map[string]any{"provider": "uiapi", "ledger": false, "rollback": false, "state": state}
}
func firstString(values []string, index int) string {
	if index < len(values) {
		return values[index]
	}
	return ""
}
