<script lang="ts" setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { OpenCSVFile, GetChunk, ToggleEditMode, SaveCSVFile } from '../wailsjs/go/main/App'
import { useFileStore, type CSVFile } from './stores/fileStore'
import OpenFileDialog from './components/dialogs/OpenFileDialog.vue'
import FileTabBar from './components/tabs/FileTabBar.vue'

interface DataChunk {
  fileId: string
  startRow: number
  endRow: number
  data: string[][]
  totalRows: number
}

interface CSVConfig {
  delimiter: number
  encoding: string
  hasHeader: boolean
  showRowNum: boolean
}

const fileStore = useFileStore()
const loading = ref(false)
const showConfigDialog = ref(false)

// 编辑单元格状态
const editingCell = ref<{ row: number; col: number }>({ row: -1, col: -1 })
const editValue = ref<string>('')
const originalValue = ref<string>('')

// 监听编辑值变化，立即标记为已修改
watch(editValue, (newValue) => {
  if (editingCell.value.row !== -1 && editingCell.value.col !== -1) {
    if (newValue !== originalValue.value && currentFile.value) {
      fileStore.setDirty(currentFile.value.id, true)
    }
  }
})

// 当前激活的文件
const currentFile = computed(() => fileStore.activeFile?.file || null)
const tableData = computed(() => fileStore.activeFile?.data || [])

// 排序状态
const sortState = ref<{ prop: string | null; order: 'ascending' | 'descending' | null }>({
  prop: null,
  order: null
})

// 过滤状态: Map<列索引, 选中的值集合>
const filterState = ref<Map<number, Set<string>>>(new Map())

// 排序和过滤开关
const enableSort = ref(false)
const enableFilter = ref(false)
const LARGE_FILE_THRESHOLD = 50000 // 5万行以上为大文件

// 是否为大文件
const isLargeFile = computed(() => {
  return (currentFile.value?.totalRows || 0) > LARGE_FILE_THRESHOLD
})

// 大文件警告逻辑
const showLargeFileWarning = (featureName: string): Promise<boolean> => {
  return ElMessageBox.confirm(
    `当前文件有 ${currentFile.value?.totalRows} 行，启用${featureName}可能导致卡顿，确定开启吗？`,
    '大文件警告',
    {
      confirmButtonText: '强制开启',
      cancelButtonText: '取消',
      type: 'warning',
    }
  ).then(() => true).catch(() => false)
}

// 切换排序
const handleToggleSort = async (value: boolean) => {
  if (value && isLargeFile.value) {
    const confirmed = await showLargeFileWarning('排序')
    enableSort.value = confirmed
  } else {
    enableSort.value = value
    if (!value) {
      sortState.value = { prop: null, order: null }
    }
  }
}

// 切换过滤
const handleToggleFilter = async (value: boolean) => {
  if (value && isLargeFile.value) {
    const confirmed = await showLargeFileWarning('过滤')
    enableFilter.value = confirmed
  } else {
    enableFilter.value = value
    if (!value) {
      filterState.value = new Map()
    }
  }
}

// 过滤后的数据
const filteredTableData = computed(() => {
  let data = tableData.value

  // 应用过滤
  if (filterState.value.size > 0) {
    data = data.filter(row => {
      for (const [colIndex, allowedValues] of filterState.value.entries()) {
        const cellValue = row[colIndex] || ''
        if (!allowedValues.has(cellValue)) {
          return false
        }
      }
      return true
    })
  }

  return data
})

// 排序后的数据
const sortedTableData = computed(() => {
  const data = filteredTableData.value

  if (!sortState.value.prop || !sortState.value.order) {
    return data
  }

  const colIndex = parseInt(sortState.value.prop)
  const order = sortState.value.order

  return [...data].sort((a, b) => {
    const valA = a[colIndex] || ''
    const valB = b[colIndex] || ''

    // 尝试数值比较
    const numA = parseFloat(valA)
    const numB = parseFloat(valB)

    let result: number
    if (!isNaN(numA) && !isNaN(numB)) {
      result = numA - numB
    } else {
      result = valA.localeCompare(valB, 'zh-CN')
    }

    return order === 'ascending' ? result : -result
  })
})

// 获取列的唯一值（用于过滤选项）
const getColumnUniqueValues = (colIndex: number): string[] => {
  const values = new Set<string>()
  for (const row of tableData.value) {
    values.add(row[colIndex] || '')
  }
  return Array.from(values).sort((a, b) => a.localeCompare(b, 'zh-CN'))
}

// 获取列的过滤选项
const getColumnFilters = (colIndex: number) => {
  return getColumnUniqueValues(colIndex).map(value => ({
    text: value || '(空)',
    value: value
  }))
}

