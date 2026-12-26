package similarity

import (
	"fmt"
	"math"
	"slices"
)

// Space 保存标签间的内积。构造后只读，供所有请求共享。
type Space struct {
	indices  map[string]int
	products [][]float64
	weights  [4][]float64
}

// NewSpace 用标签内积计算作品向量的余弦，避免为每部作品分配完整向量。
func NewSpace(vectors map[string][]float64, counts map[string]int) (*Space, error) {
	n := len(vectors)
	if n == 0 || n != len(counts) {
		return nil, fmt.Errorf("inconsistent catalog: %d vectors, %d genres", n, len(counts))
	}
	ids := make([]string, 0, n)
	for id := range vectors {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	dimension := len(vectors[ids[0]])
	space := &Space{indices: make(map[string]int, n), products: make([][]float64, n)}
	for i := range space.weights {
		space.weights[i] = make([]float64, n)
	}

	for i, id := range ids {
		count, ok := counts[id]
		if !ok || count < 0 {
			return nil, fmt.Errorf("invalid genre count for %s", id)
		}
		vector := vectors[id]
		if dimension == 0 || len(vector) != dimension {
			return nil, fmt.Errorf("invalid vector dimension for %s", id)
		}
		space.indices[id] = i
		space.products[i] = make([]float64, n)
		for j, other := range ids[:i+1] {
			product := dot(vector, vectors[other])
			space.products[i][j] = product
			space.products[j][i] = product
		}
		norm := space.products[i][i]
		if norm <= 0 || math.IsNaN(norm) || math.IsInf(norm, 0) {
			return nil, fmt.Errorf("invalid vector for %s", id)
		}
		for mode := range space.weights {
			space.weights[mode][i] = genreWeight(count, mode+1)
		}
	}
	return space, nil
}

func dot(a, b []float64) float64 {
	var sum float64
	for i, x := range a {
		sum += x * b[i]
	}
	return sum
}

func genreWeight(count, mode int) float64 {
	x := math.Log10(float64(count) + 1)
	switch mode {
	case 1:
		return 1 / (1 + math.Exp((x-4.25)*4))
	case 2:
		return 1 / (1 + math.Exp((2.75-x)*4))
	case 3:
		return math.Exp(-(x - 3.5) * (x - 3.5))
	default:
		return 1
	}
}

// HasGenre 检查标签是否具有对应向量。
func (s *Space) HasGenre(id string) bool {
	_, ok := s.indices[id]
	return ok
}

// Scorer 预先计算查询与每个标签的内积，临时切片仅供单次查询串行使用。
type Scorer struct {
	space      *Space
	weights    []float64
	projection []float64
	indices    []int
	shift      float64
}

// NewScorer 为当前查询选择权重并归一化查询向量。
func (s *Space) NewScorer(q Query) (*Scorer, error) {
	if q.WeightFunc < 1 || q.WeightFunc > len(s.weights) || q.DownloadWeight < 0 || q.DownloadWeight > 100 {
		return nil, fmt.Errorf("invalid ranking weights")
	}
	scorer := &Scorer{
		space:      s,
		weights:    s.weights[q.WeightFunc-1],
		projection: make([]float64, len(s.indices)),
		shift:      float64(q.DownloadWeight-50) / 25,
	}
	seen := make(map[string]bool, len(q.Genres))
	for _, id := range q.Genres {
		if seen[id] {
			continue
		}
		seen[id] = true
		i, ok := s.indices[id]
		if !ok {
			return nil, fmt.Errorf("unknown genre %s", id)
		}
		for j, product := range s.products[i] {
			scorer.projection[j] += scorer.weights[i] * product
		}
		scorer.indices = append(scorer.indices, i)
	}
	var squared float64
	for _, i := range scorer.indices {
		squared += scorer.weights[i] * scorer.projection[i]
	}
	if squared <= 0 {
		return nil, fmt.Errorf("empty query vector")
	}
	norm := math.Sqrt(squared)
	for i := range scorer.projection {
		scorer.projection[i] /= norm
	}
	return scorer, nil
}

// Score 计算余弦相似度。两侧的平均系数在归一化时抵消。
func (s *Scorer) Score(c Candidate) (float64, error) {
	s.indices = s.indices[:0]
	var numerator, squared float64
	for _, id := range c.Tags {
		i, ok := s.space.indices[id]
		if !ok {
			return 0, fmt.Errorf("work %s: missing genre %s", c.ID, id)
		}
		w := s.weights[i]
		row := s.space.products[i]
		numerator += w * s.projection[i]
		// 对称矩阵的非对角项各出现两次。
		squared += w * w * row[i]
		for _, j := range s.indices {
			squared += 2 * w * s.weights[j] * row[j]
		}
		s.indices = append(s.indices, i)
	}
	if squared <= 0 {
		return 0, nil
	}
	score := min(1.0, max(-1.0, numerator/math.Sqrt(squared)))
	if s.shift != 0 {
		// 两个单位方差正态密度的比值，取对数后只需一次指数运算。
		x := math.Log10(float64(max(c.Downloads, 0))+1) - 2.09
		score *= math.Exp(min(0.0, s.shift*(x-s.shift/2)))
	}
	return score, nil
}
