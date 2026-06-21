<template>
  <div class="watermark-panel">
    <div class="panel-header">
      <h3>水印管理</h3>
      <el-upload
        :show-file-list="false"
        :before-upload="beforeUpload"
        :http-request="handleUpload"
        accept="image/png"
      >
        <el-button type="primary" :icon="Upload" :loading="uploading">
          上传水印
        </el-button>
        <template #tip>
          <div class="upload-tip">支持 PNG 格式，建议尺寸 120px 宽</div>
        </template>
      </el-upload>
    </div>

    <div v-if="loading" class="loading">
      <el-icon class="is-loading" :size="32"><Loading /></el-icon>
      <span>加载中...</span>
    </div>

    <div v-else-if="!watermarks.length" class="empty">
      <el-icon :size="48" color="#475569"><Picture /></el-icon>
      <p>暂无水印</p>
      <span>上传 PNG 图片作为视频水印</span>
    </div>

    <div v-else class="watermark-grid">
      <div
        v-for="wm in watermarks"
        :key="wm.id"
        class="watermark-card"
        :class="{ selected: selectedId === wm.id }"
        @click="$emit('select', wm)"
      >
        <div class="wm-preview">
          <img :src="wm.url + '?t=' + wm.created_at" :alt="wm.name" />
        </div>
        <div class="wm-info">
          <span class="wm-name" :title="wm.name">{{ wm.name }}</span>
          <span class="wm-size">{{ formatSize(wm.size) }}</span>
        </div>
        <div class="wm-actions">
          <el-popconfirm
            title="确认删除此水印？"
            confirm-button-text="删除"
            cancel-button-text="取消"
            confirm-button-type="danger"
            @confirm="onDelete(wm.id)"
          >
            <template #reference>
              <el-button type="danger" link :icon="Delete" size="small" />
            </template>
          </el-popconfirm>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Upload, Delete, Picture, Loading } from '@element-plus/icons-vue'
import { watermarkAPI } from '../api'

defineProps({
  selectedId: {
    type: String,
    default: ''
  }
})

defineEmits(['select'])

const watermarks = ref([])
const loading = ref(false)
const uploading = ref(false)

const loadWatermarks = async () => {
  loading.value = true
  try {
    watermarks.value = await watermarkAPI.list()
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const beforeUpload = (file) => {
  if (!file.type.includes('png') && !file.name.toLowerCase().endsWith('.png')) {
    ElMessage.error('请上传 PNG 格式的图片')
    return false
  }
  if (file.size > 5 * 1024 * 1024) {
    ElMessage.error('图片大小不能超过 5MB')
    return false
  }
  return true
}

const handleUpload = async ({ file }) => {
  uploading.value = true
  try {
    const wm = await watermarkAPI.upload(file)
    if (wm) {
      ElMessage.success('水印上传成功')
      await loadWatermarks()
    }
  } catch (e) {
    ElMessage.error(e?.response?.data?.error || '上传失败')
  } finally {
    uploading.value = false
  }
}

const onDelete = async (id) => {
  try {
    await watermarkAPI.remove(id)
    ElMessage.success('已删除')
    await loadWatermarks()
  } catch (e) {
    ElMessage.error(e?.response?.data?.error || '删除失败')
  }
}

const formatSize = (bytes) => {
  if (!bytes) return '0 B'
  if (bytes >= 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(2)} MB`
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${bytes} B`
}

onMounted(loadWatermarks)

defineExpose({ loadWatermarks })
</script>

<style scoped>
.watermark-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 12px;
  border-bottom: 1px solid #334155;
}

.panel-header h3 {
  font-size: 15px;
  font-weight: 600;
  color: #e2e8f0;
  margin: 0;
}

.upload-tip {
  font-size: 11px;
  color: #64748b;
  margin-top: 4px;
}

.loading,
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 20px;
  gap: 8px;
  color: #64748b;
}

.empty p {
  margin: 8px 0 0 0;
  font-size: 14px;
  color: #94a3b8;
}

.empty span {
  font-size: 12px;
}

.watermark-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
}

.watermark-card {
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 10px;
  padding: 12px;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.watermark-card:hover {
  border-color: #475569;
  transform: translateY(-1px);
}

.watermark-card.selected {
  border-color: #3b82f6;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2);
}

.wm-preview {
  aspect-ratio: 16/9;
  background: #0f172a;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.wm-preview img {
  max-width: 80%;
  max-height: 80%;
  object-fit: contain;
}

.wm-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}

.wm-name {
  font-size: 12px;
  color: #e2e8f0;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}

.wm-size {
  font-size: 11px;
  color: #64748b;
  flex-shrink: 0;
}

.wm-actions {
  display: flex;
  justify-content: flex-end;
  padding-top: 4px;
  border-top: 1px dashed #334155;
}
</style>