// 处理过滤
const handleFilterChange = (filters: Record<string, string[]>) => {
  const newFilterState = new Map<number, Set<string>>()

  for (const [prop, values] of Object.entries(filters)) {
    if (values && values.length > 0) {
      newFilterState.set(parseInt(prop), new Set(values))
    }
  }

  filterState.value = newFilterState
}

// 清除所有筛选
const clearAllFilters = () => {
  filterState.value = new Map()
  ElMessage.success('已清除所有筛选')
}

// 处理排序变化
const handleSortChange = ({ prop, order }: { prop: string; order: 'ascending' | 'descending' | null }) => {
  sortState.value = { prop, order }
}

// 监听活动文件变化，加载数据
watch(
  () => fileStore.activeFileId,
  async (newFileId) => {
    // 切换文件时重置排序、过滤和开关状态
    sortState.value = { prop: null, order: null }
    filterState.value = new Map()
    enableSort.value = false
    enableFilter.value = false

    if (newFileId && fileStore.activeFile) {
      // 如果当前文件还没有数据，加载数据
      if (fileStore.activeFile.data.length === 0) {
        await loadData(newFileId, 0, Math.min(100, fileStore.activeFile.file.totalRows))
      }
    }
  }
)

// 显示配置对话框
const handleOpenFile = () => {
  showConfigDialog.value = true
}

// 确认配置并打开文件
const handleConfigConfirm = async (config: CSVConfig) => {
  loading.value = true
  try {
    const file = await OpenCSVFile(config)
    if (file) {
      // 添加到 store
      fileStore.addFile(file, [])
      // 加载前 100 行数据
      await loadData(file.id, 0, Math.min(100, file.totalRows))
      ElMessage.success(`已打开文件: ${file.fileName}`)
    }
  } catch (error) {
    ElMessage.error('打开文件失败: ' + error)
  } finally {
    loading.value = false
  }
}

// 加载数据
const loadData = async (fileId: string, startRow: number, endRow: number) => {
  try {
    const chunk: DataChunk = await GetChunk(fileId, startRow, endRow)
    fileStore.updateFileData(fileId, chunk.data)
  } catch (error) {
    ElMessage.error('加载数据失败: ' + error)
  }
}

// 切换编辑模式
const handleToggleEditMode = async () => {
  if (!currentFile.value) return

  try {
    const newReadOnlyMode = await ToggleEditMode(currentFile.value.id)
    fileStore.setReadOnly(currentFile.value.id, newReadOnlyMode)
    ElMessage.success(newReadOnlyMode ? '已切换到只读模式' : '已切换到编辑模式')
  } catch (error) {
    ElMessage.error('切换模式失败: ' + error)
  }
}

// 切换首行是否为标题
const handleToggleHeader = (newHasHeader: boolean) => {
  if (!currentFile.value || !fileStore.activeFile) return

  const fileData = fileStore.activeFile

  if (newHasHeader) {
    // 启用首行：将第一行数据作为标题
    if (fileData.data.length > 0) {
      const newHeaders = fileData.data[0]
      const newData = fileData.data.slice(1)

      fileStore.updateFileHeaders(currentFile.value.id, newHeaders)
      fileStore.updateFileData(currentFile.value.id, newData)

      ElMessage.success('已将第一行设为标题')
    } else {
      // 数据为空，还原开关状态
      fileStore.setHasHeader(currentFile.value.id, false)
      ElMessage.warning('数据为空，无法设置标题行')
    }
  } else {
    // 禁用首行：将标题还原为数据，生成默认标题
    const oldHeaders = currentFile.value.headers
    const newData = [oldHeaders, ...fileData.data]
    const defaultHeaders = oldHeaders.map((_, index) => `列 ${index + 1}`)

    fileStore.updateFileHeaders(currentFile.value.id, defaultHeaders)
    fileStore.updateFileData(currentFile.value.id, newData)

    ElMessage.success('已取消首行标题')
  }
}

// 保存文件
const handleSave = async () => {
  if (!currentFile.value || !fileStore.activeFile) return

  if (currentFile.value.isReadOnly) {
    ElMessage.warning('只读模式下无法保存')
    return
  }

  // 如果正在编辑单元格，先完成编辑
  if (editingCell.value.row !== -1 && editingCell.value.col !== -1) {
    finishEdit(editingCell.value.row, editingCell.value.col)
  }

  if (!currentFile.value.isDirty) {
    ElMessage.info('没有需要保存的更改')
    return
  }

  try {
    loading.value = true
    await SaveCSVFile(currentFile.value.id, fileStore.activeFile.data)
    fileStore.setDirty(currentFile.value.id, false)
    ElMessage.success('保存成功')
  } catch (error) {
    ElMessage.error('保存失败: ' + error)
  } finally {
    loading.value = false
  }
}

