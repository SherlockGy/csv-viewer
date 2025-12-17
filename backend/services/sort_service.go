package services

import (
	"csv-viewer/backend/models"
	"sort"
	"strconv"
	"strings"
)

// SortService 排序服务
type SortService struct {
	csvService *CSVService
}

// NewSortService 创建排序服务实例
func NewSortService(csvService *CSVService) *SortService {
	return &SortService{
		csvService: csvService,
	}
}

// Sort 对数据进行排序
func (ss *SortService) Sort(fileID string, sorts []models.SortCriteria) (*models.SortResult, error) {
	// 获取所有数据
	allRows, err := ss.csvService.GetAllRows(fileID)
	if err != nil {
		return nil, err
	}

	// 创建索引数组
	indices := make([]int, len(allRows))
	for i := range indices {
		indices[i] = i
	}

	// 多列排序
	sort.Slice(indices, func(i, j int) bool {
		for _, sortCrit := range sorts {
			colIdx := sortCrit.ColumnIndex

			// 安全检查
			if colIdx >= len(allRows[indices[i]]) || colIdx >= len(allRows[indices[j]]) {
				continue
			}

			valI := allRows[indices[i]][colIdx]
			valJ := allRows[indices[j]][colIdx]

			// 尝试数值比较
			numI, errI := strconv.ParseFloat(valI, 64)
			numJ, errJ := strconv.ParseFloat(valJ, 64)

			var cmp int

			if errI == nil && errJ == nil {
				// 数值排序
				if numI < numJ {
					cmp = -1
				} else if numI > numJ {
					cmp = 1
				} else {
					cmp = 0
				}
			} else {
				// 字符串排序（不区分大小写）
				cmp = strings.Compare(
					strings.ToLower(valI),
					strings.ToLower(valJ),
				)
			}

			// 如果当前列的值不相等，根据排序方向返回结果
			if cmp != 0 {
				if sortCrit.Direction == models.Ascending {
					return cmp < 0
				}
				return cmp > 0
			}

			// 如果相等，继续比较下一列
		}

		// 所有列都相等，保持原始顺序
		return i < j
	})

	return &models.SortResult{
		SortedIndices: indices,
	}, nil
}
