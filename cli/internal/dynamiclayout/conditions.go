// Package dynamiclayout prepares the condition representation shared by Setup and MSAPI.
package dynamiclayout

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// ParseBody keeps the literal comparison value for large numbers and raw percent-encoded text.
func ParseBody(input, label string) (map[string]any, error) {
	input = strings.TrimSpace(input)
	switch {
	case strings.HasPrefix(input, "@"):
		data, err := os.ReadFile(input[1:])
		if err != nil {
			return nil, err
		}
		input = string(data)
	case !strings.HasPrefix(input, "{"):
		decoded, err := url.PathUnescape(input)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		input = decoded
	}
	if !json.Valid([]byte(input)) {
		return nil, fmt.Errorf("%s requires a JSON object", label)
	}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	var row map[string]any
	if err := decoder.Decode(&row); err != nil || row == nil {
		return nil, fmt.Errorf("%s requires a JSON object", label)
	}
	return row, nil
}

func Text(row map[string]any, key string) string {
	v, _ := row[key].(string)
	return strings.TrimSpace(v)
}

func Rows(body map[string]any, key string) ([]map[string]any, error) {
	raw, exists := body[key]
	if !exists {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an array", key)
	}
	var rows []map[string]any
	for i, item := range list {
		row, ok := item.(map[string]any)
		if !ok || row == nil {
			return nil, fmt.Errorf("%s[%d] must be an object", key, i)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func Condition(row map[string]any, path string, seq int) error {
	if Text(row, "fieldId") == "" {
		row["fieldId"] = Text(row, "field")
	}
	for _, key := range []string{"fieldId", "operator"} {
		if Text(row, key) == "" {
			return fmt.Errorf("%s.%s is required", path, key)
		}
	}
	switch op := Text(row, "operator"); op {
	case "eq", "=":
		row["operator"] = "e"
	case "ne", "neq", "!=", "<>":
		row["operator"] = "n"
	case "lt", "<":
		row["operator"] = "l"
	case "gt", ">":
		row["operator"] = "g"
	case "lte", "<=":
		row["operator"] = "m"
	case "gte", ">=":
		row["operator"] = "h"
	case "e", "n", "l", "g", "m", "h", "c", "k", "s", "x", "u", "o":
		row["operator"] = op
	default:
		return fmt.Errorf("%s.operator is not a supported dynamic layout operator", path)
	}
	if row["compareEmpty"] == true {
		if row["value"] != "" || (row["operator"] != "e" && row["operator"] != "n") {
			return fmt.Errorf("%s.compareEmpty requires e or n and an explicit empty string value", path)
		}
		return Sequence(row, path, seq)
	}
	var value string
	switch v := row["value"].(type) {
	case string:
		value = v
	case bool:
		value = strconv.FormatBool(v)
	case json.Number:
		value = v.String()
	case float64:
		value = strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		var parts []string
		for _, item := range v {
			s, ok := item.(string)
			if !ok || strings.TrimSpace(s) == "" || strings.Contains(s, ",") {
				return fmt.Errorf("%s.value contains an invalid option", path)
			}
			parts = append(parts, s)
		}
		value = strings.Join(parts, ",")
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s.value requires a comparison value", path)
	}
	row["value"] = value
	return Sequence(row, path, seq)
}

func Sequence(row map[string]any, path string, seq int) error {
	if raw, ok := row["seq"]; ok {
		n, err := strconv.Atoi(fmt.Sprint(raw))
		if err != nil || n < 0 {
			return fmt.Errorf("%s.seq must be a non-negative integer", path)
		}
		seq = n
	}
	row["seq"] = strconv.Itoa(seq)
	return nil
}

func MainConditions(rule map[string]any) ([]map[string]any, error) {
	rows, err := Rows(rule, "mainConditions")
	if err != nil {
		return nil, err
	}
	var result []map[string]any
	var paths []string
	if raw, ok := rule["mainCondition"]; ok {
		row, ok := raw.(map[string]any)
		if !ok || row == nil {
			return nil, fmt.Errorf("mainCondition must be an object")
		}
		result = append(result, row)
		paths = append(paths, "mainCondition")
	}
	for i, row := range rows {
		result = append(result, row)
		paths = append(paths, fmt.Sprintf("mainConditions[%d]", i))
	}
	flat := map[string]any{}
	for _, key := range []string{"fieldId", "operator", "value"} {
		if v, ok := rule[key]; ok {
			flat[key] = v
		}
	}
	if len(flat) > 0 {
		if len(result) > 0 || rule["mainConditions"] != nil {
			return nil, fmt.Errorf("use either top-level fields or nested main conditions")
		}
		for _, key := range []string{"seq", "compareEmpty", "mainConditionId"} {
			if v, ok := rule[key]; ok {
				flat[key] = v
			}
		}
		result = append(result, flat)
		paths = append(paths, "mainCondition")
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("mainCondition is required to create a dynamic layout")
	}
	seen := map[string]bool{}
	var mainField string
	for i, row := range result {
		if err := Condition(row, paths[i], i+1); err != nil {
			return nil, err
		}
		field := Text(row, "fieldId")
		if i > 0 && mainField != field {
			return nil, fmt.Errorf("%s.fieldId must match the rule’s main field", paths[i])
		}
		mainField = field
		ref := Text(row, "id")
		if ref == "" {
			ref = Text(row, "mainConditionId")
		}
		if ref != "" && seen[ref] {
			return nil, fmt.Errorf("%s.id is duplicated", paths[i])
		}
		seen[ref] = true
	}
	return result, nil
}