// 开始编辑单元格
const startEdit = (rowIndex: number, colIndex: number) => {
  if (!currentFile.value || currentFile.value.isReadOnly) return

  const fileData = fileStore.activeFile
  if (!fileData || !fileData.data[rowIndex]) return

  editingCell.value = { row: rowIndex, col: colIndex }
  editValue.value = fileData.data[rowIndex][colIndex] || ''
  originalValue.value = editValue.value
}

// 完成编辑
const finishEdit = (rowIndex: number, colIndex: number) => {
  if (!currentFile.value) return

  const fileData = fileStore.activeFile
  if (!fileData || !fileData.data[rowIndex]) return

  // 如果值改变了，更新数据
  if (editValue.value !== originalValue.value) {
    fileData.data[rowIndex][colIndex] = editValue.value
    fileStore.setDirty(currentFile.value.id, true)
    ElMessage.success('单元格已更新')
  }

  // 重置编辑状态
  editingCell.value = { row: -1, col: -1 }
}

// 取消编辑
const cancelEdit = () => {
  editingCell.value = { row: -1, col: -1 }
  editValue.value = ''
}

// Ctrl+S 快捷键
const handleKeyDown = (e: KeyboardEvent) => {
  if (e.ctrlKey && e.key === 's') {
    e.preventDefault()
    handleSave()
  }
}

// 窗口关闭前检查未保存的更改
const handleBeforeUnload = (e: BeforeUnloadEvent) => {
  if (fileStore.hasUnsavedChanges) {
    e.preventDefault()
    e.returnValue = '有未保存的更改，确定要关闭吗？'
    return e.returnValue
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeyDown)
  window.addEventListener('beforeunload', handleBeforeUnload)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('beforeunload', handleBeforeUnload)
})
</script>

