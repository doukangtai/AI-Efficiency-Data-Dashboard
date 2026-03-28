<template>
  <div class="deploy-section">
    <div class="subtitle">AI 开发环境部署耗时 <span class="refresh-tag">最近24小时</span></div>
    <div ref="chartRef" class="chart-container"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'

const props = defineProps(['data'])
const chartRef = ref(null)
let chart = null

const initChart = () => {
  if (chartRef.value) {
    chart = echarts.init(chartRef.value)
    updateChart()
  }
}

const updateChart = () => {
  if (!chart || !props.data) return

  const sortedData = [...props.data].sort((a,b) => new Date(a.timestamp) - new Date(b.timestamp))
  const times = sortedData.map(d => new Date(d.timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }))
  const values = sortedData.map(d => d.duration_sec)
  const users = sortedData.map(d => d.user)

  const option = {
    backgroundColor: 'transparent',
    tooltip: { trigger: 'axis', formatter: (params) => {
      const idx = params[0].dataIndex
      return `${users[idx]} (${sortedData[idx].env_name}): ${params[0].value}s`
    }},
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: {
      type: 'category',
      data: times,
      axisLine: { lineStyle: { color: '#444' } },
      axisLabel: { color: '#ccc' }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#222', type: 'dashed' } },
      axisLabel: { color: '#ccc' }
    },
    series: [
      {
        name: '部署分秒',
        type: 'line',
        data: values,
        smooth: true,
        symbolSize: 8,
        itemStyle: { color: '#ffb700' },
        lineStyle: { width: 3, color: '#ffb700' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(255, 183, 0, 0.4)' },
            { offset: 1, color: 'transparent' }
          ])
        },
        markPoint: {
          data: [
            { type: 'max', name: '阈值报警', label: { show: true, formatter: '报警' }, itemStyle: { color: '#ff4d4f' } }
          ]
        }
      }
    ]
  }

  chart.setOption(option)
}

onMounted(() => {
  initChart()
  window.addEventListener('resize', () => chart && chart.resize())
})
onUnmounted(() => { if (chart) chart.dispose() })
watch(() => props.data, updateChart, { deep: true })
</script>

<style scoped>
.deploy-section { height: 100%; padding: 10px; }
.subtitle { font-size: 14px; color: var(--text-secondary); margin-bottom: 20px; }
.refresh-tag { float: right; opacity: 0.6; font-size: 12px; }
.chart-container { height: calc(100% - 40px); }
</style>
