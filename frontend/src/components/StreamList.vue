<template>
  <div class="stream-list">
    <div v-if="streamStore.streams.length === 0" class="empty-list">
      <el-icon :size="48" color="#475569"><VideoCamera /></el-icon>
      <p>暂无流配置</p>
      <span>点击上方按钮创建</span>
    </div>

    <div v-else class="list">
      <div
        v-for="stream in streamStore.streams"
        :key="stream.id"
        class="stream-item"
        :class="{ selected: streamStore.selectedStreamId === stream.id }"
        @click="$emit('select', stream.id)"
      >
        <div class="item-header">
          <span class="stream-name">{{ stream.name }}</span>
          <span class="status-tag" :class="`status-${stream.status}`">
            <span class="status-dot"></span>
            {{ getStatusText(stream.status) }}
          </span>
        </div>

        <div class="item-meta">
          <span class="stream-id">{{ stream.id }}</span>
          <span class="target-count">
            <el-icon :size="12"><Share /></el-icon>
            {{ stream.targets?.length || 0 }} 路分发
          </span>
        </div>

        <div v-if="stream.metrics && stream.status === 'running'" class="item-metrics">
          <div class="metric-mini">
            <span class="label">码率</span>
            <span class="value">{{ formatBitrate(stream.metrics.output_bitrate) }}</span>
          </div>
          <div class="metric-mini">
            <span class="label">帧率</span>
            <span class="value">{{ stream.metrics.output_framerate?.toFixed(1) || '0' }} fps</span>
          </div>
          <div class="metric-mini">
            <span class="label">运行</span>
            <span class="value">{{ formatUptime(stream.uptime_seconds) }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useStreamStore } from '../stores/stream'

defineEmits(['select'])

const streamStore = useStreamStore()

const getStatusText = (status) => {
  const map = {
    idle: '空闲',
    starting: '启动中',
    running: '运行中',
    stopping: '停止中',
    error: '错误',
    reconnecting: '重连中'
  }
  return map[status] || status
}

const formatBitrate = (kbps) => {
  if (!kbps) return '0 kbps'
  if (kbps >= 1000) return `${(kbps / 1000).toFixed(2)} Mbps`
  return `${kbps.toFixed(0)} kbps`
}

const formatUptime = (seconds) => {
  if (!seconds) return '0s'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
}
</script>

<style scoped>
.stream-list {
  flex: 1;
  overflow: auto;
  padding: 12px;
}

.empty-list {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 20px;
  gap: 8px;
}

.empty-list p {
  color: #94a3b8;
  font-size: 15px;
  margin: 8px 0 0 0;
}

.empty-list span {
  color: #64748b;
  font-size: 13px;
}

.list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.stream-item {
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 10px;
  padding: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.stream-item:hover {
  border-color: #475569;
  transform: translateY(-1px);
}

.stream-item.selected {
  border-color: #3b82f6;
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.1) 0%, #1e293b 100%);
  box-shadow: 0 0 0 1px rgba(59, 130, 246, 0.3);
}

.item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  gap: 8px;
}

.stream-name {
  font-size: 14px;
  font-weight: 600;
  color: #f1f5f9;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.stream-id {
  font-size: 12px;
  color: #64748b;
  font-family: monospace;
}

.target-count {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #94a3b8;
}

.item-metrics {
  display: flex;
  gap: 12px;
  padding-top: 10px;
  border-top: 1px dashed #334155;
}

.metric-mini {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.metric-mini .label {
  font-size: 11px;
  color: #64748b;
}

.metric-mini .value {
  font-size: 12px;
  font-weight: 600;
  color: #cbd5e1;
}
</style>
