package models

// CSVConfig 包含 CSV 文件的配置信息
type CSVConfig struct {
	Delimiter   rune   `json:"delimiter"`   // 分隔符: ',', '|', ';', '\t'
	Encoding    string `json:"encoding"`    // 编码: "UTF-8", "GBK"
	HasHeader   bool   `json:"hasHeader"`   // 是否有标题行
	ShowRowNum  bool   `json:"showRowNum"`  // 是否显示行号
}

// NewDefaultConfig 创建默认配置
func NewDefaultConfig() CSVConfig {
	return CSVConfig{
		Delimiter:  ',',
		Encoding:   "UTF-8",
		HasHeader:  false,
		ShowRowNum: true,
	}
}
