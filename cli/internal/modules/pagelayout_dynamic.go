package modules

import (
	"fmt"
	"io"
	"strings"

	"cloudcc-customization-expert-go/internal/config"
	"cloudcc-customization-expert-go/internal/dynamiclayout"
)

type dynamicActionKey struct{ main, second, kind string }
type nativeDynamicRule struct {
	main, second []map[string]any
	targets      map[dynamicActionKey][]string
	actions      []dynamicActionKey
}

func prepareNativeDynamicRule(body map[string]any) (nativeDynamicRule, error) {
	var plan nativeDynamicRule
	var err error
	if _, ok := body["dynamicLayouts"]; ok {
		return plan, fmt.Errorf("UIAPI create accepts one dynamic layout per request")
	}
	if dynamiclayout.Text(body, "layoutId") == "" {
		return plan, fmt.Errorf("layoutId is required")
	}
	plan.main, err = dynamiclayout.MainConditions(body)
	if err != nil {
		return plan, err
	}
	mainRefs := map[string]bool{}
	for _, row := range plan.main {
		if row["id"] == nil {
			row["id"] = row["mainConditionId"]
		}
		ref := dynamiclayout.Text(row, "id")
		if ref != "" {
			mainRefs[ref] = true
		}
	}
	plan.second, err = dynamiclayout.Rows(body, "secondConditions")
	if err != nil {
		return plan, err
	}
	secondOwners := map[string]string{}
	for i, row := range plan.second {
		path := fmt.Sprintf("secondConditions[%d]", i)
		parent := dynamiclayout.Text(row, "mainConditionId")
		if !mainRefs[parent] {
			return plan, fmt.Errorf("%s.mainConditionId must reference a main condition", path)
		}
		ref := dynamiclayout.Text(row, "id")
		if ref != "" {
			if _, ok := secondOwners[ref]; ok {
				return plan, fmt.Errorf("%s.id is duplicated", path)
			}
			secondOwners[ref] = parent
		}
		if err := dynamiclayout.Sequence(row, path, i+1); err != nil {
			return plan, err
		}
		fields, err := dynamiclayout.Rows(row, "fields")
		if err != nil {
			return plan, err
		}
		for j, field := range fields {
			if err := dynamiclayout.Condition(field, fmt.Sprintf("%s.fields[%d]", path, j), j+1); err != nil {
				return plan, err
			}
		}
	}
	actions, err := dynamiclayout.Rows(body, "actions")
	if err != nil {
		return plan, err
	}
	plan.targets = map[dynamicActionKey][]string{}
	for i, row := range actions {
		key := dynamicActionKey{dynamiclayout.Text(row, "mainConditionId"), dynamiclayout.Text(row, "secondConditionId"), dynamiclayout.Text(row, "type")}
		if !mainRefs[key.main] || (key.second != "" && secondOwners[key.second] != key.main) {
			return plan, fmt.Errorf("actions[%d] must reference conditions in the same branch", i)
		}
		if key.kind == "" {
			return plan, fmt.Errorf("actions[%d].type is required", i)
		}
		targets := firstNonBlankString(dynamiclayout.Text(row, "ids"), dynamiclayout.Text(row, "targetIds"), dynamiclayout.Text(row, "targetId"), dynamiclayout.Text(row, "fieldId"), dynamiclayout.Text(row, "sectionId"))
		if _, exists := plan.targets[key]; !exists {
			plan.actions = append(plan.actions, key)
		}
		for _, id := range strings.Split(targets, ",") {
			id = strings.TrimSpace(id)
			if id == "" {
				return plan, fmt.Errorf("actions[%d] requires a target", i)
			}
			plan.targets[key] = append(plan.targets[key], id)
		}
	}
	return plan, nil
}

