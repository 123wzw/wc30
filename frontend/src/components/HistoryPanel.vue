<template>
  <div class="history-panel">
    <div class="panel-header">
      <h3>历史流记录</h3>
      <div class="header-tools">
        <el-date-picker
          v-model="selectedDate"
          type="date"
          format="YYYY-MM-DD"
          value-format="YYYY-MM-DD"
          :clearable="false"
          size="default"
          @change="loadHistory"
        />
        <el-button :icon="Refresh" @click="loadHistory" :loading="loading">
          刷新
        </el-button>
      </div>
    </div>

    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-label">今日任务数</div>
        <div class="stat-value">{{ stats.totalStreams }}</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">总运行时长</div>
        <div class="stat-value">{{ formatDuration(stats.totalDuration) }}</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">平均码率</div>
        <div class="stat-value">{{ stats.avgBitrate.toFixed(1) }} <span class="unit">kbps</span></div>
      </div>
      <div class="stat-card warn">
        <div class="stat-label">总失败次数</div>
        <div class="stat-value">{{ stats.totalFailures }}</div>
      </div>
    </div>

    <div v-if="loading" class="loading">
      <el-icon class="is-loading" :size="32"><Loading /></el-icon>
      <span>加载中...</span>
    </div>

    <div v-else-if="!history.length" class="empty">
      <el-icon :size="48" color="#475569"><Document /></el-icon>
      <p>暂无历史记录</p>
      <span>停止的流会自动记录在这里</span>
    </div>

    <div v-else class="table-wrapper">
      <el-table :data="history" stripe style="width: 100%" size="default">
        <el-table-column prop="name" label="流名称" min-width="160">
          <template #default="{ row }">
            <span class="stream-name">{{ row.name }}</span>
            <span class="stream-id">{{ row.id }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <span class="status-tag" :class="`status-${row.status}`">
              <span class="status-dot"></span>
              {{ getStatusText(row.status) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="target_count" label="分发路数" width="90" align="center" />
        <el-table-column prop="duration_seconds" label="运行时长" width="120" align="center">
          <template #default="{ row }">
            {{ formatDuration(row.duration_seconds) }}
          </template>
        </el-table-column>
        <el-table-column prop="avg_bitrate_kbps" label="平均码率" width="120" align="center">
          <template #default="{ row }">
            {{ formatBitrate(row.avg_bitrate_kbps) }}
          </template>
        </el-table-column>
        <el-table-column prop="total_bytes" label="总数据量" width="120" align="center">
          <template #default="{ row }">
            {{ formatBytes(row.total_bytes) }}
          </template>
        </el-table-column>
        <el-table-column prop="failure_count" label="失败次数" width="90" align="center">
          <template #default="{ row }">
            <span :class="{ 'fail-count': row.failure_count > 0 }">
              {{ row.failure_count }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="起止时间" min-width="280">
          <template #default="{ row }">
            <div class="time-range">
              <div class="time-item">
                <span class="time-label">开始</span>
                <span class="time-value">{{ formatTime(row.started_at) }}</span>
              </div>
              <div class="time-item">
                <span class="time-label">结束</span>
                <span class="time-value">{{ formatTime(row.ended_at) }}</span>
              </div>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Refresh, Document, Loading } from '@element-plus/icons-vue'
import { historyAPI } from '../api'

const history = ref([])
const loading = ref(false)
const selectedDate = ref(formatToday())

function formatToday() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const stats = computed(() => {
  const list = history.value || []
  const totalStreams = list.length
  const totalDuration = list.reduce((sum, h) => sum + (h.duration_seconds || 0), 0)
  const totalFailures = list.reduce((sum, h) => sum + (h.failure_count || 0), 0)
  const totalBitrate = list.reduce((sum, h) => sum + (h.avg_bitrate_kbps || 0), 0)
  const avgBitrate = totalStreams > 0 ? totalBitrate / totalStreams : 0
  return { totalStreams, totalDuration, totalFailures, avgBitrate }
})

const loadHistory = async () => {
  loading.value = true
  try {
    const today = formatToday()
    if (selectedDate.value === today || !selectedDate.value) {
      history.value = await historyAPI.today()
    } else {
      history.value = await historyAPI.byDate(selectedDate.value)
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const getStatusText = (status) => {
  const map = {
    idle: '已停止',
    error: '异常',
    running: '运行中',
    stopped: '已停止'
  }
  return map[status] || status
}

const formatDuration = (seconds) => {
  if (!seconds) return '0s'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
}

const formatBitrate = (kbps) => {
  if (!kbps) return '0 kbps'
  if (kbps >= 1000) return `${(kbps / 1000).toFixed(2)} Mbps`
  return `${kbps.toFixed(0)} kbps`
}

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
  if (bytes >= 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(2)} MB`
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${bytes} B`
}

const formatTime = (t) => {
  if (!t) return '-'
  const d = new Date(t)
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`
}

onMounted(loadHistory)

defineExpose({ loadHistory })
</script>

<style scoped>
.history-panel {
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

.header-tools {
  display: flex;
  gap: 8px;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}

.stat-card {
  background: linear-gradient(135deg, #1e293b 0%, #334155 100%);
  border-radius: 10px;
  padding: 16px;
  border: 1px solid #475569;
}

.stat-card.warn {
  border-color: rgba(245, 158, 11, 0.4);
  background: linear-gradient(135deg, #1e293b 0%, rgba(245, 158, 11, 0.1) 100%);
}

.stat-label {
  font-size: 12px;
  color: #94a3b8;
  margin-bottom: 6px;
}

.stat-value {
  font-size: 24px;
  font-weight: 700;
  color: #f8fafc;
}

.stat-value .unit {
  font-size: 12px;
  font-weight: 500;
  color: #94a3b8;
  margin-left: 2px;
}

.loading,
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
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

.table-wrapper {
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 10px;
  overflow: hidden;
}

.stream-name {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: #f1f5f9;
  margin-bottom: 2px;
}

.stream-id {
  display: block;
  font-size: 11px;
  color: #64748b;
  font-family: monospace;
}

.fail-count {
  color: #f87171;
  font-weight: 600;
}

.time-range {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.time-item {
  display: flex;
  gap: 8px;
  align-items: center;
}

.time-label {
  font-size: 11px;
  color: #64748b;
  width: 32px;
}

.time-value {
  font-size: 12px;
  font-family: monospace;
  color: #cbd5e1;
}

:deep(.el-table) {
  --el-table-bg-color: transparent;
  --el-table-tr-bg-color: transparent;
}
</style>
