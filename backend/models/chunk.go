package models

// DataChunk 数据块（用于虚拟滚动）
type DataChunk struct {
	FileID     string     `json:"fileId"`     // 文件 ID
	StartRow   int        `json:"startRow"`   // 起始行（从 0 开始）
	EndRow     int        `json:"endRow"`     // 结束行（不含）
	Data       [][]string `json:"data"`       // 数据内容
	TotalRows  int        `json:"totalRows"`  // 文件总行数
}
