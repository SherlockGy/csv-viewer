<script lang="ts" setup>
import { computed } from 'vue'
import { useFileStore } from '../../stores/fileStore'
import { ElMessageBox } from 'element-plus'
import { CloseFile } from '../../../wailsjs/go/main/App'

const fileStore = useFileStore()

// 计算属性
const openTabs = computed(() =>
  fileStore.openFiles.map(fd => ({
    id: fd.file.id,
    name: fd.file.fileName,
    isDirty: fd.file.isDirty,
  }))
)

const activeTab = computed({
  get: () => fileStore.activeFileId || '',
  set: (val) => {
    if (val) {
      fileStore.setActiveFile(val)
    }
  }
})

// 关闭标签页
const handleTabRemove = async (fileId: string) => {
  const fileData = fileStore.openFiles.find(f => f.file.id === fileId)
  if (!fileData) return

  // 检查是否有未保存的更改
  if (fileData.file.isDirty) {
    try {
      await ElMessageBox.confirm(
        '文件有未保存的更改，确定要关闭吗？',
        '确认关闭',
        {
          confirmButtonText: '关闭',
          cancelButtonText: '取消',
          type: 'warning',
        }
      )
    } catch {
      // 用户取消
      return
    }
  }

  // 调用后端关闭文件
  try {
    await CloseFile(fileId)
    fileStore.removeFile(fileId)
  } catch (error) {
    console.error('关闭文件失败:', error)
  }
}
</script>

<template>
  <div v-if="openTabs.length > 0" class="file-tab-bar">
    <el-tabs
      v-model="activeTab"
      type="card"
      closable
      @tab-remove="handleTabRemove"
    >
      <el-tab-pane
        v-for="tab in openTabs"
        :key="tab.id"
        :name="tab.id"
        :closable="true"
      >
        <template #label>
          <div class="tab-label">
            <span>{{ tab.name }}</span>
            <el-icon v-if="tab.isDirty" class="dirty-indicator" color="#f56c6c">
              <component :is="'CircleFilled'" />
            </el-icon>
          </div>
        </template>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped>
.file-tab-bar {
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
}

.tab-label {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dirty-indicator {
  font-size: 8px;
}

:deep(.el-tabs__header) {
  margin: 0;
}

:deep(.el-tabs__nav) {
  border: none;
}

:deep(.el-tabs__item) {
  border: none !important;
  border-right: 1px solid #e4e7ed !important;
}

:deep(.el-tabs__item.is-active) {
  background-color: #f5f7fa;
}
</style>
