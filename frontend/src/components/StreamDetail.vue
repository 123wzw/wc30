<template>
  <div class="stream-detail" v-if="stream">
    <div class="detail-header">
      <div class="stream-info">
        <div class="title-row">
          <h2>{{ stream.name }}</h2>
          <span class="status-tag large" :class="`status-${stream.status}`">
            <span class="status-dot"></span>
            {{ getStatusText(stream.status) }}
          </span>
        </div>
        <div class="meta-row">
          <div class="meta-item">
            <span class="meta-label">ID</span>
            <span class="meta-value mono">{{ stream.id }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-label">输入</span>
            <span class="meta-value truncate" :title="stream.input_url">{{ stream.input_url }}</span>
          </div>
          <div v-if="stream.uptime_seconds" class="meta-item">
            <span class="meta-label">运行时长</span>
            <span class="meta-value">{{ formatUptime(stream.uptime_seconds) }}</span>
          </div>
        </div>
      </div>

      <div class="stream-actions">
        <el-button
          v-if="stream.status === 'idle' || stream.status === 'error'"
          type="success"
          :icon="VideoPlay"
          @click="onStart"
          :loading="starting"
        >
          启动流
        </el-button>
        <el-button
          v-if="stream.status === 'running' || stream.status === 'starting'"
          type="warning"
          :icon="VideoPause"
          @click="onStop"
          :loading="stopping"
        >
          停止
        </el-button>
        <el-popconfirm
          title="确认删除此流？"
          confirm-button-text="删除"
          cancel-button-text="取消"
          confirm-button-type="danger"
          @confirm="onDelete"
        >
          <template #reference>
            <el-button type="danger" plain :icon="Delete">删除</el-button>
          </template>
        </el-popconfirm>
      </div>
    </div>

    <div v-if="stream.error" class="error-banner">
      <el-icon :size="18"><WarningFilled /></el-icon>
      <span>{{ stream.error }}</span>
    </div>

    <div class="grid-layout">
      <div class="left-col">
        <div class="section">
          <div class="section-title">
            <el-icon color="#3b82f6"><Monitor /></el-icon>
            <span>HLS 预览</span>
          </div>
          <VideoPlayer :stream="stream" />
        </div>

        <div class="section">
          <div class="section-title">
            <el-icon color="#f59e0b"><Share /></el-icon>
            <span>分发目标 ({{ stream.targets?.length || 0 }})</span>
          </div>

          <div v-if="!stream.targets?.length" class="empty-targets">
            <el-icon :size="32" color="#475569"><SetUp /></el-icon>
            <p>暂无分发目标</p>
          </div>

          <div v-else class="targets-list">
            <div
              v-for="target in stream.targets"
              :key="target.id"
              class="target-item"
            >
              <div class="target-icon" :class="`type-${target.type?.toLowerCase() || 'rtmp'}`">
                <span>{{ (target.type || 'RTMP').toUpperCase() }}</span>
              </div>
              <div class="target-content">
                <div class="target-header">
                  <span class="target-name">{{ target.name }}</span>
                  <div class="target-status-group">
                    <span v-if="target.retry_count > 0" class="retry-badge">
                      重试 {{ target.retry_count }}
                    </span>
                    <span class="target-status" :class="`status-${target.status}`">
                      {{ getStatusText(target.status) }}
                    </span>
                  </div>
                </div>
                <div class="target-url" :title="target.url">{{ target.url }}</div>
                <div v-if="target.error" class="target-error">{{ target.error }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="right-col">
        <div class="section">
          <div class="section-title">
            <el-icon color="#10b981"><DataBoard /></el-icon>
            <span>实时指标</span>
          </div>

          <div class="metrics-grid">
            <div class="metric-card">
              <div class="metric-label">输出码率</div>
              <div class="metric-value">
                {{ formatBitrate(stream.metrics?.output_bitrate) }}
                <span class="metric-unit">kbps</span>
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">输出帧率</div>
              <div class="metric-value">
                {{ (stream.metrics?.output_framerate || 0).toFixed(1) }}
                <span class="metric-unit">fps</span>
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">输出数据</div>
              <div class="metric-value">
                {{ formatBytes(stream.metrics?.output_bytes) }}
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">分辨率</div>
              <div class="metric-value small">
                {{ stream.metrics?.width || '-' }} × {{ stream.metrics?.height || '-' }}
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">已处理帧</div>
              <div class="metric-value">
                {{ formatNumber(stream.metrics?.frames_processed) }}
                <span class="metric-unit">帧</span>
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">丢帧数</div>
              <div class="metric-value" :class="{ danger: (stream.metrics?.dropped_frames || 0) > 0 }">
                {{ formatNumber(stream.metrics?.dropped_frames) }}
                <span class="metric-unit">帧</span>
              </div>
            </div>
          </div>
        </div>

        <div class="section">
          <div class="section-title">
            <el-icon color="#8b5cf6"><TrendCharts /></el-icon>
            <span>监控图表</span>
          </div>
          <MetricsCharts :metrics-history="metricsHistory" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoPlay, VideoPause, Delete, WarningFilled } from '@element-plus/icons-vue'
import { useStreamStore } from '../stores/stream'
import VideoPlayer from './VideoPlayer.vue'
import MetricsCharts from './MetricsCharts.vue'

const streamStore = useStreamStore()
const starting = ref(false)
const stopping = ref(false)

const stream = computed(() => streamStore.selectedStream)

const metricsHistory = computed(() => {
  if (!stream.value?.id) return []
  return streamStore.metricsHistory[stream.value.id] || []
})

const getStatusText = (status) => {
  const map = {
    idle: '空闲',
    starting: '启动中',
    running: '运行中',
    stopping: '停止中',
    error: '错误',
    reconnecting: '重连中'
  }
  return map[status] || status || '未知'
}

const formatUptime = (seconds) => {
  if (!seconds) return '0s'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  if (h > 0) return `${h}小时${m}分${s}秒`
  if (m > 0) return `${m}分${s}秒`
  return `${s}秒`
}

const formatBitrate = (kbps) => {
  if (!kbps) return '0'
  if (kbps >= 1000) return (kbps / 1000).toFixed(2)
  return kbps.toFixed(0)
}

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
  if (bytes >= 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(2)} MB`
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(2)} KB`
  return `${bytes} B`
}

