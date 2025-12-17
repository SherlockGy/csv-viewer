package services

import (
	"bufio"
	"bytes"
	"csv-viewer/backend/models"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

const (
	// SmallFileSizeThreshold 小文件阈值（10MB），小于此大小的文件将全部缓存
	SmallFileSizeThreshold = 10 * 1024 * 1024
	// DefaultChunkSize 默认分块大小（行数）
	DefaultChunkSize = 500
)

// CSVService CSV 文件读取服务
type CSVService struct {
	encodingService *EncodingService
	// 缓存数据：map[fileID][][]string
	cache map[string][][]string
	// 文件句柄：map[fileID]*os.File（用于流式读取）
	fileHandles map[string]*os.File
}

// NewCSVService 创建 CSV 服务实例
func NewCSVService(encodingService *EncodingService) *CSVService {
	return &CSVService{
		encodingService: encodingService,
		cache:           make(map[string][][]string),
		fileHandles:     make(map[string]*os.File),
	}
}

// OpenFile 打开 CSV 文件
func (s *CSVService) OpenFile(filePath string, config models.CSVConfig) (*models.CSVFile, error) {
	// 验证文件存在
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	// 生成唯一 ID
	fileID := uuid.New().String()

	// 读取文件内容
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 如果未指定编码，自动检测
	if config.Encoding == "auto" || config.Encoding == "" {
		config.Encoding = s.encodingService.DetectEncoding(fileData)
	}

	// 转换为 UTF-8
	utf8Data, err := s.encodingService.ConvertToUTF8(fileData, config.Encoding)
	if err != nil {
		return nil, fmt.Errorf("encoding conversion failed: %w", err)
	}

	// 如果分隔符为 0，自动检测分隔符
	if config.Delimiter == 0 {
		config.Delimiter = s.DetectDelimiter(utf8Data)
	}

	// 解析 CSV
	records, err := s.parseCSV(utf8Data, config.Delimiter)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("empty CSV file")
	}

	// 提取标题和数据
	var headers []string
	var dataRows [][]string
	var columnCount int

	if config.HasHeader && len(records) > 0 {
		headers = records[0]
		dataRows = records[1:]
		columnCount = len(headers)
	} else {
		dataRows = records
		columnCount = len(records[0])
		// 生成默认列名
		for i := 0; i < columnCount; i++ {
			headers = append(headers, fmt.Sprintf("Column %d", i+1))
		}
	}

	// 判断是否使用流式加载
	useStreaming := fileInfo.Size() > SmallFileSizeThreshold

	// 创建文件对象
	csvFile := &models.CSVFile{
		ID:           fileID,
		FilePath:     filePath,
		FileName:     filepath.Base(filePath),
		Config:       config,
		TotalRows:    len(dataRows),
		ColumnCount:  columnCount,
		Headers:      headers,
		IsDirty:      false,
		IsReadOnly:   true,
		ModifiedAt:   time.Now(),
		UseStreaming: useStreaming,
	}

	// 如果是小文件，缓存所有数据
	if !useStreaming {
		s.cache[fileID] = dataRows
	} else {
		// 大文件：打开文件句柄供后续流式读取
		file, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to open file handle: %w", err)
		}
		s.fileHandles[fileID] = file
	}

	return csvFile, nil
}

// GetChunk 获取指定范围的数据块（用于虚拟滚动）
func (s *CSVService) GetChunk(fileID string, startRow, endRow int) (*models.DataChunk, error) {
	// 检查缓存
	if cachedData, exists := s.cache[fileID]; exists {
		// 小文件：直接从缓存返回
		if startRow < 0 {
			startRow = 0
		}
		if endRow > len(cachedData) {
			endRow = len(cachedData)
		}
		if startRow >= endRow {
			return nil, fmt.Errorf("invalid row range: %d-%d", startRow, endRow)
		}

		chunk := &models.DataChunk{
			FileID:    fileID,
			StartRow:  startRow,
			EndRow:    endRow,
			Data:      cachedData[startRow:endRow],
			TotalRows: len(cachedData),
		}

		return chunk, nil
	}

	// 大文件：流式读取（此处简化实现，实际应使用行偏移索引）
	return nil, fmt.Errorf("streaming not fully implemented yet")
}

// GetAllRows 获取所有行数据（用于过滤/排序）
func (s *CSVService) GetAllRows(fileID string) ([][]string, error) {
	if cachedData, exists := s.cache[fileID]; exists {
		return cachedData, nil
	}

	return nil, fmt.Errorf("file not found or not cached: %s", fileID)
}

// GetRow 获取单行数据
func (s *CSVService) GetRow(fileID string, rowIndex int) ([]string, error) {
	if cachedData, exists := s.cache[fileID]; exists {
		if rowIndex < 0 || rowIndex >= len(cachedData) {
			return nil, fmt.Errorf("row index out of range: %d", rowIndex)
		}
		return cachedData[rowIndex], nil
	}

	return nil, fmt.Errorf("file not found: %s", fileID)
}

// CloseFile 关闭文件并释放资源
func (s *CSVService) CloseFile(fileID string) error {
	// 删除缓存
	delete(s.cache, fileID)

	// 关闭文件句柄
	if file, exists := s.fileHandles[fileID]; exists {
		err := file.Close()
		delete(s.fileHandles, fileID)
		return err
	}

	return nil
}

// parseCSV 解析 CSV 数据
func (s *CSVService) parseCSV(data []byte, delimiter rune) ([][]string, error) {
	reader := csv.NewReader(bufio.NewReader(bufio.NewReader(bytes.NewReader(data))))
	reader.Comma = delimiter
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true
	// 允许字段数量不一致
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	return records, nil
}

// DetectDelimiter 自动检测分隔符
func (s *CSVService) DetectDelimiter(data []byte) rune {
	// 读取前几行样本
	scanner := bufio.NewScanner(bufio.NewReader(bytes.NewReader(data)))
	var sampleLines []string
	for i := 0; i < 5 && scanner.Scan(); i++ {
		sampleLines = append(sampleLines, scanner.Text())
	}

	if len(sampleLines) == 0 {
		return ',' // 默认逗号
	}

	// 统计不同分隔符的出现次数
	delimiters := []rune{',', '\t', '|', ';'}
	maxCount := 0
	bestDelimiter := ','

	for _, delim := range delimiters {
		count := 0
		for _, line := range sampleLines {
			for _, ch := range line {
				if ch == delim {
					count++
				}
			}
		}
		// 选择出现次数最多且每行数量一致的分隔符
		if count > maxCount {
			maxCount = count
			bestDelimiter = delim
		}
	}

	return bestDelimiter
}
