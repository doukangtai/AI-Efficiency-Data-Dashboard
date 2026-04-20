<template>
  <div class="deploy-section">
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
  if (!chart || !props.data) return

  const sortedData = [...props.data].sort((a,b) => new Date(a.timestamp) - new Date(b.timestamp))
  const values = sortedData.map(d => d.duration_sec)
  const users = sortedData.map(d => d.user_name || d.user)

  const isHighRes = window.innerWidth > 2500
  const isUltraHighRes = window.innerWidth > 3700
  const fontSize = isUltraHighRes ? 22 : (isHighRes ? 16 : 11)

  const option = {
    backgroundColor: 'transparent',
    tooltip: { 
      trigger: 'axis',
      backgroundColor: 'rgba(8, 15, 33, 0.9)',
      borderColor: '#00f2ff',
      textStyle: { color: '#fff', fontSize: fontSize + 2 },
      axisPointer: { lineStyle: { color: 'rgba(0, 242, 255, 0.3)', width: 2 } }
    },
    grid: { left: '8%', right: '5%', bottom: '10%', top: '10%', containLabel: true },
    xAxis: {
      type: 'category',
      data: users,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } },
      axisLabel: { color: '#8b9eb0', rotate: 30, fontSize: fontSize },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      name: 'SEC',
      nameTextStyle: { color: '#00f2ff', fontSize: fontSize - 1, align: 'right' },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.05)', type: 'dashed' } },
      axisLabel: { color: '#8b9eb0', fontSize: fontSize }
    },
    series: [
      {
        name: 'Deployment',
        type: 'line',
        data: values,
        smooth: true,
        showSymbol: true,
        symbol: 'circle',
        symbolSize: 6,
        itemStyle: { color: '#fff', borderColor: '#00f2ff', borderWidth: 2 },
        lineStyle: { 
          width: 3, 
          color: '#00f2ff',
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
          itemStyle: { shadowBlur: 10, shadowColor: '#00f2ff' }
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
.deploy-section { 
  height: 100%; 
  padding: 10px; 
  display: flex; 
  flex-direction: column; 
}
.chart-container { flex: 1; width: 100%; height: 100%; }
</style>
