<template>
  <div class="metrics-charts">
    <div class="charts-row">
      <div class="chart-card">
        <div class="chart-title">
          <el-icon color="#3b82f6"><Odometer /></el-icon>
          <span>实时带宽 (kbps)</span>
        </div>
        <div ref="bitrateChartRef" class="chart-container"></div>
      </div>
      <div class="chart-card">
        <div class="chart-title">
          <el-icon color="#10b981"><Film /></el-icon>
          <span>实时帧率 (fps)</span>
        </div>
        <div ref="framerateChartRef" class="chart-container"></div>
      </div>
    </div>

    <div class="charts-row">
      <div class="chart-card full-width">
        <div class="chart-title">
          <el-icon color="#f59e0b"><Histogram /></el-icon>
          <span>数据量统计</span>
        </div>
        <div ref="volumeChartRef" class="chart-container volume-chart"></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount, computed, nextTick } from 'vue'
import * as echarts from 'echarts'

const props = defineProps({
  metricsHistory: {
    type: Array,
    default: () => []
  }
})

const bitrateChartRef = ref(null)
const framerateChartRef = ref(null)
const volumeChartRef = ref(null)

let bitrateChart = null
let framerateChart = null
let volumeChart = null

const baseOption = (title, color) => ({
  backgroundColor: 'transparent',
  grid: {
    top: 20,
    right: 20,
    bottom: 30,
    left: 50
  },
  tooltip: {
    trigger: 'axis',
    backgroundColor: 'rgba(15, 23, 42, 0.95)',
    borderColor: '#334155',
    borderWidth: 1,
    textStyle: { color: '#e2e8f0' },
    axisPointer: {
      lineStyle: { color: '#475569' }
    }
  },
  xAxis: {
    type: 'category',
    data: [],
    axisLine: { lineStyle: { color: '#334155' } },
    axisLabel: {
      color: '#64748b',
      fontSize: 11,
      showMaxLabel: true,
      showMinLabel: true
    },
    splitLine: { show: false }
  },
  yAxis: {
    type: 'value',
    axisLine: { show: false },
    axisLabel: {
      color: '#64748b',
      fontSize: 11
    },
    splitLine: {
      lineStyle: { color: '#1e293b', type: 'dashed' }
    }
  },
  series: [{
    name: title,
    type: 'line',
    smooth: true,
    symbol: 'none',
    showSymbol: false,
    sampling: 'lttb',
    data: [],
    lineStyle: {
      color: color,
      width: 2
    },
    areaStyle: {
      color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
        { offset: 0, color: color + '40' },
        { offset: 1, color: color + '00' }
      ])
    }
  }]
})

const initCharts = () => {
  if (bitrateChartRef.value && !bitrateChart) {
    bitrateChart = echarts.init(bitrateChartRef.value)
    bitrateChart.setOption(baseOption('带宽', '#3b82f6'))
  }

  if (framerateChartRef.value && !framerateChart) {
    framerateChart = echarts.init(framerateChartRef.value)
    framerateChart.setOption(baseOption('帧率', '#10b981'))
  }

  if (volumeChartRef.value && !volumeChart) {
    volumeChart = echarts.init(volumeChartRef.value)
    volumeChart.setOption({
      backgroundColor: 'transparent',
      grid: {
        top: 30,
        right: 30,
        bottom: 40,
        left: 60
      },
      legend: {
        data: ['输入数据量', '输出数据量'],
        textStyle: { color: '#94a3b8' },
        top: 0,
        right: 0,
        icon: 'roundRect'
      },
      tooltip: {
        trigger: 'axis',
        backgroundColor: 'rgba(15, 23, 42, 0.95)',
        borderColor: '#334155',
        borderWidth: 1,
        textStyle: { color: '#e2e8f0' }
      },
      xAxis: {
        type: 'category',
        data: [],
        axisLine: { lineStyle: { color: '#334155' } },
        axisLabel: {
          color: '#64748b',
          fontSize: 11
        }
      },
      yAxis: {
        type: 'value',
        name: 'MB',
        nameTextStyle: { color: '#64748b' },
        axisLine: { show: false },
        axisLabel: {
          color: '#64748b',
          fontSize: 11
        },
        splitLine: {
          lineStyle: { color: '#1e293b', type: 'dashed' }
        }
      },
      series: [
        {
          name: '输入数据量',
          type: 'bar',
          stack: 'total',
          data: [],
          itemStyle: {
            color: '#8b5cf6',
            borderRadius: [0, 0, 0, 0]
          }
        },
        {
          name: '输出数据量',
          type: 'bar',
          stack: 'total',
          data: [],
          itemStyle: {
            color: '#f59e0b',
            borderRadius: [4, 4, 0, 0]
          }
        }
      ]
    })
  }
}

const formatTime = (ts) => {
  const d = new Date(ts)
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`
}

const downsample = (arr, maxPoints) => {
  if (arr.length <= maxPoints) return arr
  const step = Math.ceil(arr.length / maxPoints)
  return arr.filter((_, i) => i % step === 0 || i === arr.length - 1)
}

const updateCharts = () => {
  if (!props.metricsHistory?.length) return

  const sampled = downsample(props.metricsHistory, 120)
  const times = sampled.map(m => formatTime(m.timestamp))

  if (bitrateChart) {
    const bitrateData = sampled.map(m => Number((m.output_bitrate || 0).toFixed(1)))
    bitrateChart.setOption({
      xAxis: { data: times },
      series: [{ data: bitrateData }]
    })
  }

  if (framerateChart) {
    const fpsData = sampled.map(m => Number((m.output_framerate || 0).toFixed(1)))
    framerateChart.setOption({
      xAxis: { data: times },
      series: [{ data: fpsData }]
    })
  }

  if (volumeChart) {
    const volumeSampled = downsample(props.metricsHistory, 60)
    const volTimes = volumeSampled.map(m => formatTime(m.timestamp))
    const inputMB = volumeSampled.map(m => Number(((m.input_bytes || 0) / 1024 / 1024).toFixed(2)))
    const outputMB = volumeSampled.map(m => Number(((m.output_bytes || 0) / 1024 / 1024).toFixed(2)))

    volumeChart.setOption({
      xAxis: { data: volTimes },
      series: [
        { data: inputMB },
        { data: outputMB }
      ]
    })
  }
}

const handleResize = () => {
  bitrateChart?.resize()
  framerateChart?.resize()
  volumeChart?.resize()
}

watch(() => props.metricsHistory, () => {
  updateCharts()
}, { deep: true })

onMounted(async () => {
  await nextTick()
  initCharts()
  updateCharts()
  window.addEventListener('resize', handleResize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  bitrateChart?.dispose()
  framerateChart?.dispose()
  volumeChart?.dispose()
  bitrateChart = null
  framerateChart = null
  volumeChart = null
})
</script>

<style scoped>
.metrics-charts {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.charts-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.chart-card {
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 12px;
  padding: 16px;
}

.chart-card.full-width {
  grid-column: 1 / -1;
}

.chart-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: #e2e8f0;
  margin-bottom: 12px;
}

.chart-container {
  height: 240px;
  width: 100%;
}

.volume-chart {
  height: 260px;
}
</style>
