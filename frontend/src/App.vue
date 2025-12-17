<script lang="ts" setup>
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { OpenCSVFile, GetChunk } from '../wailsjs/go/main/App'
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

// 当前激活的文件
const currentFile = computed(() => fileStore.activeFile?.file || null)
const tableData = computed(() => fileStore.activeFile?.data || [])

// 监听活动文件变化，加载数据
watch(
  () => fileStore.activeFileId,
  async (newFileId) => {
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
        <el-empty description="请打开一个 CSV 文件开始查看">
          <el-button type="primary" @click="handleOpenFile">打开文件</el-button>
        </el-empty>
      </div>

      <div v-else class="table-container">
        <!-- 表格 -->
        <el-table
          :data="tableData"
          border
          stripe
          style="width: 100%"
          :height="fileStore.fileCount > 1 ? 'calc(100vh - 220px)' : 'calc(100vh - 180px)'"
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
          >
            <template #default="{ row }">
              {{ row[index] }}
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
</style>
