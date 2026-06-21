import { defineStore } from 'pinia'
import { streamAPI } from '../api'

export const useStreamStore = defineStore('stream', {
  state: () => ({
    streams: [],
    selectedStreamId: null,
    metricsHistory: {},
    wsConnected: false,
    ws: null
  }),

  getters: {
    selectedStream: (state) => {
      return state.streams.find(s => s.id === state.selectedStreamId) || null
    },
    runningCount: (state) => {
      return state.streams.filter(s => s.status === 'running' || s.status === 'starting').length
    },
    totalInputBitrate: (state) => {
      return state.streams.reduce((sum, s) => {
        return sum + (s.metrics?.input_bitrate || 0)
      }, 0)
    },
    totalOutputBitrate: (state) => {
      return state.streams.reduce((sum, s) => {
        return sum + (s.metrics?.output_bitrate || 0)
      }, 0)
    }
  },

  actions: {
    async fetchStreams() {
      try {
        this.streams = await streamAPI.list()
      } catch (e) {
        console.error('Failed to fetch streams:', e)
      }
    },

    async createStream(data) {
      const result = await streamAPI.create(data)
      await this.fetchStreams()
      return result
    },

    async deleteStream(id) {
      await streamAPI.remove(id)
      if (this.selectedStreamId === id) {
        this.selectedStreamId = null
      }
      delete this.metricsHistory[id]
      await this.fetchStreams()
    },

    async startStream(id) {
      const result = await streamAPI.start(id)
      await this.fetchStreams()
      return result
    },

    async stopStream(id) {
      const result = await streamAPI.stop(id)
      await this.fetchStreams()
      return result
    },

    async fetchMetricsHistory(id) {
      try {
        const history = await streamAPI.metricsHistory(id, 300)
        this.metricsHistory[id] = history
      } catch (e) {
        console.error('Failed to fetch metrics history:', e)
      }
    },

    selectStream(id) {
      this.selectedStreamId = id
      if (id) {
        this.fetchMetricsHistory(id)
      }
    },

    connectWebSocket() {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const host = window.location.hostname === 'localhost' 
        ? `localhost:8080` 
        : window.location.host
      const wsUrl = `${protocol}//${host}/api/ws/metrics`

      try {
        this.ws = new WebSocket(wsUrl)

        this.ws.onopen = () => {
          this.wsConnected = true
          console.log('WebSocket connected')
        }

        this.ws.onmessage = (event) => {
          try {
            const data = JSON.parse(event.data)
            if (data.type === 'metrics_update' && data.streams) {
              this.updateFromWS(data.streams)
            }
          } catch (e) {
            console.error('WS parse error:', e)
          }
        }

        this.ws.onclose = () => {
          this.wsConnected = false
          console.log('WebSocket disconnected, reconnecting in 3s...')
          setTimeout(() => this.connectWebSocket(), 3000)
        }

        this.ws.onerror = (err) => {
          console.error('WebSocket error:', err)
        }
      } catch (e) {
        console.error('Failed to create WebSocket:', e)
        setTimeout(() => this.connectWebSocket(), 3000)
      }
    },

    updateFromWS(wsStreams) {
      for (const wsStream of wsStreams) {
        const idx = this.streams.findIndex(s => s.id === wsStream.id)
        if (idx !== -1) {
          this.streams[idx] = { ...this.streams[idx], ...wsStream }
          if (wsStream.metrics && this.selectedStreamId === wsStream.id) {
            if (!this.metricsHistory[wsStream.id]) {
              this.metricsHistory[wsStream.id] = []
            }
            const history = this.metricsHistory[wsStream.id]
            history.push({
              ...wsStream.metrics,
              timestamp: new Date().toISOString()
            })
            if (history.length > 3600) {
              this.metricsHistory[wsStream.id] = history.slice(history.length - 3600)
            }
          }
        }
      }
    },

    disconnectWebSocket() {
      if (this.ws) {
        this.ws.close()
        this.ws = null
      }
      this.wsConnected = false
    }
  }
})
