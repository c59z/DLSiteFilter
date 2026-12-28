package locales

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"dlsitefilter/internal/domain/genres"
)

// LoadSyncGenres 返回标签目录，值表示该标签是否有可用的向量。
// 采集时检查维度与向量长度，无需加载查询服务的相似度矩阵。
func LoadSyncGenres(dir string) (map[string]bool, error) {
	entries, err := load(filepath.Join(dir, "genre_table.json"))
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "genre_vec.json"))
	if err != nil {
		return nil, fmt.Errorf("read genre vectors: %w", err)
	}
	var vectors map[string][]float64
	if err := json.Unmarshal(data, &vectors); err != nil {
		return nil, fmt.Errorf("decode genre vectors: %w", err)
	}
	known := make(map[string]bool, len(entries))
	available := 0
	for id := range entries {
		known[id] = genres.ValidVector(vectors[id])
		if known[id] {
			available++
		}
	}
	if available == 0 {
		return nil, fmt.Errorf("no genres with usable vectors in %s", dir)
	}
	return known, nil
}
