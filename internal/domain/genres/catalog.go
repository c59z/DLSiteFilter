// Package genres 定义多语言标签、作品分类和语义向量快照。
package genres

import "math"

// Dimension 是标签向量维数。
const Dimension = 768

// Entry 保存同一编号的不同语言名称及其分类，Count 用于计算标签权重。
type Entry struct {
	Category map[string]string `json:"category"`
	Name     map[string]string `json:"name"`
	Count    int               `json:"count,omitempty"`
}

// Catalog 按编号分别索引标签和作品类型。
type Catalog struct {
	Genres  map[string]Entry
	Formats map[string]Entry
}

// Snapshot 包含可供查询服务一起加载的三份数据。
type Snapshot struct {
	Catalog
	Vectors map[string][]float64
}

// ValidVector 校验维度和长度，排除零向量及含有非有限值的数据。
func ValidVector(vector []float64) bool {
	if len(vector) != Dimension {
		return false
	}
	var norm float64
	for _, v := range vector {
		norm += v * v
	}
	return norm > 0 && !math.IsInf(norm, 0)
}
