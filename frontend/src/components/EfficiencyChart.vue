<template>
  <div class="efficiency-section">
    <div class="subtitle">
      <div class="title-group">
        项目提效估算: <span class="project-name">{{ currentProjectName }}</span>
      </div>
      <span class="refresh-tag">10s 循环轮播</span>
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
    tooltip: { 
      trigger: 'axis', 
      axisPointer: { type: 'shadow' },
      backgroundColor: 'rgba(13, 22, 45, 0.9)',
      borderColor: 'rgba(0, 242, 255, 0.3)',
      textStyle: { color: '#fff', fontSize: 14 }
    },
    legend: { 
      textStyle: { color: '#94a3b8', fontSize: 14 }, 
      top: 0,
      icon: 'roundRect'
    },
    grid: { left: '3%', right: '4%', bottom: '10%', top: '20%', containLabel: true },
    xAxis: {
      type: 'category',
      data: phases,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } },
      axisLabel: { color: '#94a3b8', fontSize: 14 },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      name: '工作量 (人天)',
      nameTextStyle: { color: '#94a3b8', fontSize: 13, align: 'right', padding: [0, -25, 0, 0] },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.05)', type: 'dashed' } },
      axisLabel: { color: '#94a3b8', fontSize: 13 }
    },
    series: [
      {
        name: 'AI 辅助',
        type: 'bar',
        barWidth: '25%',
        data: aiData,
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#00f2ff' },
            { offset: 1, color: '#0072ff' }
          ]),
          borderRadius: [4, 4, 0, 0]
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 15,
            shadowColor: 'rgba(0, 242, 255, 0.5)'
          }
        }
      },
      {
        name: '传统方式',
        type: 'bar',
        barWidth: '25%',
        data: tradData,
        itemStyle: {
          color: 'rgba(255, 255, 255, 0.08)',
          borderRadius: [4, 4, 0, 0]
        }
      }
    ]
  }

  chart.setOption(option)
}

let rotationInterval
let resizeHandler

onMounted(() => {
  initChart()
  rotationInterval = setInterval(() => {
    currentIndex.value++
    updateChart()
  }, 10000)
  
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
  clearInterval(rotationInterval)
  window.removeEventListener('resize', resizeHandler)
  if (chart) chart.dispose()
})

watch(() => props.projects, updateChart, { deep: true })
</script>

<style scoped>
.efficiency-section { height: 100%; padding: 10px; display: flex; flex-direction: column; }
.subtitle { 
  font-family: var(--font-display);
  font-size: 14px; 
  color: var(--text-secondary); 
  margin-bottom: 8px; 
  letter-spacing: 1.2px;
  text-transform: uppercase;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.project-name { color: var(--accent-cyan); font-weight: 700; margin-left: 8px; text-shadow: 0 0 8px rgba(0, 242, 255, 0.4); }
.refresh-tag { color: var(--accent-purple); font-weight: 600; opacity: 0.8; }
.chart-container { flex: 1; min-height: 0; }
</style>
