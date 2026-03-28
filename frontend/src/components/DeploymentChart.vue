<template>
  <div class="deploy-section">
    <div class="subtitle">
      <span>AI 开发环境部署耗时</span>
      <span class="refresh-tag">最近 24 小时</span>
    </div>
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
  const values = sortedData.map(d => d.duration_sec)
  const users = sortedData.map(d => d.user_name || d.user)

  const option = {
    backgroundColor: 'transparent',
    tooltip: { 
      trigger: 'axis',
      backgroundColor: 'rgba(13, 22, 45, 0.9)',
      borderColor: 'rgba(0, 242, 255, 0.3)',
      textStyle: { color: '#fff', fontSize: 14 },
      axisPointer: { lineStyle: { color: 'rgba(0, 242, 255, 0.3)' } }
    },
    grid: { left: '3%', right: '4%', bottom: '15%', top: '15%', containLabel: true },
    xAxis: {
      type: 'category',
      data: users,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } },
      axisLabel: { color: '#94a3b8', rotate: 30, fontSize: 14, fontFamily: 'var(--font-main)' },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      name: '时间 (秒)',
      nameTextStyle: { color: '#94a3b8', fontSize: 13, align: 'right', padding: [0, -10, 0, 0] },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.05)', type: 'dashed' } },
      axisLabel: { color: '#94a3b8', fontSize: 13 }
    },
    series: [
      {
        name: 'Deployment',
        type: 'line',
        data: values,
        smooth: true,
        showSymbol: false,
        symbolSize: 8,
        itemStyle: { color: '#00f2ff' },
        lineStyle: { 
          width: 3, 
          color: new echarts.graphic.LinearGradient(0, 0, 1, 0, [
            { offset: 0, color: '#0072ff' },
            { offset: 1, color: '#00f2ff' }
          ]),
          shadowBlur: 10,
          shadowColor: 'rgba(0, 242, 255, 0.5)'
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(0, 242, 255, 0.2)' },
            { offset: 1, color: 'transparent' }
          ])
        },
        emphasis: {
          scale: true,
          itemStyle: { borderWidth: 2, borderColor: '#fff' }
        }
      }
    ]
  }

  chart.setOption(option)
}

let resizeHandler

onMounted(() => {
  initChart()
  let resizeTimeout
  resizeHandler = () => {
    clearTimeout(resizeTimeout)
    resizeTimeout = setTimeout(() => {
      if (chart) chart.resize()
    }, 200)
  }
  window.addEventListener('resize', resizeHandler)
})

onUnmounted(() => {
  window.removeEventListener('resize', resizeHandler)
  if (chart) chart.dispose()
})
watch(() => props.data, updateChart, { deep: true })
</script>

<style scoped>
.deploy-section { height: 100%; padding: 10px; display: flex; flex-direction: column; }
.subtitle { 
  font-family: var(--font-display);
  font-size: 14px; 
  color: var(--text-secondary); 
  margin-bottom: 8px; 
  letter-spacing: 1.2px;
  text-transform: uppercase;
  display: flex;
  justify-content: space-between;
}
.refresh-tag { color: var(--accent-cyan); font-weight: 600; opacity: 0.8; }
.chart-container { flex: 1; min-height: 0; }
</style>
