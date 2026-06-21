<template>
  <div class="video-player">
    <div ref="videoWrapper" class="video-wrapper">
      <video
        v-if="hlsUrl"
        ref="videoEl"
        class="video-js vjs-fluid vjs-big-play-centered"
        playsinline
        controls
        preload="auto"
      ></video>
      <div v-else class="no-stream">
        <el-icon :size="48" color="#475569"><Warning /></el-icon>
        <p>流未运行或 HLS 地址不可用</p>
        <span v-if="stream?.status !== 'running'">请先启动流</span>
      </div>
    </div>
    <div class="player-toolbar">
      <div class="hls-info">
        <el-icon color="#10b981"><Link /></el-icon>
        <span class="label">HLS 地址:</span>
        <code class="hls-url">{{ hlsUrl || '-' }}</code>
        <el-button
          v-if="hlsUrl"
          type="primary"
          link
          size="small"
          @click="copyURL"
        >
          <el-icon><CopyDocument /></el-icon>
          复制
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount, computed, nextTick } from 'vue'
import videojs from 'video.js'
import 'video.js/dist/video-js.css'
import '@videojs/http-streaming'
import { ElMessage } from 'element-plus'

const props = defineProps({
  stream: {
    type: Object,
    default: null
  }
})

const videoWrapper = ref(null)
const videoEl = ref(null)
let player = null

const hlsUrl = computed(() => {
  if (props.stream?.status !== 'running') return null
  return props.stream?.hls_url || null
})

const copyURL = () => {
  if (hlsUrl.value) {
    navigator.clipboard.writeText(hlsUrl.value)
    ElMessage.success('已复制到剪贴板')
  }
}

const initPlayer = async () => {
  if (!videoEl.value || !hlsUrl.value) return

  await nextTick()

  if (player) {
    player.dispose()
    player = null
  }

  player = videojs(videoEl.value, {
    html5: {
      vhs: {
        enableLowInitialPlaylist: true,
        cacheEncryptionKeys: true,
        handleManifestRedirects: true
      }
    },
    autoplay: true,
    muted: true,
    liveui: true,
    controlBar: {
      progressControl: {
        seekBar: false
      },
      volumePanel: {
        inline: false
      },
      pictureInPictureToggle: false
    },
    sources: [{
      src: hlsUrl.value,
      type: 'application/x-mpegURL'
    }]
  }, () => {
    console.log('Video.js player ready')
  })

  player.on('error', (e) => {
    console.warn('Video.js error:', e)
  })
}

const destroyPlayer = () => {
  if (player) {
    player.dispose()
    player = null
  }
}

watch(hlsUrl, (url, oldUrl) => {
  if (url && url !== oldUrl) {
    setTimeout(() => initPlayer(), 500)
  } else if (!url) {
    destroyPlayer()
  }
}, { immediate: true })

onMounted(() => {
  if (hlsUrl.value) {
    setTimeout(() => initPlayer(), 1000)
  }
})

onBeforeUnmount(() => {
  destroyPlayer()
})
</script>

<style scoped>
.video-player {
  background: #1e293b;
  border-radius: 12px;
  border: 1px solid #334155;
  overflow: hidden;
}

.video-wrapper {
  aspect-ratio: 16/9;
  background: #000;
  position: relative;
}

.video-wrapper :deep(.video-js) {
  width: 100%;
  height: 100%;
}

.video-wrapper :deep(.video-js.vjs-fluid) {
  padding-top: 0 !important;
}

.no-stream {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #64748b;
}

.no-stream p {
  margin: 8px 0 0 0;
  font-size: 15px;
  font-weight: 500;
  color: #94a3b8;
}

.no-stream span {
  font-size: 13px;
}

.player-toolbar {
  padding: 12px 16px;
  border-top: 1px solid #334155;
  background: #0f172a;
}

.hls-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 13px;
}

.hls-info .label {
  color: #94a3b8;
}

.hls-url {
  font-family: 'Consolas', 'Monaco', monospace;
  background: #1e293b;
  border: 1px solid #334155;
  padding: 4px 10px;
  border-radius: 6px;
  color: #60a5fa;
  font-size: 12px;
  max-width: 400px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
