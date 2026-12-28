package genres

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"dlsitefilter/internal/domain/genres"
)

// 日文名是模型的唯一输入。译名、分类和作品数量变化均不触发重算。
func (s *Service) vectors(ctx context.Context, old genres.Snapshot, entries map[string]genres.Entry, force bool) (map[string][]float64, int, error) {
	vectors := make(map[string][]float64, len(entries))
	var pending []string
	for id, entry := range entries {
		name := entry.Name["ja_JP"]
		if strings.TrimSpace(name) == "" {
			return nil, 0, fmt.Errorf("标签 %s 缺少日文名", id)
		}
		if !force && old.Genres[id].Name["ja_JP"] == name && genres.ValidVector(old.Vectors[id]) {
			vectors[id] = old.Vectors[id]
		} else {
			pending = append(pending, id)
		}
	}
	if len(pending) == 0 {
		return vectors, 0, nil
	}
	slices.Sort(pending)
	// 复合标签的各个词独立编码，再对每个维度取算术平均。
	var texts []string
	ends := make([]int, len(pending))
	for i, id := range pending {
		texts = append(texts, strings.Split(entries[id].Name["ja_JP"], "/")...)
		ends[i] = len(texts)
	}
	encoded, err := s.encoder.Encode(ctx, texts)
	if err != nil {
		return nil, 0, fmt.Errorf("生成日文标签向量: %w", err)
	}
	if len(encoded) != len(texts) {
		return nil, 0, fmt.Errorf("向量数量不符，期望 %d，收到 %d", len(texts), len(encoded))
	}
	start := 0
	for i, id := range pending {
		mean := make([]float64, genres.Dimension)
		parts := encoded[start:ends[i]]
		for _, part := range parts {
			if !genres.ValidVector(part) {
				return nil, 0, fmt.Errorf("标签 %s 的分词向量无效", id)
			}
			for j, x := range part {
				mean[j] += x
			}
		}
		for j := range mean {
			mean[j] /= float64(len(parts))
		}
		if !genres.ValidVector(mean) {
			return nil, 0, fmt.Errorf("标签 %s 的平均向量无效", id)
		}
		vectors[id] = mean
		start = ends[i]
	}
	return vectors, len(pending), nil
}
