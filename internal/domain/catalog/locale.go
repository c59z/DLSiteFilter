package catalog

// Genre 是指定语言的标签和收录数量。
type Genre struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Count    int    `json:"count"`
}

// Format 沿用英文分类名作为跨语言分类标识。
type Format struct {
	CategoryID string `json:"category_id"`
	Category   string `json:"category"`
	Name       string `json:"name"`
}

// Locale 是启动时构建的只读翻译表。
type Locale struct {
	Genres  map[string]Genre  `json:"genres"`
	Formats map[string]Format `json:"work_formats"`
}
