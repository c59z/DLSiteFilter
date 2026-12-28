package dlsite

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"dlsitefilter/internal/domain/catalog"
	"dlsitefilter/internal/domain/syncer"
)

var workID = regexp.MustCompile(`^RJ[0-9]{6}([0-9]{2})?$`)

type product struct {
	ID          string
	AgeCategory int
	SexCategory int
	InService   *int
	Name        string
	Description *string
	FileType    string
	Maker       struct{ ID, Name string }
	Type        struct{ ID string }
	Price       *int
	Tags        []struct {
		ID    int
		Label string
	}
	SiteID      string
	Options     []string
	DLCount     *int
	Rate        *struct{ AverageStar, Count int }
	ReviewCount json.Number
	RegistDate  int64
}

func (p product) record() (syncer.Record, error) {
	if !workID.MatchString(p.ID) || p.Name == "" || p.Maker.ID == "" || p.Type.ID == "" ||
		p.AgeCategory < 1 || p.AgeCategory > 3 || p.RegistDate <= 0 || p.RegistDate > 253402300799 {
		return syncer.Record{}, fmt.Errorf("invalid product identity, age or registration time for %q", p.ID)
	}
	// 评论数在目录中可能是整数，也可能是带引号的十进制字符串。
	reviews, err := p.ReviewCount.Int64()
	if err != nil || reviews < 0 || int64(int(reviews)) != reviews || p.Price == nil || *p.Price < 0 ||
		p.DLCount == nil || *p.DLCount < 0 || p.InService == nil || p.Rate == nil ||
		p.Rate.AverageStar < 0 || p.Rate.AverageStar > 50 || p.Rate.Count < 0 {
		return syncer.Record{}, fmt.Errorf("invalid product statistics for %s", p.ID)
	}
	tags := make([]string, 0, len(p.Tags))
	names := make(map[string]string, len(p.Tags))
	for _, tag := range p.Tags {
		if tag.ID <= 0 {
			return syncer.Record{}, fmt.Errorf("invalid tag for %s", p.ID)
		}
		id := fmt.Sprintf("%03d", tag.ID)
		tags = append(tags, id)
		names[id] = strings.TrimSpace(tag.Label)
	}
	for _, option := range p.Options {
		if option == "" || strings.Contains(option, "#") {
			return syncer.Record{}, fmt.Errorf("invalid option for %s", p.ID)
		}
	}
	registered := time.Unix(p.RegistDate, 0).UTC()
	return syncer.Record{
		RegisteredAt: registered,
		TagNames:     names,
		Work: catalog.Work{
			ID: p.ID, AgeCategory: p.AgeCategory, SexCategory: p.SexCategory,
			InService: *p.InService, Name: p.Name, Description: p.Description,
			FileType: p.FileType, Maker: p.Maker.Name, MakerID: p.Maker.ID,
			Type: p.Type.ID, Price: *p.Price, Tags: tags, SiteID: p.SiteID,
			Options: p.Options, DLCount: *p.DLCount, Rate: p.Rate.AverageStar,
			ReviewCount: int(reviews), RateCount: p.Rate.Count, ReleaseDate: registered.Format(time.DateOnly),
		},
	}, nil
}

func decodeDay(data []byte, day string, limit int) ([]syncer.Record, error) {
	var response struct {
		Meta struct{ Code int }
		Data struct {
			Information struct{ NowRefDate string }
			Products    []json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode daily catalog: %w", err)
	}
	if response.Meta.Code != 200 || response.Data.Products == nil {
		return nil, fmt.Errorf("invalid daily catalog (code %d, products missing or unavailable)", response.Meta.Code)
	}
	if actual := response.Data.Information.NowRefDate; actual != day {
		return nil, fmt.Errorf("received catalog for %s instead of %s", actual, day)
	}
	products := response.Data.Products
	if limit > 0 && limit < len(products) {
		products = products[:limit]
	}
	records := make([]syncer.Record, 0, len(products))
	for i, raw := range products {
		var item product
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, fmt.Errorf("decode product %d (%s): %w", i+1, item.ID, err)
		}
		record, err := item.record()
		if err != nil {
			return nil, fmt.Errorf("product %d: %w", i+1, err)
		}
		records = append(records, record)
	}
	return records, nil
}
