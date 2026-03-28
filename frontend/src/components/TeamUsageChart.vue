<template>
  <div class="team-usage-section">
    <div class="subtitle">
      <span>各团队 AI 使用比例</span>
      <span class="refresh-tag">按团队统计</span>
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
  if (!chart || !props.data || props.data.length === 0) return

  const teamNames = props.data.map(d => d.team_name)
  const aiUsers = props.data.map(d => d.ai_user_count)
  const nonAiUsers = props.data.map(d => d.non_ai_user_count)

  const option = {
    backgroundColor: 'transparent',
    tooltip: { 
      trigger: 'axis', 
      axisPointer: { type: 'shadow' },
      backgroundColor: 'rgba(13, 22, 45, 0.9)',
      borderColor: 'rgba(0, 242, 255, 0.3)',
      textStyle: { color: '#fff', fontSize: 14 }
    },
    legend: { 
      textStyle: { color: '#94a3b8', fontSize: 14 }, 
      bottom: '12%', 
      icon: 'circle' 
    },
    grid: { left: '3%', right: '4%', bottom: '20%', top: '10%', containLabel: true },
    xAxis: {
      type: 'category',
      data: teamNames,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } },
      axisLabel: { color: '#94a3b8', interval: 0, rotate: 25, fontSize: 14, fontFamily: 'var(--font-main)' },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      name: '人数 (人)',
      nameTextStyle: { color: '#94a3b8', fontSize: 13, align: 'right', padding: [0, -10, 0, 0] },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.05)', type: 'dashed' } },
      axisLabel: { color: '#94a3b8', fontSize: 13 }
    },
    series: [
      {
        name: 'AI 活跃用户',
        type: 'bar',
        stack: 'total',
        barWidth: '35%',
        data: aiUsers,
        label: { show: false },
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#00f2ff' },
            { offset: 1, color: '#9d50bb' }
          ]),
          borderRadius: [0, 0, 4, 4],
          shadowBlur: 10,
          shadowColor: 'rgba(0, 242, 255, 0.2)'
        }
      },
      {
        name: '未使用者',
        type: 'bar',
        stack: 'total',
        barWidth: '35%',
        data: nonAiUsers,
        label: { show: false },
        itemStyle: {
          color: 'rgba(255, 255, 255, 0.05)',
          borderRadius: [4, 4, 0, 0]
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
.team-usage-section { height: 100%; padding: 10px; display: flex; flex-direction: column; }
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
