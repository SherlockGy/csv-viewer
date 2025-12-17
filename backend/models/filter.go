package models

// FilterOperator 过滤操作符
type FilterOperator string

const (
	OpEquals     FilterOperator = "equals"     // 等于
	OpContains   FilterOperator = "contains"   // 包含
	OpStartsWith FilterOperator = "startsWith" // 开始于
	OpEndsWith   FilterOperator = "endsWith"   // 结束于
	OpGreater    FilterOperator = "gt"         // 大于
	OpLess       FilterOperator = "lt"         // 小于
)

// FilterCriteria 过滤条件
type FilterCriteria struct {
	ColumnIndex int            `json:"columnIndex"` // 列索引
	Operator    FilterOperator `json:"operator"`    // 操作符
	Value       string         `json:"value"`       // 过滤值
}

// FilterResult 过滤结果
type FilterResult struct {
	MatchedIndices []int `json:"matchedIndices"` // 匹配的行索引
	TotalMatched   int   `json:"totalMatched"`   // 匹配总数
}
