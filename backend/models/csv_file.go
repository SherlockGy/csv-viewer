package models

import "time"

// CSVFile 表示一个打开的 CSV 文件
type CSVFile struct {
	ID           string     `json:"id"`           // 唯一标识符
	FilePath     string     `json:"filePath"`     // 文件绝对路径
	FileName     string     `json:"fileName"`     // 文件名（显示用）
	Config       CSVConfig  `json:"config"`       // 解析配置
	TotalRows    int        `json:"totalRows"`    // 总行数（不含标题）
	ColumnCount  int        `json:"columnCount"`  // 列数
	Headers      []string   `json:"headers"`      // 标题行（如果有）
	IsDirty      bool       `json:"isDirty"`      // 是否有未保存的更改
	IsReadOnly   bool       `json:"isReadOnly"`   // 是否只读模式
	ModifiedAt   time.Time  `json:"modifiedAt"`   // 最后修改时间
	UseStreaming bool       `json:"useStreaming"` // 是否使用流式加载（大文件）
}

// FileMetadata 返回文件的元数据（不包含数据内容）
type FileMetadata struct {
	ID          string    `json:"id"`
	FilePath    string    `json:"filePath"`
	FileName    string    `json:"fileName"`
	TotalRows   int       `json:"totalRows"`
	ColumnCount int       `json:"columnCount"`
	Headers     []string  `json:"headers"`
	IsDirty     bool      `json:"isDirty"`
	IsReadOnly  bool      `json:"isReadOnly"`
	ModifiedAt  time.Time `json:"modifiedAt"`
}

// GetMetadata 从 CSVFile 提取元数据
func (f *CSVFile) GetMetadata() FileMetadata {
	return FileMetadata{
		ID:          f.ID,
		FilePath:    f.FilePath,
		FileName:    f.FileName,
		TotalRows:   f.TotalRows,
		ColumnCount: f.ColumnCount,
		Headers:     f.Headers,
		IsDirty:     f.IsDirty,
		IsReadOnly:  f.IsReadOnly,
		ModifiedAt:  f.ModifiedAt,
	}
}
