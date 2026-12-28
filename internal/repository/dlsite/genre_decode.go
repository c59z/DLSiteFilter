package dlsite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"dlsitefilter/internal/domain/genres"
)

type genreGroup struct {
	Category string `json:"category_name"`
	Values   []struct {
		Value json.RawMessage `json:"value"`
		Name  string          `json:"name"`
	} `json:"values"`
}

var formatCode = regexp.MustCompile(`^[A-Z0-9_]+$`)

func decodeGenres(data []byte, locale string) (genres.Catalog, error) {
	var raw struct {
		Genres  json.RawMessage `json:"genre_all"`
		Formats json.RawMessage `json:"worktype_all"`
		Locale  json.RawMessage `json:"locale"`
	}
	if !utf8.Valid(data) {
		return genres.Catalog{}, fmt.Errorf("invalid genre encoding")
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &raw); err != nil {
		return genres.Catalog{}, fmt.Errorf("decode genre catalog: %w", err)
	}
	var lang string
	if json.Unmarshal(raw.Locale, &lang) == nil && lang != "" && !strings.EqualFold(strings.ReplaceAll(lang, "-", "_"), locale) {
		return genres.Catalog{}, fmt.Errorf("received catalog for %s instead of %s", lang, locale)
	}
	tags, err := decodeGroups(raw.Genres, locale, false)
	if err != nil {
		return genres.Catalog{}, fmt.Errorf("decode genre_all: %w", err)
	}
	formats, err := decodeGroups(raw.Formats, locale, true)
	if err != nil {
		return genres.Catalog{}, fmt.Errorf("decode worktype_all: %w", err)
	}
	return genres.Catalog{Genres: tags, Formats: formats}, nil
}

// 不同语言的分组可能是数组或按分类编号索引的对象。
func readGroups(raw json.RawMessage) ([]genreGroup, error) {
	var groups []genreGroup
	if len(raw) > 0 && raw[0] == '{' {
		var keyed map[string]json.RawMessage
		if err := json.Unmarshal(raw, &keyed); err != nil {
			return nil, err
		}
		delete(keyed, "work_type_category")
		keys := make([]string, 0, len(keyed))
		for k := range keyed {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			var group genreGroup
			if err := json.Unmarshal(keyed[key], &group); err != nil {
				return nil, fmt.Errorf("category %s: %w", key, err)
			}
			groups = append(groups, group)
		}
	} else if err := json.Unmarshal(raw, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

func decodeGroups(raw json.RawMessage, locale string, formats bool) (map[string]genres.Entry, error) {
	groups, err := readGroups(raw)
	if err != nil {
		return nil, err
	}
	entries := make(map[string]genres.Entry)
	for _, group := range groups {
		category := strings.TrimSpace(group.Category)
		if category == "" || group.Values == nil {
			return nil, fmt.Errorf("missing category or values")
		}
		for _, value := range group.Values {
			name := strings.TrimSpace(value.Name)
			id := strings.Trim(string(value.Value), `"`)
			if formats {
				if !formatCode.MatchString(id) {
					return nil, fmt.Errorf("invalid work type %q", id)
				}
			} else {
				id, err = normalizeGenre(id)
				if err != nil {
					return nil, err
				}
			}
			if name == "" {
				return nil, fmt.Errorf("missing name for %s", id)
			}
			entries[id] = genres.Entry{
				Category: map[string]string{locale: category},
				Name:     map[string]string{locale: name},
			}
		}
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no catalog entries")
	}
	return entries, nil
}

func normalizeGenre(value string) (string, error) {
	n, err := strconv.ParseUint(value, 10, 31)
	if err != nil || n == 0 {
		return "", fmt.Errorf("invalid genre ID %q", value)
	}
	return fmt.Sprintf("%03d", n), nil
}
