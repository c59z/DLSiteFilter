package similarity

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dlsitefilter/internal/domain/search"
	"dlsitefilter/internal/domain/similarity"
)

// 表单滑块和下拉框会把整数序列化成字符串。
type formInt int

func (n *formInt) UnmarshalJSON(data []byte) error {
	value := string(data)
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("expected integer")
	}
	*n = formInt(parsed)
	return nil
}

type searchRequest struct {
	search.Limits
	Genres         string  `json:"genres"`
	ReferenceID    *string `json:"rj_id"`
	Date           *string `json:"date"`
	Downloads      formInt `json:"dlcount"`
	Weight         formInt `json:"weight_func"`
	Ages           *string `json:"ages"`
	ExcludeLowRate *bool   `json:"excluded_low_rate"`
	Options        *string `json:"excluded_options"`
	Categories     *string `json:"categories"`
	Included       *string `json:"included_genres"`
	Excluded       *string `json:"excluded_genres"`
}

func defaultRequest() searchRequest {
	date, ages, options := "2000-01-01", "100", "AIG+AIP+GRO+MEN"
	excludeLowRate := true
	return searchRequest{
		Date:           &date,
		Ages:           &ages,
		Options:        &options,
		ExcludeLowRate: &excludeLowRate,
		Downloads:      50,
		Weight:         1,
	}
}

var (
	genresPattern     = regexp.MustCompile(`^[0-9]{3}(\+[0-9]{3}){0,9}$`)
	filterPattern     = regexp.MustCompile(`^[0-9]{3}(\+[0-9]{3}){0,4}$`)
	categoriesPattern = regexp.MustCompile(`^[A-Z0-9]{3}(\+[A-Z0-9]{3})*$`)
	optionsPattern    = regexp.MustCompile(`^(AIG|AIP|GRO|MEN)(\+(AIG|AIP|GRO|MEN))*$`)
	referencePattern  = regexp.MustCompile(`^RJ([0-9]{6}|[0-9]{8})$`)
	agesPattern       = regexp.MustCompile(`^[01]{3}$`)
)

func splitList(value *string) []string {
	if value == nil {
		return nil
	}
	var list []string
	seen := make(map[string]bool)
	for _, id := range strings.Split(*value, "+") {
		if !seen[id] {
			list = append(list, id)
			seen[id] = true
		}
	}
	return list
}

func (r searchRequest) invalidField() string {
	for _, field := range []struct {
		name    string
		value   *string
		pattern *regexp.Regexp
	}{
		{"genres", &r.Genres, genresPattern},
		{"rj_id", r.ReferenceID, referencePattern},
		{"categories", r.Categories, categoriesPattern},
		{"excluded_options", r.Options, optionsPattern},
		{"included_genres", r.Included, filterPattern},
		{"excluded_genres", r.Excluded, filterPattern},
	} {
		if field.value != nil && !field.pattern.MatchString(*field.value) {
			return field.name
		}
	}
	switch {
	case r.Ages == nil || !agesPattern.MatchString(*r.Ages):
		return "ages"
	case r.ExcludeLowRate == nil:
		return "excluded_low_rate"
	case r.Downloads < 0 || r.Downloads > 100:
		return "dlcount"
	case r.Weight < 1 || r.Weight > 4:
		return "weight_func"
	case r.Date == nil:
		return "date"
	}
	if err := r.Limits.Validate(); err != nil {
		return err.Error()
	}
	return ""
}

func (r searchRequest) query() (similarity.Query, string) {
	if field := r.invalidField(); field != "" {
		return similarity.Query{}, field
	}
	var since time.Time
	var err error
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly, time.DateTime, "2006-01-02T15:04:05"} {
		since, err = time.Parse(layout, *r.Date)
		if err == nil {
			break
		}
	}
	if err != nil {
		return similarity.Query{}, "date"
	}
	filter := similarity.Filter{
		Limits:          r.Limits,
		Since:           since.UTC(),
		Included:        splitList(r.Included),
		Excluded:        splitList(r.Excluded),
		Categories:      splitList(r.Categories),
		ExcludedOptions: splitList(r.Options),
		ExcludeLowRate:  *r.ExcludeLowRate,
	}
	if r.ReferenceID != nil {
		filter.ReferenceID = *r.ReferenceID
	}
	for i, flag := range *r.Ages {
		if flag == '1' || *r.Ages == "000" {
			filter.Ages = append(filter.Ages, i+1)
		}
	}
	return similarity.Query{
		Genres:         strings.Split(r.Genres, "+"),
		WeightFunc:     int(r.Weight),
		DownloadWeight: int(r.Downloads),
		Filter:         filter,
	}, ""
}
