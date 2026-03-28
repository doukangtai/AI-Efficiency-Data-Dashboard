<template>
  <div class="team-usage-section">
    <div class="subtitle">各团队 AI 使用比例 <span class="refresh-tag">Costruct</span></div>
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
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    legend: { textStyle: { color: '#ccc' }, bottom: 0, icon: 'rect' },
    grid: { left: '3%', right: '4%', bottom: '15%', top: '10%', containLabel: true },
    xAxis: {
      type: 'category',
      data: teamNames,
      axisLine: { lineStyle: { color: '#444' } },
      axisLabel: { color: '#ccc', interval: 0, rotate: 15 }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#222', type: 'dashed' } },
      axisLabel: { color: '#ccc', formatter: '{value}' }
    },
    series: [
      {
        name: 'AI 使用者(>1W Token)',
        type: 'bar',
        stack: 'total',
        barWidth: '25%',
        data: aiUsers,
        label: { show: true, position: 'inside', formatter: '{c}', color: '#fff' },
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0,0,0,1, [{offset:0, color: '#00ccff'}, {offset:1, color: '#00ffaa'}]),
          borderRadius: [0, 0, 4, 4]
        }
      },
      {
        name: '未使用者',
        type: 'bar',
        stack: 'total',
        barWidth: '25%',
        data: nonAiUsers,
        label: { show: true, position: 'inside', formatter: '{c}', color: '#ccc' },
        itemStyle: {
          color: '#334455',
          borderRadius: [4, 4, 0, 0]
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
.team-usage-section { height: 100%; padding: 10px; }
.subtitle { font-size: 14px; color: var(--text-secondary); margin-bottom: 20px; }
.refresh-tag { float: right; opacity: 0.6; font-size: 12px; }
.chart-container { height: calc(100% - 40px); }
</style>
