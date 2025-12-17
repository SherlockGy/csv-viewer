package models

// SortDirection 排序方向
type SortDirection string

const (
	Ascending  SortDirection = "asc"  // 升序
	Descending SortDirection = "desc" // 降序
)

// SortCriteria 排序条件
type SortCriteria struct {
	ColumnIndex int           `json:"columnIndex"` // 列索引
	Direction   SortDirection `json:"direction"`   // 排序方向
}

// SortResult 排序结果
type SortResult struct {
	SortedIndices []int `json:"sortedIndices"` // 排序后的行索引
}
