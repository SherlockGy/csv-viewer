<script lang="ts" setup>
import { ref, computed } from 'vue'

interface Props {
  modelValue: boolean
}

interface CSVConfig {
  delimiter: number
  encoding: string
  hasHeader: boolean
  showRowNum: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'confirm': [config: CSVConfig]
}>()

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// 配置选项
const autoDetectDelimiter = ref<boolean>(true)
const autoDetectEncoding = ref<boolean>(true)
const selectedDelimiter = ref<string>('comma')
const selectedEncoding = ref<string>('UTF-8')

// 分隔符选项
const delimiterOptions = [
  { label: '逗号 (,)', value: 'comma', code: 44 },
  { label: '分号 (;)', value: 'semicolon', code: 59 },
  { label: '管道 (|)', value: 'pipe', code: 124 },
  { label: '制表符 (Tab)', value: 'tab', code: 9 },
]

// 编码选项
const encodingOptions = [
  { label: 'UTF-8', value: 'UTF-8' },
  { label: 'GBK', value: 'GBK' },
  { label: 'GB18030', value: 'GB18030' },
  { label: 'GB2312', value: 'GB2312' },
]

// 确认打开
const handleConfirm = () => {
  const config: CSVConfig = {
    delimiter: autoDetectDelimiter.value
      ? 0  // 0 表示自动检测
      : (delimiterOptions.find(d => d.value === selectedDelimiter.value)?.code || 44),
    encoding: autoDetectEncoding.value ? 'auto' : selectedEncoding.value,
    hasHeader: false,  // 默认无标题行，后续可配置
    showRowNum: true,  // 总是显示行号
  }

  emit('confirm', config)
  dialogVisible.value = false
}

// 重置为默认值
const handleReset = () => {
  autoDetectDelimiter.value = true
  autoDetectEncoding.value = true
  selectedDelimiter.value = 'comma'
  selectedEncoding.value = 'UTF-8'
}
</script>

<template>
  <el-dialog
    v-model="dialogVisible"
    title="打开 CSV 文件 - 配置"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form label-width="100px">
      <!-- 分隔符选择 -->
      <el-form-item label="分隔符">
        <div style="display: flex; flex-direction: column; gap: 8px; width: 100%;">
          <el-checkbox v-model="autoDetectDelimiter">
            自动检测分隔符（推荐）
          </el-checkbox>
          <el-select
            v-model="selectedDelimiter"
            :disabled="autoDetectDelimiter"
            placeholder="请选择分隔符"
            style="width: 200px;"
          >
            <el-option
              v-for="option in delimiterOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </div>
      </el-form-item>

      <!-- 编码选择 -->
      <el-form-item label="文件编码">
        <div style="display: flex; flex-direction: column; gap: 8px; width: 100%;">
          <el-checkbox v-model="autoDetectEncoding">
            自动检测编码（推荐）
          </el-checkbox>
          <el-select
            v-model="selectedEncoding"
            :disabled="autoDetectEncoding"
            placeholder="请选择编码"
            style="width: 200px;"
          >
            <el-option
              v-for="option in encodingOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </div>
      </el-form-item>

    </el-form>

    <template #footer>
      <div style="display: flex; justify-content: space-between;">
        <el-button @click="handleReset">重置为默认</el-button>
        <div>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleConfirm">
            确定并选择文件
          </el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

