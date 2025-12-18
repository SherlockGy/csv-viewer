<script lang="ts" setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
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
const tableRef = ref()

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
const PREVIEW_ROW_COUNT = 500 // 大文件预览行数

// 区域选择状态
interface SelectionState {
  startRow: number
  startCol: number
  endRow: number
  endCol: number
}
const selectionStart = ref<{ row: number; col: number } | null>(null)
const selectionEnd = ref<{ row: number; col: number } | null>(null)
const isSelecting = ref(false)

// 鼠标按下：开始选择
const handleCellMouseDown = (rowIndex: number, colIndex: number) => {
  isSelecting.value = true
  selectionStart.value = { row: rowIndex, col: colIndex }
  selectionEnd.value = { row: rowIndex, col: colIndex }
  
  // 清除浏览器默认选区，防止冲突
  window.getSelection()?.removeAllRanges()
}

// 鼠标进入：更新选择范围
const handleCellMouseEnter = (rowIndex: number, colIndex: number) => {
  if (isSelecting.value) {
    selectionEnd.value = { row: rowIndex, col: colIndex }
  }
}

// 鼠标松开：结束选择
const handleGlobalMouseUp = () => {
  isSelecting.value = false
}

// 计算当前选中区域的归一化坐标（处理反向选择）
const getNormalizedSelection = () => {
  if (!selectionStart.value || !selectionEnd.value) return null
  
  const minRow = Math.min(selectionStart.value.row, selectionEnd.value.row)
  const maxRow = Math.max(selectionStart.value.row, selectionEnd.value.row)
  const minCol = Math.min(selectionStart.value.col, selectionEnd.value.col)
  const maxCol = Math.max(selectionStart.value.col, selectionEnd.value.col)
  
  return { minRow, maxRow, minCol, maxCol }
}

// 单元格样式类（用于区域高亮）
const tableCellClassName = ({ rowIndex, columnIndex }: { rowIndex: number, columnIndex: number }) => {
  // 注意：Element Plus 的 columnIndex 可能包含索引列等，这里我们需要对应数据的列索引
  // 但是我们在 el-table-column 上绑定事件时用的是 v-for 的 index
  // 实际上 Element Plus 的 cell-class-name 回调里的 columnIndex 是渲染的列索引，
  // 如果有 fixed 列或 index 列，这个索引会偏移。
  // 更可靠的方法是在 template 里通过 style 或 class 动态绑定，或者在这里仔细处理偏移。
  // 鉴于我们会在 template 里直接绑定 class，这里主要用于处理非模板能覆盖的情况，
  // 或者我们可以直接依赖 column-key，如果设置了的话。
  
  // 实际上，更简单的做法是在 el-table-column 的 template 内部 div 上加 class。
  // 但为了背景色填满单元格，cell-class-name 是最好的。
  
  // 修正：我们将在 template 的 div 中控制高亮，或者通过这里判断。
  // 由于 columnIndex 包含“行号列”，如果 showRowNum 为 true，数据列索引 = columnIndex - 1
  let dataColIndex = columnIndex
  if (currentFile.value?.config.showRowNum) {
    dataColIndex = columnIndex - 1
  }
  
  const sel = getNormalizedSelection()
  if (sel && 
      rowIndex >= sel.minRow && rowIndex <= sel.maxRow &&
      dataColIndex >= sel.minCol && dataColIndex <= sel.maxCol) {
    return 'selected-cell'
  }
  
  return ''
}

// 复制选中区域
const copySelection = async () => {
  const sel = getNormalizedSelection()
  if (!sel) return
  
  const data = sortedTableData.value
  const rows: string[] = []
  
  for (let i = sel.minRow; i <= sel.maxRow; i++) {
    const rowData = data[i]
    if (!rowData) continue
    
    const rowCells: string[] = []
    for (let j = sel.minCol; j <= sel.maxCol; j++) {
      rowCells.push(rowData[j] || '')
    }
    rows.push(rowCells.join('\t'))
  }
  
  const text = rows.join('\n')
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success(`已复制 ${rows.length} 行 x ${sel.maxCol - sel.minCol + 1} 列`)
  } catch (err) {
    ElMessage.error('复制失败')
  }
}

// 是否为大文件
const isLargeFile = computed(() => {
  return (currentFile.value?.totalRows || 0) > LARGE_FILE_THRESHOLD
})

// 是否允许编辑
const canEdit = computed(() => {
  if (!currentFile.value || !fileStore.activeFile) return false
  // 大文件不允许编辑
  if (currentFile.value.totalRows > LARGE_FILE_THRESHOLD) return false
  // 过滤模式下不允许编辑
  if (enableFilter.value) return false
  // 排序模式下不允许编辑
  if (enableSort.value) return false
  // 数据未完整加载时不允许编辑
  if (!fileStore.activeFile.isFullyLoaded) return false
  return true
})

