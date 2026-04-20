<template>
  <div class="efficiency-section">
    <div ref="chartRef" class="chart-container"></div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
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

  const isHighRes = window.innerWidth > 2500
  const isUltraHighRes = window.innerWidth > 3700
  const fontSize = isUltraHighRes ? 22 : (isHighRes ? 16 : 11)

  const option = {
    backgroundColor: 'transparent',
    tooltip: { 
      trigger: 'axis', 
      axisPointer: { type: 'shadow' },
      backgroundColor: 'rgba(8, 15, 33, 0.9)',
      borderColor: '#00f2ff',
      textStyle: { color: '#fff', fontSize: fontSize + 2 }
    },
    legend: { 
      textStyle: { color: '#8b9eb0', fontSize: fontSize }, 
      right: '5%',
      bottom: '0%',
      icon: 'roundRect'
    },
    grid: { left: '5%', right: '5%', bottom: '15%', top: '12%', containLabel: true },
    xAxis: {
      type: 'category',
      data: phases,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } },
      axisLabel: { color: '#8b9eb0', fontSize: fontSize },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      name: 'DAYS',
      nameTextStyle: { color: '#00f2ff', fontSize: fontSize - 1, align: 'right' },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.05)', type: 'dashed' } },
      axisLabel: { color: '#8b9eb0', fontSize: fontSize }
    },
    series: [
      {
        name: 'AI ASSIST',
        type: 'bar',
        barWidth: '20%',
        data: aiData,
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#00f2ff' },
            { offset: 1, color: '#0072ff' }
          ]),
          borderRadius: [2, 2, 0, 0],
          shadowBlur: 15,
          shadowColor: 'rgba(0, 242, 255, 0.4)'
        }
      },
      {
        name: 'TRADITIONAL',
        type: 'bar',
        barWidth: '20%',
        data: tradData,
        itemStyle: {
          color: 'rgba(255, 255, 255, 0.05)',
          borderRadius: [2, 2, 0, 0]
        }
      }
    ]
  }

  chart.setOption(option)
}

let rotationInterval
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
  
  rotationInterval = setInterval(() => {
    currentIndex.value++
    updateChart()
  }, 10000)
})

onUnmounted(() => {
  clearInterval(rotationInterval)
  if (resizeObserver) resizeObserver.disconnect()
  if (chart) chart.dispose()
})

watch(() => props.projects, updateChart, { deep: true })
</script>

<style scoped>
.efficiency-section { 
  height: 100%; 
  padding: 10px; 
  display: flex; 
  flex-direction: column; 
}
.chart-container { flex: 1; width: 100%; height: 100%; }
</style>
