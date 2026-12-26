package similarity

import (
	"container/heap"

	"dlsitefilter/internal/domain/similarity"
)

const maxResults = 240

// 堆顶保留当前最差项。同分时按作品编号升序，保证分页顺序稳定。
type ranking []similarity.Match

func (r ranking) Len() int           { return len(r) }
func (r ranking) Less(i, j int) bool { return worse(r[i], r[j]) }
func (r ranking) Swap(i, j int)      { r[i], r[j] = r[j], r[i] }
func (r *ranking) Push(x any)        { *r = append(*r, x.(similarity.Match)) }
func (r *ranking) Pop() any {
	last := len(*r) - 1
	item := (*r)[last]
	*r = (*r)[:last]
	return item
}

func worse(a, b similarity.Match) bool {
	if a.Score == b.Score {
		return a.ID > b.ID
	}
	return a.Score < b.Score
}

func (r *ranking) add(item similarity.Match) {
	if len(*r) < maxResults {
		heap.Push(r, item)
		return
	}
	if worse((*r)[0], item) {
		(*r)[0] = item
		heap.Fix(r, 0)
	}
}

func (r *ranking) sorted() []similarity.Match {
	out := make([]similarity.Match, len(*r))
	for r.Len() > 0 {
		last := r.Len() - 1
		out[last] = heap.Pop(r).(similarity.Match)
	}
	return out
}
