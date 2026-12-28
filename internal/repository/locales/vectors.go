package locales

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"dlsitefilter/internal/domain/genres"
	"dlsitefilter/internal/domain/similarity"
)

// LoadSpace 校验标签向量和目录是否匹配，保留没有本地化名称的标签。
func LoadSpace(dir string) (*similarity.Space, map[string]bool, error) {
	entries, err := load(filepath.Join(dir, "genre_table.json"))
	if err != nil {
		return nil, nil, err
	}
	formats, err := load(filepath.Join(dir, "workformat.json"))
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(filepath.Join(dir, "genre_vec.json"))
	if err != nil {
		return nil, nil, fmt.Errorf("read genre vectors: %w", err)
	}
	var vectors map[string][]float64
	if err := json.Unmarshal(data, &vectors); err != nil {
		return nil, nil, fmt.Errorf("decode genre vectors: %w", err)
	}
	counts := make(map[string]int, len(entries))
	for id, g := range entries {
		if len(vectors[id]) != genres.Dimension {
			return nil, nil, fmt.Errorf("genre %s: expected %d dimensions", id, genres.Dimension)
		}
		counts[id] = g.Count
	}
	space, err := similarity.NewSpace(vectors, counts)
	if err != nil {
		return nil, nil, err
	}
	categories := make(map[string]bool, len(formats))
	for id := range formats {
		categories[id] = true
	}
	return space, categories, nil
}
