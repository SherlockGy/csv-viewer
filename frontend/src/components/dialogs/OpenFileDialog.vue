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
const selectedDelimiter = ref<string>('comma')
const selectedEncoding = ref<string>('UTF-8')
const hasHeader = ref<boolean>(true)
const showRowNum = ref<boolean>(true)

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
  const delimiterOption = delimiterOptions.find(d => d.value === selectedDelimiter.value)
  const config: CSVConfig = {
    delimiter: delimiterOption?.code || 44,
    encoding: selectedEncoding.value,
    hasHeader: hasHeader.value,
    showRowNum: showRowNum.value,
  }

  emit('confirm', config)
  dialogVisible.value = false
}

// 重置为默认值
const handleReset = () => {
  selectedDelimiter.value = 'comma'
  selectedEncoding.value = 'UTF-8'
  hasHeader.value = true
  showRowNum.value = true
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
        <el-radio-group v-model="selectedDelimiter">
          <el-radio
            v-for="option in delimiterOptions"
            :key="option.value"
            :label="option.value"
            border
          >
            {{ option.label }}
          </el-radio>
        </el-radio-group>
      </el-form-item>

      <!-- 编码选择 -->
      <el-form-item label="文件编码">
        <el-select v-model="selectedEncoding" placeholder="请选择编码">
          <el-option
            v-for="option in encodingOptions"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          />
        </el-select>
      </el-form-item>

      <!-- 标题行选项 -->
      <el-form-item label="文件选项">
        <div style="display: flex; flex-direction: column; gap: 8px;">
          <el-checkbox v-model="hasHeader">
            第一行为标题行（固定不滚动）
          </el-checkbox>
          <el-checkbox v-model="showRowNum">
            显示行号
          </el-checkbox>
        </div>
      </el-form-item>

      <!-- 说明 -->
      <el-alert
        title="提示"
        type="info"
        :closable="false"
        show-icon
        style="margin-top: 12px;"
      >
        <template #default>
          <p style="margin: 0; font-size: 12px;">
            打开文件后会自动检测最佳配置，您也可以在此手动设置。
          </p>
        </template>
      </el-alert>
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

<style scoped>
:deep(.el-radio-group) {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

:deep(.el-radio.is-bordered) {
  margin-right: 0;
}
</style>
