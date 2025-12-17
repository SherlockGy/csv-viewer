package main

import (
	"context"
	"csv-viewer/backend/models"
	"csv-viewer/backend/services"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx             context.Context
	encodingService *services.EncodingService
	csvService      *services.CSVService
	fileManager     *services.FileManager
	filterService   *services.FilterService
	sortService     *services.SortService
	saveService     *services.SaveService
}

// NewApp creates a new App application struct
func NewApp() *App {
	encodingService := services.NewEncodingService()
	csvService := services.NewCSVService(encodingService)
	fileManager := services.NewFileManager(csvService)
	filterService := services.NewFilterService(csvService)
	sortService := services.NewSortService(csvService)
	saveService := services.NewSaveService(encodingService)

	return &App{
		encodingService: encodingService,
		csvService:      csvService,
		fileManager:     fileManager,
		filterService:   filterService,
		sortService:     sortService,
		saveService:     saveService,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// shutdown is called at application termination
func (a *App) shutdown(ctx context.Context) {
	// Close all open files
	a.fileManager.CloseAllFiles()
}

// OpenCSVFile 打开 CSV 文件（通过对话框选择）
func (a *App) OpenCSVFile(config models.CSVConfig) (*models.CSVFile, error) {
	// 打开文件选择对话框
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 CSV 文件",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "CSV Files (*.csv)",
				Pattern:     "*.csv",
			},
			{
				DisplayName: "All Files (*.*)",
				Pattern:     "*.*",
			},
		},
	})

	if err != nil {
		return nil, err
	}

	if filePath == "" {
		return nil, nil // 用户取消
	}

	// 打开文件
	csvFile, err := a.csvService.OpenFile(filePath, config)
	if err != nil {
		return nil, err
	}

	// 添加到文件管理器
	err = a.fileManager.AddFile(csvFile)
	if err != nil {
		a.csvService.CloseFile(csvFile.ID)
		return nil, err
	}

	return csvFile, nil
}

// GetChunk 获取数据块（用于虚拟滚动）
func (a *App) GetChunk(fileID string, startRow, endRow int) (*models.DataChunk, error) {
	return a.csvService.GetChunk(fileID, startRow, endRow)
}

// GetAllFiles 获取所有打开的文件元数据
func (a *App) GetAllFiles() []models.FileMetadata {
	return a.fileManager.GetAllFileMetadata()
}

// CloseFile 关闭文件
func (a *App) CloseFile(fileID string) error {
	return a.fileManager.RemoveFile(fileID)
}

// SetReadOnly 设置文件的只读/编辑模式
func (a *App) SetReadOnly(fileID string, readOnly bool) error {
	return a.fileManager.SetReadOnly(fileID, readOnly)
}

// GetSupportedEncodings 获取支持的编码列表
func (a *App) GetSupportedEncodings() []string {
	return a.encodingService.GetSupportedEncodings()
}

// ApplyFilters 应用过滤条件
func (a *App) ApplyFilters(fileID string, filters []models.FilterCriteria) (*models.FilterResult, error) {
	return a.filterService.ApplyFilters(fileID, filters)
}

// GetUniqueValues 获取列的唯一值
func (a *App) GetUniqueValues(fileID string, columnIndex int) ([]string, error) {
	return a.filterService.GetUniqueValues(fileID, columnIndex)
}

// SortData 对数据进行排序
func (a *App) SortData(fileID string, sorts []models.SortCriteria) (*models.SortResult, error) {
	return a.sortService.Sort(fileID, sorts)
}

// SaveCSVFile 保存 CSV 文件
func (a *App) SaveCSVFile(fileID string, data [][]string) error {
	// 获取文件信息
	file, err := a.fileManager.GetFile(fileID)
	if err != nil {
		return err
	}

	// 检查是否只读模式
	if file.IsReadOnly {
		return fmt.Errorf("cannot save file in read-only mode")
	}

	// 保存文件
	err = a.saveService.SaveFile(fileID, file.FilePath, data, file.Config)
	if err != nil {
		return err
	}

	// 更新文件状态
	file.IsDirty = false
	file.ModifiedAt = time.Now()

	return nil
}

// ToggleEditMode 切换编辑/只读模式
func (a *App) ToggleEditMode(fileID string) (bool, error) {
	file, err := a.fileManager.GetFile(fileID)
	if err != nil {
		return false, err
	}

	newMode := !file.IsReadOnly
	err = a.fileManager.SetReadOnly(fileID, newMode)
	if err != nil {
		return false, err
	}

	return newMode, nil
}
