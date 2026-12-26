package search

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Limits 定义价格、评分、下载量及屏蔽条件。零元是有效的价格上限。
type Limits struct {
	MaxPrice        *int     `json:"max_price"`
	MinRate         int      `json:"min_rate"`
	MinDownloads    int      `json:"min_downloads"`
	BlockedIDs      []string `json:"blocked_ids"`
	BlockedMakers   []string `json:"blocked_makers"`
	BlockedGenres   []string `json:"blocked_genres"`
	BlockedKeywords []string `json:"blocked_keywords"`
}

var (
	genreID = regexp.MustCompile(`^[0-9]{3}$`)
	workID  = regexp.MustCompile(`^RJ([0-9]{6}|[0-9]{8})$`)
)

// Validate 返回首个无效的筛选字段，供接口定位问题。
func (l Limits) Validate() error {
	switch {
	case l.MaxPrice != nil && *l.MaxPrice < 0:
		return errors.New("max_price")
	case l.MinRate < 0 || l.MinRate > 50:
		return errors.New("min_rate")
	case l.MinDownloads < 0:
		return errors.New("min_downloads")
	case !validList(l.BlockedIDs, 200, workID.MatchString):
		return errors.New("blocked_ids")
	case !validList(l.BlockedMakers, 200, validText):
		return errors.New("blocked_makers")
	case !validList(l.BlockedGenres, 200, genreID.MatchString):
		return errors.New("blocked_genres")
	case !validList(l.BlockedKeywords, 200, validText):
		return errors.New("blocked_keywords")
	}
	return nil
}

func validText(text string) bool {
	return strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= 256 && !strings.ContainsRune(text, 0)
}

func validList(values []string, limit int, valid func(string) bool) bool {
	if len(values) > limit {
		return false
	}
	for _, value := range values {
		if !valid(value) {
			return false
		}
	}
	return true
}
