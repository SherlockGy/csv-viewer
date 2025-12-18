import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface CSVFile {
  id: string
  fileName: string
  totalRows: number
  columnCount: number
  headers: string[]
  isDirty: boolean
  isReadOnly: boolean
  modifiedAt: string
  config: {
    delimiter: number
    encoding: string
    hasHeader: boolean
    showRowNum: boolean
  }
}

export interface FileData {
  file: CSVFile
  data: string[][]  // 当前加载的数据
  isFullyLoaded: boolean  // 数据是否已完整加载
  scrollTop: number  // 表格滚动位置
}

export const useFileStore = defineStore('files', () => {
  // 状态
  const openFiles = ref<FileData[]>([])
  const activeFileId = ref<string | null>(null)

  // 计算属性
  const activeFile = computed(() => {
    if (!activeFileId.value) return null
    return openFiles.value.find(f => f.file.id === activeFileId.value) || null
  })

  const hasUnsavedChanges = computed(() => {
    return openFiles.value.some(f => f.file.isDirty)
  })

  const fileCount = computed(() => openFiles.value.length)

  // 方法
  const addFile = (file: CSVFile, data: string[][] = []) => {
    // 检查文件是否已打开
    const existingIndex = openFiles.value.findIndex(f => f.file.id === file.id)
    if (existingIndex !== -1) {
      // 如果已打开，切换到该文件
      activeFileId.value = file.id
      return
    }

    openFiles.value.push({ file, data, isFullyLoaded: false, scrollTop: 0 })
    activeFileId.value = file.id
  }

  const removeFile = (fileId: string) => {
    const index = openFiles.value.findIndex(f => f.file.id === fileId)
    if (index === -1) return

    openFiles.value.splice(index, 1)

    // 如果关闭的是当前激活的文件，切换到其他文件
    if (activeFileId.value === fileId) {
      if (openFiles.value.length > 0) {
        // 优先选择前一个，如果没有则选择第一个
        const newIndex = Math.max(0, index - 1)
        activeFileId.value = openFiles.value[newIndex]?.file.id || null
      } else {
        activeFileId.value = null
      }
    }
  }

  const updateFileData = (fileId: string, data: string[][]) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.data = data
    }
  }

  const setActiveFile = (fileId: string) => {
    const exists = openFiles.value.some(f => f.file.id === fileId)
    if (exists) {
      activeFileId.value = fileId
    }
  }

  const setDirty = (fileId: string, dirty: boolean) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.file.isDirty = dirty
    }
  }

  const setReadOnly = (fileId: string, readOnly: boolean) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.file.isReadOnly = readOnly
    }
  }

  const updateFileHeaders = (fileId: string, headers: string[]) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.file.headers = headers
      fileData.file.columnCount = headers.length
    }
  }

  const setHasHeader = (fileId: string, hasHeader: boolean) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.file.config.hasHeader = hasHeader
    }
  }

  const setFullyLoaded = (fileId: string, loaded: boolean) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.isFullyLoaded = loaded
    }
  }

  const setScrollPosition = (fileId: string, top: number) => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    if (fileData) {
      fileData.scrollTop = top
    }
  }

  const getScrollPosition = (fileId: string): number => {
    const fileData = openFiles.value.find(f => f.file.id === fileId)
    return fileData?.scrollTop ?? 0
  }

  const clearAll = () => {
    openFiles.value = []
    activeFileId.value = null
  }

  return {
    // 状态
    openFiles,
    activeFileId,
    // 计算属性
    activeFile,
    hasUnsavedChanges,
    fileCount,
    // 方法
    addFile,
    removeFile,
    updateFileData,
    setActiveFile,
    setDirty,
    setReadOnly,
    updateFileHeaders,
    setHasHeader,
    setFullyLoaded,
    setScrollPosition,
    getScrollPosition,
    clearAll,
  }
})
