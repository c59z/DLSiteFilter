package catalog

import "regexp"

const idPattern = `^RJ(?:\d{8}|\d{6})$`

var workID = regexp.MustCompile(idPattern)

// 按原版 FastAPI 的字段和索引返回全部错误。
type validationIssue struct {
	Type     string            `json:"type"`
	Location []any             `json:"loc"`
	Message  string            `json:"msg"`
	Input    *string           `json:"input"`
	Context  map[string]string `json:"ctx,omitempty"`
}

func validateIDs(ids []string) []validationIssue {
	if len(ids) == 0 {
		return []validationIssue{{
			Type:     "missing",
			Location: []any{"query", "rj_id"},
			Message:  "Field required",
		}}
	}
	var issues []validationIssue
	for i, id := range ids {
		if workID.MatchString(id) {
			continue
		}
		issues = append(issues, validationIssue{
			Type:     "string_pattern_mismatch",
			Location: []any{"query", "rj_id", i},
			Message:  "String should match pattern '" + idPattern + "'",
			Input:    &id,
			Context:  map[string]string{"pattern": idPattern},
		})
	}
	return issues
}
