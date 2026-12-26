package locales

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"dlsitefilter/internal/domain/catalog"
)

type entry struct {
	Category map[string]string `json:"category"`
	Name     map[string]string `json:"name"`
	Count    int               `json:"count"`
}

func load(path string) (map[string]entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read translations: %w", err)
	}
	var entries map[string]entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("empty translation table: %s", path)
	}
	return entries, nil
}

// Load 预先生成五种语言的快照。缺少翻译的条目只在对应语言中跳过。
func Load(dir string) (map[string]catalog.Locale, error) {
	genres, err := load(filepath.Join(dir, "genre_table.json"))
	if err != nil {
		return nil, err
	}
	formats, err := load(filepath.Join(dir, "workformat.json"))
	if err != nil {
		return nil, err
	}

	result := make(map[string]catalog.Locale)
	for _, lang := range []string{"ja_JP", "en_US", "zh_CN", "zh_TW", "ko_KR"} {
		loc := catalog.Locale{Genres: make(map[string]catalog.Genre), Formats: make(map[string]catalog.Format)}
		for id, g := range genres {
			category, hasCategory := g.Category[lang]
			name, hasName := g.Name[lang]
			if hasCategory && hasName {
				loc.Genres[id] = catalog.Genre{Category: category, Name: name, Count: g.Count}
			}
		}
		for id, f := range formats {
			category, hasCategory := f.Category[lang]
			name, hasName := f.Name[lang]
			key, hasKey := f.Category["en_US"]
			if hasCategory && hasName && hasKey {
				loc.Formats[id] = catalog.Format{CategoryID: key, Category: category, Name: name}
			}
		}
		result[lang] = loc
	}
	return result, nil
}