func createNativeDynamicLayout(out io.Writer, project string, cfg config.Config, body map[string]any) error {
	plan, err := prepareNativeDynamicRule(body)
	if err != nil {
		return err
	}
	call := func(operation string, request map[string]any) (map[string]any, error) {
		var response map[string]any
		if err := postClassResponse(project, cfg, "setup", "/api/dynamicPageLayout/"+operation, request, &response); err != nil {
			return nil, fmt.Errorf("%s: %w", operation, err)
		}
		if response["result"] != true {
			return nil, fmt.Errorf("%s: %s", operation, firstNonBlankString(cloudCCResponseFailure(response), "missing successful Setup result"))
		}
		if failure := cloudCCResponseFailure(response); failure != "" {
			return nil, fmt.Errorf("%s: %s", operation, failure)
		}
		return response, nil
	}
	active := fmt.Sprint(firstAny(body["isActive"], "true"))
	switch active {
	case "1":
		active = "true"
	case "0":
		active = "false"
	case "true", "false":
	default:
		return fmt.Errorf("isActive must be true or false")
	}
	compound := len(plan.main) > 1 || len(plan.actions) > 0 || len(plan.second) > 0
	root := map[string]any{
		"isActive": active, "name": body["name"], "layoutId": body["layoutId"],
		"descreption":  firstAny(body["descreption"], body["description"]),
		"pc_or_mobile": firstAny(body["pc_or_mobile"], body["pcOrMobile"], "pc"),
	}
	if compound {
		root["isActive"] = "false"
	}

	for _, key := range []string{"fieldId", "operator", "value", "seq"} {
		root[key] = plan.main[0][key]
	}
	created, err := call("add", root)
	if err != nil {
		return fmt.Errorf("dynamic layout creation: %w; check the layout list before retrying", err)
	}
	data, _ := created["data"].(map[string]any)
	id := dynamiclayout.Text(data, "id")
	if id == "" {
		return fmt.Errorf("add returned no rule ID; check the layout list before retrying")
	}
	if !compound {
		return printJSON(out, created)
	}
	rollback := func(cause error) error {
		_, delErr := call("deleteDynamicLayout", map[string]any{"id": id})
		if delErr != nil {
			return fmt.Errorf("dynamic layout %s partially created: %w; cleanup failed: %v; inspect before retrying", id, cause, delErr)
		}
		return fmt.Errorf("dynamic layout %s creation failed and was rolled back: %w", id, cause)
	}
	detail, err := call("queryDynamicPageLayout", map[string]any{"dynamicId": id})
	if err != nil {
		return rollback(err)
	}
	data, _ = detail["data"].(map[string]any)
	rows, err := dynamiclayout.Rows(data, "mainConditions")
	if err != nil || len(rows) != 1 || dynamiclayout.Text(rows[0], "id") == "" || dynamiclayout.Text(data, "id") != id {
		return rollback(fmt.Errorf("could not resolve the first main condition"))
	}
	ids := map[string]string{dynamiclayout.Text(plan.main[0], "id"): dynamiclayout.Text(rows[0], "id")}
	save := func(operation string, row map[string]any) (string, error) {
		response, err := call(operation, row)
		if err != nil {
			return "", err
		}
		data, _ := response["data"].(map[string]any)
		result := dynamiclayout.Text(data, "id")
		if result == "" {
			return "", fmt.Errorf("%s returned no condition ID", operation)
		}
		return result, nil
	}
	for _, row := range plan.main[1:] {
		saved, err := save("saveMainCondition", map[string]any{"dynamicId": id, "fieldId": row["fieldId"], "operator": row["operator"], "value": row["value"], "seq": row["seq"]})
		if err != nil {
			return rollback(err)
		}
		ids[dynamiclayout.Text(row, "id")] = saved
	}
	seconds := map[string]string{}
	for _, row := range plan.second {
		saved, err := save("saveSecondCondition", map[string]any{"mainConditionId": ids[dynamiclayout.Text(row, "mainConditionId")], "label": row["label"], "seq": row["seq"], "fields": row["fields"]})
		if err != nil {
			return rollback(err)
		}
		if ref := dynamiclayout.Text(row, "id"); ref != "" {
			seconds[ref] = saved
		}
	}
	for _, key := range plan.actions {
		_, err := call("saveAction", map[string]any{"mainConditionId": ids[key.main], "secondConditionId": seconds[key.second], "type": key.kind, "ids": strings.Join(plan.targets[key], ",")})
		if err != nil {
			return rollback(err)
		}
	}
	if active == "true" {
		if _, err := call("editDynamic", map[string]any{"id": id, "isActive": active}); err != nil {
			return rollback(err)
		}
	}
	return printJSON(out, created)
}
