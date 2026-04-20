<template>
  <div class="team-usage-section">
    <div ref="chartRef" class="chart-container"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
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
  if (!chart || !props.data || props.data.length === 0) return

  const teamNames = props.data.map(d => d.team_name)
  const aiUsers = props.data.map(d => d.ai_user_count)
  const nonAiUsers = props.data.map(d => d.non_ai_user_count)

  const isHighRes = window.innerWidth > 2500
  const isUltraHighRes = window.innerWidth > 3700
  const fontSize = isUltraHighRes ? 22 : (isHighRes ? 16 : 11)

  const option = {
    backgroundColor: 'transparent',
    tooltip: { 
      trigger: 'axis', 
      axisPointer: { type: 'shadow' },
      backgroundColor: 'rgba(8, 15, 33, 0.9)',
      borderColor: 'var(--accent-purple)',
      textStyle: { color: '#fff', fontSize: fontSize + 2 }
    },
    legend: { 
      textStyle: { color: '#8b9eb0', fontSize: fontSize }, 
      bottom: '0%', 
      icon: 'rect' 
    },
    grid: { left: '5%', right: '5%', bottom: '15%', top: '15%', containLabel: true },
    xAxis: {
      type: 'category',
      data: teamNames,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } },
      axisLabel: { color: 'var(--text-secondary)', interval: 0, rotate: 25, fontSize: fontSize },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.05)', type: 'dashed' } },
      axisLabel: { color: 'var(--text-secondary)', fontSize: fontSize }
    },
    series: [
      {
        name: 'AI ACTIVE',
        type: 'bar',
        stack: 'total',
        barWidth: '40%',
        data: aiUsers,
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#00f2ff' },
            { offset: 1, color: '#0072ff' }
          ]),
          borderRadius: [0, 0, 2, 2],
          shadowBlur: 10,
          shadowColor: 'rgba(0, 242, 255, 0.3)'
        }
      },
      {
        name: 'OTHERS',
        type: 'bar',
        stack: 'total',
        barWidth: '40%',
        data: nonAiUsers,
        itemStyle: {
          color: 'rgba(255, 255, 255, 0.08)',
          borderRadius: [2, 2, 0, 0]
        }
      }
    ]
  }

  chart.setOption(option)
}

let resizeHandler

let resizeObserver

onMounted(async () => {
  await nextTick()
  initChart()
  
  if (chartRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (chart) chart.resize()
    })
    resizeObserver.observe(chartRef.value)
  }
})

onUnmounted(() => {
  if (resizeObserver) resizeObserver.disconnect()
  if (chart) chart.dispose()
})
watch(() => props.data, updateChart, { deep: true })
</script>

<style scoped>
.team-usage-section { 
  height: 100%; 
  padding: 10px; 
  display: flex; 
  flex-direction: column; 
}
.chart-container { flex: 1; width: 100%; height: 100%; }
</style>
