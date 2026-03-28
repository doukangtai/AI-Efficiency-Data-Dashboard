<template>
  <div class="donut-section">
    <div class="subtitle">PR 硅含量占比 (AI vs 人类)</div>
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

  const aiVal = props.data.ai_lines || 0
  const humanVal = props.data.human_lines || 0
  const total = aiVal + humanVal
  const ratio = total > 0 ? ((aiVal / total) * 100).toFixed(0) : 0

  const option = {
    backgroundColor: 'transparent',
    tooltip: { 
      trigger: 'item', 
      backgroundColor: 'rgba(13, 22, 45, 0.9)',
      borderColor: 'rgba(0, 242, 255, 0.3)',
      textStyle: { color: '#fff', fontSize: 14 },
      formatter: '{b}: {c} lines ({d}%)' 
    },
    legend: { 
      textStyle: { color: '#94a3b8', fontSize: 13 }, 
      bottom: '12%', 
      icon: 'circle' 
    },
    series: [
      {
        name: 'PR 硅含量',
        type: 'pie',
        radius: ['55%', '75%'],
        center: ['50%', '38%'],
        avoidLabelOverlap: false,
        itemStyle: { 
          borderRadius: 10, 
          borderColor: 'transparent', 
          borderWidth: 2 
        },
        label: {
          show: true,
          position: 'center',
          formatter: '{l|' + ratio + '%}\n{l|AI 贡献度}',
          rich: {
            l: { 
              fontSize: 18, 
              fontWeight: '700',
              color: '#fff', 
              lineHeight: 30,
              letterSpacing: 1
            }
          }
        },
        data: [
          { 
            value: aiVal, 
            name: 'AI 生成代码', 
            itemStyle: { 
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: '#00f2ff' },
                { offset: 1, color: '#0072ff' }
              ]),
              shadowBlur: 20,
              shadowColor: 'rgba(0, 242, 255, 0.3)'
            }
          },
          { 
            value: humanVal, 
            name: '人工编写代码', 
            itemStyle: { color: 'rgba(255, 255, 255, 0.08)' }
          }
        ]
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
.donut-section { height: 100%; padding: 10px; display: flex; flex-direction: column; }
.subtitle { 
  font-family: var(--font-display);
  font-size: 14px; 
  color: var(--text-secondary); 
  margin-bottom: 8px; 
  letter-spacing: 1.2px;
  text-transform: uppercase;
}
.chart-container { flex: 1; min-height: 0; }
</style>
