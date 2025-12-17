package services

import (
	"csv-viewer/backend/models"
	"errors"
	"sync"
)

const (
	// MaxOpenFiles 最大同时打开的文件数
	MaxOpenFiles = 10
)

// FileManager 管理多个打开的 CSV 文件
type FileManager struct {
	csvService *CSVService
	files      map[string]*models.CSVFile
	mu         sync.RWMutex
}

// NewFileManager 创建文件管理器实例
func NewFileManager(csvService *CSVService) *FileManager {
	return &FileManager{
		csvService: csvService,
		files:      make(map[string]*models.CSVFile),
	}
}

// AddFile 添加文件到管理器
func (fm *FileManager) AddFile(file *models.CSVFile) error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	// 检查文件数量限制
	if len(fm.files) >= MaxOpenFiles {
		return errors.New("maximum number of open files reached")
	}

	// 检查文件是否已打开
	if _, exists := fm.files[file.ID]; exists {
		return errors.New("file already opened")
	}

	fm.files[file.ID] = file
	return nil
}

// RemoveFile 从管理器中移除文件
func (fm *FileManager) RemoveFile(fileID string) error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	_, exists := fm.files[fileID]
	if !exists {
		return errors.New("file not found")
	}

	// 关闭文件资源
	err := fm.csvService.CloseFile(fileID)
	if err != nil {
		return err
	}

	delete(fm.files, fileID)
	return nil
}

// GetFile 获取文件信息
func (fm *FileManager) GetFile(fileID string) (*models.CSVFile, error) {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	file, exists := fm.files[fileID]
	if !exists {
		return nil, errors.New("file not found")
	}

	return file, nil
}

// GetAllFiles 获取所有打开的文件
func (fm *FileManager) GetAllFiles() []*models.CSVFile {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	files := make([]*models.CSVFile, 0, len(fm.files))
	for _, file := range fm.files {
		files = append(files, file)
	}

	return files
}

// GetAllFileMetadata 获取所有文件的元数据
func (fm *FileManager) GetAllFileMetadata() []models.FileMetadata {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	metadata := make([]models.FileMetadata, 0, len(fm.files))
	for _, file := range fm.files {
		metadata = append(metadata, file.GetMetadata())
	}

	return metadata
}

// SetDirty 设置文件的脏标记
func (fm *FileManager) SetDirty(fileID string, dirty bool) error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	file, exists := fm.files[fileID]
	if !exists {
		return errors.New("file not found")
	}

	file.IsDirty = dirty
	return nil
}

// HasUnsavedChanges 检查文件是否有未保存的更改
func (fm *FileManager) HasUnsavedChanges(fileID string) bool {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	file, exists := fm.files[fileID]
	if !exists {
		return false
	}

	return file.IsDirty
}

// HasAnyUnsavedChanges 检查是否有任何文件有未保存的更改
func (fm *FileManager) HasAnyUnsavedChanges() bool {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	for _, file := range fm.files {
		if file.IsDirty {
			return true
		}
	}

	return false
}

// SetReadOnly 设置文件的只读/编辑模式
func (fm *FileManager) SetReadOnly(fileID string, readOnly bool) error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	file, exists := fm.files[fileID]
	if !exists {
		return errors.New("file not found")
	}

	file.IsReadOnly = readOnly
	return nil
}

// FileCount 返回当前打开的文件数量
func (fm *FileManager) FileCount() int {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	return len(fm.files)
}

// CloseAllFiles 关闭所有文件
func (fm *FileManager) CloseAllFiles() error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	var lastErr error
	for fileID := range fm.files {
		err := fm.csvService.CloseFile(fileID)
		if err != nil {
			lastErr = err
		}
		delete(fm.files, fileID)
	}

	return lastErr
}