<template>
  <div class="csv-viewer">
    <!-- 顶部工具栏 -->
    <el-header class="header">
      <div class="toolbar">
        <el-button
          type="primary"
          :icon="'FolderOpened'"
          @click="handleOpenFile"
          :loading="loading"
        >
          打开 CSV 文件
        </el-button>

        <el-divider v-if="currentFile" direction="vertical" style="height: 32px;" />

        <!-- 编辑/只读模式切换 -->
        <el-button
          v-if="currentFile"
          :type="currentFile.isReadOnly ? 'warning' : 'default'"
          :icon="currentFile.isReadOnly ? 'Edit' : 'View'"
          @click="handleToggleEditMode"
        >
          {{ currentFile.isReadOnly ? '切换编辑' : '切换只读' }}
        </el-button>

        <!-- 保存按钮 -->
        <el-button
          v-if="currentFile && !currentFile.isReadOnly"
          type="success"
          :icon="'Check'"
          @click="handleSave"
          :disabled="!currentFile.isDirty"
          :loading="loading"
        >
          保存 (Ctrl+S)
        </el-button>

        <div v-if="currentFile" class="file-info">
          <span class="file-name">{{ currentFile.fileName }}</span>
          <span class="file-stats">
            总行数: {{ currentFile.totalRows }} | 列数: {{ currentFile.columnCount }}
          </span>
        </div>

        <div class="toolbar-right">
          <el-tag v-if="fileStore.fileCount > 0" type="info">
            已打开 {{ fileStore.fileCount }} 个文件
          </el-tag>
        </div>
      </div>
    </el-header>

    <!-- 标签页 -->
    <FileTabBar />

    <!-- 主内容区 -->
    <el-main class="main-content">
      <div v-if="!currentFile" class="empty-state">
        <el-empty description="" />
      </div>

      <div v-else class="table-container">
        <!-- 文件配置栏 -->
        <div class="file-config-bar">
          <span class="config-label">首行为标题</span>
          <el-switch
            v-model="currentFile.config.hasHeader"
            @change="handleToggleHeader"
            :active-color="'#409eff'"
            :inactive-color="'#dcdfe6'"
          />
          <el-tag size="small" :type="currentFile.config.hasHeader ? 'primary' : 'info'">
            {{ currentFile.config.hasHeader ? '表头已固定' : '全部为数据行' }}
          </el-tag>

          <el-divider direction="vertical" />

          <span class="config-label">排序</span>
          <el-switch
            v-model="enableSort"
            @change="handleToggleSort"
            :active-color="'#67c23a'"
            :inactive-color="'#dcdfe6'"
          />

          <el-divider direction="vertical" />

          <span class="config-label">过滤</span>
          <el-switch
            v-model="enableFilter"
            @change="handleToggleFilter"
            :active-color="'#67c23a'"
            :inactive-color="'#dcdfe6'"
          />

          <el-tag v-if="isLargeFile && !enableSort && !enableFilter" size="small" type="warning">
            大文件
          </el-tag>

          <template v-if="enableFilter && filterState.size > 0">
            <el-divider direction="vertical" />
            <el-button
              size="small"
              type="danger"
              text
              @click="clearAllFilters"
            >
              清除筛选 ({{ filterState.size }})
            </el-button>
          </template>
        </div>

        <!-- 表格 -->
        <el-table
          :data="sortedTableData"
          border
          stripe
          style="width: 100%"
          :height="fileStore.fileCount > 1 ? 'calc(100vh - 270px)' : 'calc(100vh - 230px)'"
          @sort-change="handleSortChange"
          @filter-change="handleFilterChange"
        >
          <!-- 行号列 -->
          <el-table-column
            v-if="currentFile.config.showRowNum"
            type="index"
            label="#"
            width="60"
            fixed
          />

          <!-- 数据列 -->
          <el-table-column
            v-for="(header, index) in currentFile.headers"
            :key="index"
            :prop="index.toString()"
            :label="header"
            :min-width="120"
            :sortable="enableSort ? 'custom' : false"
            :column-key="index.toString()"
            :filters="enableFilter ? getColumnFilters(index) : undefined"
            :filter-multiple="true"
          >
            <template #default="{ row, $index }">
              <div
                v-if="!currentFile.isReadOnly"
                class="editable-cell"
                @dblclick="startEdit($index, index)"
              >
                <el-input
                  v-if="editingCell.row === $index && editingCell.col === index"
                  v-model="editValue"
                  size="small"
                  @blur="finishEdit($index, index)"
                  @keyup.enter="finishEdit($index, index)"
                  @keyup.esc="cancelEdit"
                  ref="editInput"
                  autofocus
                />
                <span v-else class="cell-content">
                  {{ row[index] }}
                </span>
              </div>
              <span v-else>{{ row[index] }}</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-main>

    <!-- 底部状态栏 -->
    <el-footer v-if="currentFile" height="40px" class="footer">
      <div class="status-bar">
        <span>{{ currentFile.isReadOnly ? '只读模式' : '编辑模式' }}</span>
        <span>编码: {{ currentFile.config.encoding }}</span>
        <span>分隔符: {{ String.fromCharCode(currentFile.config.delimiter) }}</span>
        <span v-if="filterState.size > 0" class="filter-status">
          显示 {{ filteredTableData.length }} / {{ tableData.length }} 行
        </span>
        <span v-if="currentFile.isDirty" class="dirty-status">
          <el-icon color="#f56c6c"><component :is="'Warning'" /></el-icon>
          未保存
        </span>
      </div>
    </el-footer>

    <!-- 配置对话框 -->
    <OpenFileDialog
      v-model="showConfigDialog"
      @confirm="handleConfigConfirm"
    />
  </div>
</template>

<style scoped>
.csv-viewer {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background-color: #f5f7fa;
}

.header {
  background-color: #fff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 16px 20px;
  height: auto !important;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  width: 100%;
}

.toolbar-right {
  margin-left: auto;
}

.file-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.file-name {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}

.file-stats {
  font-size: 12px;
  color: #909399;
}

.main-content {
  flex: 1;
  padding: 20px;
  overflow: hidden;
}

.empty-state {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.table-container {
  background-color: #fff;
  border-radius: 4px;
  padding: 16px;
  height: 100%;
}

.file-config-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
  margin-bottom: 12px;
  background-color: #f5f7fa;
  border-radius: 4px;
  border: 1px solid #e4e7ed;
}

.config-label {
  font-size: 13px;
  color: #606266;
  font-weight: 500;
}

.footer {
  background-color: #fff;
  border-top: 1px solid #e4e7ed;
  padding: 0 20px;
  display: flex;
  align-items: center;
}

.status-bar {
  display: flex;
  gap: 20px;
  font-size: 12px;
  color: #606266;
}

.dirty-status {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #f56c6c;
}

.filter-status {
  color: #409eff;
  font-weight: 500;
}

/* 可编辑单元格样式 */
.editable-cell {
  cursor: pointer;
  min-height: 23px;
  padding: 2px;
  border-radius: 2px;
  transition: background-color 0.2s;
}

.editable-cell:hover {
  background-color: #f0f9ff;
}

.cell-content {
  display: block;
  padding: 4px 8px;
}

:deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px #409eff inset;
}
</style>