const formatNumber = (n) => {
  if (!n) return '0'
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(2)}M`
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`
  return n.toString()
}

const onStart = async () => {
  if (!stream.value?.id) return
  starting.value = true
  try {
    await streamStore.startStream(stream.value.id)
    ElMessage.success('流启动中')
  } catch (e) {
    ElMessage.error(e?.message || '启动失败')
  } finally {
    starting.value = false
  }
}

const onStop = async () => {
  if (!stream.value?.id) return
  stopping.value = true
  try {
    await streamStore.stopStream(stream.value.id)
    ElMessage.success('流已停止')
  } catch (e) {
    ElMessage.error(e?.message || '停止失败')
  } finally {
    stopping.value = false
  }
}

const onDelete = async () => {
  if (!stream.value?.id) return
  try {
    await streamStore.deleteStream(stream.value.id)
    ElMessage.success('流已删除')
  } catch (e) {
    ElMessage.error(e?.message || '删除失败')
  }
}
</script>

<style scoped>
.stream-detail {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 12px;
  padding: 20px;
}

.stream-info {
  flex: 1;
  min-width: 0;
}

.title-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.title-row h2 {
  font-size: 22px;
  font-weight: 700;
  color: #f8fafc;
  margin: 0;
}

.status-tag.large {
  padding: 4px 14px;
  font-size: 13px;
}

.meta-row {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
}

.meta-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.meta-label {
  font-size: 11px;
  color: #64748b;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.meta-value {
  font-size: 13px;
  color: #e2e8f0;
  max-width: 320px;
}

.meta-value.mono {
  font-family: monospace;
  color: #94a3b8;
}

.meta-value.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.stream-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.error-banner {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid #7f1d1d;
  border-radius: 10px;
  color: #fca5a5;
  font-size: 13px;
}

.grid-layout {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  align-items: start;
}

.left-col,
.right-col {
  display: flex;
  flex-direction: column;
  gap: 20px;
  min-width: 0;
}

.section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: #e2e8f0;
}

.empty-targets {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 32px;
  gap: 8px;
  background: #1e293b;
  border: 1px dashed #334155;
  border-radius: 10px;
  color: #64748b;
}

.empty-targets p {
  margin: 8px 0 0 0;
  font-size: 14px;
  color: #94a3b8;
}

.targets-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.target-item {
  display: flex;
  gap: 14px;
  padding: 14px 16px;
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 10px;
  align-items: flex-start;
}

.target-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 12px;
  flex-shrink: 0;
}

.target-icon.type-rtmp {
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.2) 0%, rgba(59, 130, 246, 0.05) 100%);
  color: #60a5fa;
  border: 1px solid rgba(59, 130, 246, 0.3);
}

.target-icon.type-srt {
  background: linear-gradient(135deg, rgba(139, 92, 246, 0.2) 0%, rgba(139, 92, 246, 0.05) 100%);
  color: #a78bfa;
  border: 1px solid rgba(139, 92, 246, 0.3);
}

.target-content {
  flex: 1;
  min-width: 0;
}

.target-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}

.target-name {
  font-weight: 600;
  font-size: 14px;
  color: #f1f5f9;
}

.target-status {
  font-size: 12px;
  padding: 2px 10px;
  border-radius: 10px;
  font-weight: 500;
}

.target-status.status-running { background: rgba(16, 185, 129, 0.2); color: #6ee7b7; }

.target-status.status-idle { background: #334155; color: #cbd5e1; }

.target-status.status-error { background: rgba(239, 68, 68, 0.2); color: #fca5a5; }

.target-status.status-reconnecting { background: rgba(139, 92, 246, 0.2); color: #c4b5fd; }

.target-status-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.retry-badge {
  font-size: 11px;
  padding: 1px 8px;
  border-radius: 8px;
  background: rgba(245, 158, 11, 0.2);
  color: #fbbf24;
  font-weight: 500;
}

.target-url {
  font-family: monospace;
  font-size: 12px;
  color: #94a3b8;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.target-error {
  font-size: 12px;
  color: #f87171;
  margin-top: 4px;
}

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}

.metric-card {
  background: linear-gradient(135deg, #1e293b 0%, #334155 100%);
  border-radius: 10px;
  padding: 14px 16px;
  border: 1px solid #475569;
}

.metric-label {
  font-size: 12px;
  color: #94a3b8;
  margin-bottom: 6px;
}

.metric-value {
  font-size: 22px;
  font-weight: 700;
  color: #f8fafc;
}

.metric-value.small {
  font-size: 16px;
}

.metric-value.danger {
  color: #f87171;
}

.metric-unit {
  font-size: 12px;
  color: #94a3b8;
  font-weight: 500;
  margin-left: 4px;
}

@media (max-width: 1200px) {
  .grid-layout {
    grid-template-columns: 1fr;
  }
}
</style>
