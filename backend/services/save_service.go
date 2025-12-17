package services

import (
	"bytes"
	"csv-viewer/backend/models"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SaveService 文件保存服务
type SaveService struct {
	encodingService *EncodingService
}

// NewSaveService 创建保存服务实例
func NewSaveService(encodingService *EncodingService) *SaveService {
	return &SaveService{
		encodingService: encodingService,
	}
}

// SaveFile 保存文件（原子操作）
func (ss *SaveService) SaveFile(fileID string, filePath string, data [][]string, config models.CSVConfig) error {
	// 检查文件路径
	if filePath == "" {
		return fmt.Errorf("file path is empty")
	}

	// 生成临时文件路径
	dir := filepath.Dir(filePath)
	base := filepath.Base(filePath)
	tempPath := filepath.Join(dir, "."+base+".tmp")
	backupPath := filePath + ".bak"

	// 1. 将数据写入临时文件
	err := ss.writeCSVToFile(tempPath, data, config)
	if err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// 2. 如果原文件存在，创建备份
	if _, err := os.Stat(filePath); err == nil {
		err = os.Rename(filePath, backupPath)
		if err != nil {
			// 清理临时文件
			os.Remove(tempPath)
			return fmt.Errorf("failed to create backup: %w", err)
		}
	}

	// 3. 原子重命名：临时文件 -> 原文件
	err = os.Rename(tempPath, filePath)
	if err != nil {
		// 恢复备份
		if _, backupErr := os.Stat(backupPath); backupErr == nil {
			os.Rename(backupPath, filePath)
		}
		return fmt.Errorf("failed to save file: %w", err)
	}

	// 4. 成功后删除备份
	os.Remove(backupPath)

	return nil
}

// writeCSVToFile 将数据写入 CSV 文件
func (ss *SaveService) writeCSVToFile(filePath string, data [][]string, config models.CSVConfig) error {
	// 创建 CSV 数据的字节缓冲
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Comma = config.Delimiter

	// 写入所有行
	err := writer.WriteAll(data)
	if err != nil {
		return fmt.Errorf("failed to write CSV: %w", err)
	}

	// 获取 UTF-8 数据
	utf8Data := buf.Bytes()

	// 如果需要，转换编码
	var finalData []byte
	if config.Encoding != "UTF-8" {
		finalData, err = ss.encodingService.ConvertFromUTF8(utf8Data, config.Encoding)
		if err != nil {
			return fmt.Errorf("encoding conversion failed: %w", err)
		}
	} else {
		finalData = utf8Data
	}

	// 写入文件
	err = os.WriteFile(filePath, finalData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// SaveFileAs 另存为新文件
func (ss *SaveService) SaveFileAs(fileID string, newPath string, data [][]string, config models.CSVConfig) error {
	// 直接写入新文件
	return ss.writeCSVToFile(newPath, data, config)
}

// CreateBackup 创建备份文件
func (ss *SaveService) CreateBackup(filePath string) (string, error) {
	if filePath == "" {
		return "", fmt.Errorf("file path is empty")
	}

	// 生成带时间戳的备份文件名
	timestamp := time.Now().Format("20060102_150405")
	backupPath := filePath + "." + timestamp + ".bak"

	// 复制文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	err = os.WriteFile(backupPath, data, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to create backup: %w", err)
	}

	return backupPath, nil
}
