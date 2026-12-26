package catalog

import "time"

// Info 描述当前数据库快照。
type Info struct {
	Length     int64
	ModifiedAt time.Time
}

// Work 是对外提供的作品详情。简介可能为空，标签编号保留前导零。
type Work struct {
	ID          string   `json:"index"`
	AgeCategory int      `json:"ageCategory"`
	SexCategory int      `json:"sexCategory"`
	InService   int      `json:"inservice"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	FileType    string   `json:"fileType"`
	Maker       string   `json:"maker"`
	Type        string   `json:"type"`
	Price       int      `json:"price"`
	Tags        []string `json:"tags"`
	SiteID      string   `json:"siteId"`
	Options     []string `json:"options"`
	DLCount     int      `json:"dlCount"`
	Rate        int      `json:"rate"`
	ReviewCount int      `json:"reviewCount"`
	ReleaseDate string   `json:"registDate"`
	MakerID     string   `json:"makerId"`
	RateCount   int      `json:"rateCount"`
}
