package sqlite

import (
	"context"
	"fmt"
	"time"

	"dlsitefilter/internal/domain/similarity"
)

// VisitCandidates 逐行传递候选作品，避免把全库作品加载到内存。
func (r *Repository) VisitCandidates(ctx context.Context, filter similarity.Filter, visit func(similarity.Candidate) error) error {
	db := r.db.WithContext(ctx).Model(&workRow{}).Select("[index], tags, dlCount")
	db = db.Where("ageCategory IN ?", filter.Ages).
		Where("registDate >= ?", filter.Since.Format(time.DateTime+".999999"))
	if filter.ReferenceID != "" {
		db = db.Where("[index] <> ?", filter.ReferenceID)
	}
	if len(filter.Categories) > 0 {
		db = db.Where("type IN ?", filter.Categories)
	}
	if filter.ExcludeLowRate {
		db = db.Where("rate >= ?", 40)
	}
	for _, id := range filter.Included {
		db = db.Where("tags LIKE ?", "%#"+id+"#%")
	}
	for _, id := range filter.Excluded {
		db = db.Where("tags NOT LIKE ?", "%#"+id+"#%")
	}
	for _, id := range filter.ExcludedOptions {
		db = db.Where("options NOT LIKE ?", "%#"+id+"#%")
	}

	// 屏蔽规则在排名前生效，候选总数和前 240 项均来自过滤后的作品。
	db = applyLimits(db, filter.Limits)
	rows, err := db.Rows()
	if err != nil {
		return fmt.Errorf("query candidates: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var work similarity.Candidate
		var tags string
		if err := rows.Scan(&work.ID, &tags, &work.Downloads); err != nil {
			return fmt.Errorf("scan candidate: %w", err)
		}
		work.Tags = splitCodes(tags)
		if err := visit(work); err != nil {
			return err
		}
	}
	return rows.Err()
}
