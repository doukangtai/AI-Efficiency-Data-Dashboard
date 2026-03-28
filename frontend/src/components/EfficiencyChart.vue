<template>
  <div class="efficiency-section">
    <div class="subtitle">
      项目提效估算: <span class="project-name">{{ currentProjectName }}</span>
      <span class="refresh-tag">10s 轮动</span>
    </div>
    <div ref="chartRef" class="chart-container"></div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import * as echarts from 'echarts'

const props = defineProps(['projects'])
const chartRef = ref(null)
let chart = null
const currentIndex = ref(0)
const currentProjectName = ref('')

const initChart = () => {
  if (chartRef.value) {
    chart = echarts.init(chartRef.value)
    updateChart()
  }
}

const updateChart = () => {
  if (!chart || !props.projects || props.projects.length === 0) return

  const projectsMap = props.projects.reduce((acc, p) => {
    if (!acc[p.project_name]) acc[p.project_name] = []
    acc[p.project_name].push(p)
    return acc
  }, {})

  const projectNames = Object.keys(projectsMap)
  if (projectNames.length === 0) return

  const activeProject = projectNames[currentIndex.value % projectNames.length]
  currentProjectName.value = activeProject
  const data = projectsMap[activeProject]

  const phases = ['需求', '设计', '编码', '测试', '端到端']
  const aiData = phases.map(ph => {
    const item = data.find(d => d.phase === ph)
    return item ? item.ai_days : 0
  })
  const tradData = phases.map(ph => {
    const item = data.find(d => d.phase === ph)
    return item ? item.trad_days : 0
  })

  const option = {
    backgroundColor: 'transparent',
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    legend: { textStyle: { color: '#ccc' }, top: 0 },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: {
      type: 'category',
      data: phases,
      axisLine: { lineStyle: { color: '#444' } },
      axisLabel: { color: '#ccc' }
    },
    yAxis: {
      type: 'value',
      name: '(工作量/人天)',
      nameTextStyle: { color: '#888' },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#222', type: 'dashed' } },
      axisLabel: { color: '#ccc' }
    },
    series: [
      {
        name: 'AI 协助',
        type: 'bar',
        barWidth: '20%',
        data: aiData,
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#00f2ff' },
            { offset: 1, color: '#0072ff' }
          ]),
          borderRadius: [4, 4, 0, 0]
        }
      },
      {
        name: '传统方式',
        type: 'bar',
        barWidth: '20%',
        data: tradData,
        itemStyle: {
          color: '#334455',
          borderRadius: [4, 4, 0, 0]
        }
      }
    ]
  }

  chart.setOption(option)
}

let rotationInterval
onMounted(() => {
  initChart()
  rotationInterval = setInterval(() => {
    currentIndex.value++
    updateChart()
  }, 10000)
  window.addEventListener('resize', () => chart && chart.resize())
})

onUnmounted(() => {
  clearInterval(rotationInterval)
  if (chart) chart.dispose()
})

watch(() => props.projects, updateChart, { deep: true })
</script>

<style scoped>
.efficiency-section { height: 100%; padding: 10px; }
.subtitle { font-size: 14px; color: var(--text-secondary); margin-bottom: 20px; }
.project-name { color: var(--accent-cyan); font-weight: bold; margin-left: 10px; }
.refresh-tag { float: right; opacity: 0.6; font-size: 12px; }
.chart-container { height: calc(100% - 40px); }
</style>
