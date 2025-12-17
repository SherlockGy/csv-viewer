package services

import (
	"csv-viewer/backend/models"
	"strings"
)

// FilterService 过滤服务
type FilterService struct {
	csvService *CSVService
}

// NewFilterService 创建过滤服务实例
func NewFilterService(csvService *CSVService) *FilterService {
	return &FilterService{
		csvService: csvService,
	}
}

// ApplyFilters 应用过滤条件
func (fs *FilterService) ApplyFilters(fileID string, filters []models.FilterCriteria) (*models.FilterResult, error) {
	// 获取所有数据
	allRows, err := fs.csvService.GetAllRows(fileID)
	if err != nil {
		return nil, err
	}

	var matchedIndices []int

	// 遍历所有行
	for rowIndex, row := range allRows {
		// 检查是否匹配所有过滤条件（AND 逻辑）
		matchesAll := true

		for _, filter := range filters {
			if filter.ColumnIndex >= len(row) {
				matchesAll = false
				break
			}

			cellValue := row[filter.ColumnIndex]
			if !fs.matchesFilter(cellValue, filter) {
				matchesAll = false
				break
			}
		}

		if matchesAll {
			matchedIndices = append(matchedIndices, rowIndex)
		}
	}

	return &models.FilterResult{
		MatchedIndices: matchedIndices,
		TotalMatched:   len(matchedIndices),
	}, nil
}

// matchesFilter 检查单个值是否匹配过滤条件
func (fs *FilterService) matchesFilter(value string, filter models.FilterCriteria) bool {
	switch filter.Operator {
	case models.OpEquals:
		return value == filter.Value

	case models.OpContains:
		return strings.Contains(strings.ToLower(value), strings.ToLower(filter.Value))

	case models.OpStartsWith:
		return strings.HasPrefix(strings.ToLower(value), strings.ToLower(filter.Value))

	case models.OpEndsWith:
		return strings.HasSuffix(strings.ToLower(value), strings.ToLower(filter.Value))

	case models.OpGreater:
		// 尝试数值比较
		return value > filter.Value

	case models.OpLess:
		// 尝试数值比较
		return value < filter.Value

	default:
		return false
	}
}

// GetUniqueValues 获取指定列的唯一值（用于过滤面板）
func (fs *FilterService) GetUniqueValues(fileID string, columnIndex int) ([]string, error) {
	allRows, err := fs.csvService.GetAllRows(fileID)
	if err != nil {
		return nil, err
	}

	uniqueMap := make(map[string]bool)
	var uniqueValues []string

	for _, row := range allRows {
		if columnIndex < len(row) {
			value := row[columnIndex]
			if !uniqueMap[value] {
				uniqueMap[value] = true
				uniqueValues = append(uniqueValues, value)
			}
		}
	}

	return uniqueValues, nil
}
