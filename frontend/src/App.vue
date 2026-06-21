<template>
  <div class="app-layout">
    <header class="app-header">
      <div class="header-left">
        <div class="logo">
          <el-icon :size="28" color="#3b82f6"><VideoPlay /></el-icon>
          <h1>流媒体网关控制面板</h1>
        </div>
      </div>
      <div class="header-right">
        <div class="status-badges">
          <div class="badge" :class="{ connected: streamStore.wsConnected }">
            <span class="badge-dot"></span>
            <span>{{ streamStore.wsConnected ? '实时监控已连接' : '连接中...' }}</span>
          </div>
          <div class="badge badge-count">
            <el-icon><Connection /></el-icon>
            <span>{{ streamStore.streams.length }} 个流</span>
          </div>
          <div class="badge badge-count">
            <el-icon><VideoCamera /></el-icon>
            <span>{{ streamStore.runningCount }} 运行中</span>
          </div>
        </div>
      </div>
    </header>

    <main class="app-main">
      <aside class="sidebar">
        <div class="sidebar-tabs">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            class="tab-btn"
            :class="{ active: activeTab === tab.key }"
            @click="activeTab = tab.key"
          >
            <el-icon><component :is="tab.icon" /></el-icon>
            <span>{{ tab.label }}</span>
          </button>
        </div>

        <div class="sidebar-header" v-if="activeTab === 'streams'">
          <h3>流列表</h3>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            <span>新建流</span>
          </el-button>
        </div>

        <div class="sidebar-content">
          <StreamList v-if="activeTab === 'streams'" @select="onSelectStream" />
          <HistoryPanel v-else-if="activeTab === 'history'" />
          <WatermarkPanel v-else-if="activeTab === 'watermarks'" />
        </div>
      </aside>

      <section class="content">
        <template v-if="activeTab === 'streams'">
          <StreamDetail v-if="streamStore.selectedStream" />
          <EmptyState v-else />
        </template>
        <template v-else-if="activeTab === 'history'">
          <HistoryPanel />
        </template>
        <template v-else-if="activeTab === 'watermarks'">
          <WatermarkPanel />
        </template>
      </section>
    </main>

    <CreateStreamDialog 
      v-model:visible="showCreateDialog"
      @created="onStreamCreated"
    />
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, markRaw } from 'vue'
import { useStreamStore } from './stores/stream'
import { VideoCamera, Clock, Picture } from '@element-plus/icons-vue'
import StreamList from './components/StreamList.vue'
import StreamDetail from './components/StreamDetail.vue'
import CreateStreamDialog from './components/CreateStreamDialog.vue'
import EmptyState from './components/EmptyState.vue'
import HistoryPanel from './components/HistoryPanel.vue'
import WatermarkPanel from './components/WatermarkPanel.vue'

const streamStore = useStreamStore()
const showCreateDialog = ref(false)
const activeTab = ref('streams')

const tabs = [
  { key: 'streams', label: '流列表', icon: markRaw(VideoCamera) },
  { key: 'history', label: '历史记录', icon: markRaw(Clock) },
  { key: 'watermarks', label: '水印管理', icon: markRaw(Picture) }
]

onMounted(async () => {
  await streamStore.fetchStreams()
  streamStore.connectWebSocket()
})

onUnmounted(() => {
  streamStore.disconnectWebSocket()
})

const onSelectStream = (id) => {
  streamStore.selectStream(id)
}

const onStreamCreated = (stream) => {
  showCreateDialog.value = false
  if (stream?.id) {
    streamStore.selectStream(stream.id)
  }
}
</script>

<style scoped>
.app-layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}

.app-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  background: linear-gradient(180deg, #1e293b 0%, #0f172a 100%);
  border-bottom: 1px solid #334155;
  flex-shrink: 0;
}

.header-left .logo {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo h1 {
  font-size: 20px;
  font-weight: 700;
  background: linear-gradient(135deg, #60a5fa 0%, #3b82f6 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  margin: 0;
}

.header-right .status-badges {
  display: flex;
  gap: 12px;
}

.badge {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 8px;
  font-size: 13px;
  color: #94a3b8;
}

.badge.connected {
  color: #10b981;
  border-color: #065f46;
  background: rgba(16, 185, 129, 0.1);
}

.badge-count {
  color: #cbd5e1;
}

.badge-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #64748b;
}

.badge.connected .badge-dot {
  background: #10b981;
  box-shadow: 0 0 8px rgba(16, 185, 129, 0.6);
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

.app-main {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.sidebar {
  width: 360px;
  min-width: 320px;
  border-right: 1px solid #334155;
  background: #0f172a;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.sidebar-tabs {
  display: flex;
  gap: 2px;
  padding: 8px;
  border-bottom: 1px solid #334155;
  background: #1e293b;
  flex-shrink: 0;
}

.tab-btn {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 10px 8px;
  background: transparent;
  border: none;
  border-radius: 6px;
  color: #64748b;
  cursor: pointer;
  font-size: 11px;
  transition: all 0.2s;
}

.tab-btn:hover {
  background: rgba(59, 130, 246, 0.1);
  color: #94a3b8;
}

.tab-btn.active {
  background: rgba(59, 130, 246, 0.15);
  color: #3b82f6;
  font-weight: 600;
}

.tab-btn .el-icon {
  font-size: 18px;
}

.sidebar-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  border-bottom: 1px solid #334155;
  flex-shrink: 0;
}

.sidebar-header h3 {
  font-size: 14px;
  font-weight: 600;
  color: #94a3b8;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin: 0;
}

.sidebar-content {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
}

.content {
  flex: 1;
  overflow: auto;
  padding: 24px;
  background: #0f172a;
}
</style>