// 不可编辑的原因
const editDisabledReason = computed(() => {
  if (!currentFile.value) return ''
  if (currentFile.value.totalRows > LARGE_FILE_THRESHOLD) {
    return `大文件（${currentFile.value.totalRows} 行）不支持编辑`
  }
  if (enableFilter.value) return '过滤模式下禁止编辑，请先关闭过滤'
  if (enableSort.value) return '排序模式下禁止编辑，请先关闭排序'
  if (!fileStore.activeFile?.isFullyLoaded) return '数据加载中...'
  return ''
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
  async (newFileId, oldFileId) => {
    // 保存旧文件的滚动位置
    if (oldFileId && tableRef.value) {
      const scrollWrapper = tableRef.value.scrollBarRef?.wrapRef
      if (scrollWrapper) {
        fileStore.setScrollPosition(oldFileId, scrollWrapper.scrollTop)
      }
    }

    // 切换文件时重置排序、过滤和开关状态
    sortState.value = { prop: null, order: null }
    filterState.value = new Map()
    enableSort.value = false
    enableFilter.value = false

    if (newFileId && fileStore.activeFile) {
      // 如果当前文件还没有数据，加载数据
      if (fileStore.activeFile.data.length === 0) {
        const totalRows = fileStore.activeFile.file.totalRows
        // 小文件：加载全部数据以支持编辑
        if (totalRows <= LARGE_FILE_THRESHOLD) {
          await loadData(newFileId, 0, totalRows)
          fileStore.setFullyLoaded(newFileId, true)
        } else {
          // 大文件：只加载部分行预览
          await loadData(newFileId, 0, Math.min(PREVIEW_ROW_COUNT, totalRows))
          fileStore.setFullyLoaded(newFileId, false)
        }
      }

      // 恢复新文件的滚动位置
      nextTick(() => {
        if (tableRef.value?.setScrollTop) {
          const savedPosition = fileStore.getScrollPosition(newFileId)
          tableRef.value.setScrollTop(savedPosition)
        }
      })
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
      // 根据文件大小决定加载策略
      if (file.totalRows <= LARGE_FILE_THRESHOLD) {
        // 小文件：加载全部数据以支持编辑
        await loadData(file.id, 0, file.totalRows)
        fileStore.setFullyLoaded(file.id, true)
      } else {
        // 大文件：只加载部分行预览
        await loadData(file.id, 0, Math.min(PREVIEW_ROW_COUNT, file.totalRows))
        fileStore.setFullyLoaded(file.id, false)
      }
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

  // 如果试图进入编辑模式但不满足条件，阻止切换
  if (currentFile.value.isReadOnly && !canEdit.value) {
    ElMessage.warning(editDisabledReason.value)
    return
  }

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

  // 安全检查：确保数据完整加载
  if (!fileStore.activeFile.isFullyLoaded) {
    ElMessage.error('数据不完整，无法保存')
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
  // 检查是否允许编辑
  if (!canEdit.value) {
    ElMessage.warning(editDisabledReason.value)
    return
  }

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

// Ctrl+S 快捷键 / Ctrl+C 复制
const handleKeyDown = (e: KeyboardEvent) => {
  // Ctrl+S 保存
  if (e.ctrlKey && e.key === 's') {
    e.preventDefault()
    handleSave()
  }
  // Ctrl+C 复制
  if (e.ctrlKey && e.key === 'c') {
    // 如果有选中区域，且当前不在编辑输入框中（避免干扰正常的文本复制）
    if (selectionStart.value && selectionEnd.value) {
      const activeElement = document.activeElement
      if (activeElement && (activeElement.tagName === 'INPUT' || activeElement.tagName === 'TEXTAREA')) {
        return
      }
      e.preventDefault()
      copySelection()
    }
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
  window.addEventListener('mouseup', handleGlobalMouseUp)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('beforeunload', handleBeforeUnload)
  window.removeEventListener('mouseup', handleGlobalMouseUp)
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
          :disabled="!canEdit && currentFile.isReadOnly"
          :title="!canEdit ? editDisabledReason : ''"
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

        <!-- 大文件预览提示 -->
        <el-alert
          v-if="isLargeFile && currentFile"
          class="preview-notice"
          :title="`仅预览前 ${PREVIEW_ROW_COUNT} 行，共 ${currentFile.totalRows.toLocaleString()} 行`"
          type="warning"
          :closable="false"
          show-icon
        />

        <!-- 表格 -->
        <el-table
          ref="tableRef"
          :data="sortedTableData"
          border
          stripe
          style="width: 100%"
          :height="isLargeFile ? 'calc(100vh - 320px)' : 'calc(100vh - 270px)'"
          @sort-change="handleSortChange"
          @filter-change="handleFilterChange"
          :cell-class-name="tableCellClassName"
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
                class="cell-wrapper"
                @mousedown="handleCellMouseDown($index, index)"
                @mouseenter="handleCellMouseEnter($index, index)"
              >
                <div
                  v-if="!currentFile.isReadOnly && canEdit"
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
                <span v-else class="cell-content">{{ row[index] }}</span>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-main>

    <!-- 底部状态栏 -->
    <el-footer v-if="currentFile" height="40px" class="footer">
      <div class="status-bar">
        <span>{{ currentFile.isReadOnly ? '只读模式' : '编辑模式' }}</span>
        <el-tag v-if="isLargeFile" size="small" type="warning">
          大文件（仅预览）
        </el-tag>
        <el-tag v-else-if="enableSort || enableFilter" size="small" type="info">
          {{ editDisabledReason }}
        </el-tag>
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

.preview-notice {
  margin-bottom: 12px;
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

/* 区域选择样式 */
.cell-wrapper {
  height: 100%;
  width: 100%;
  /* 确保占据整个单元格空间，以便响应鼠标事件 */
  min-height: 23px; 
}

/* 选中单元格高亮 */
:deep(.el-table .selected-cell) {
  background-color: #e6f7ff !important;
}

/* 修复：确保单元格内容也是 block 且填充，否则鼠标事件有空隙 */
.cell-content {
  display: block;
  padding: 4px 8px;
  height: 100%;
  user-select: none; /* 防止原生文本选择干扰拖拽 */
}
</style>
