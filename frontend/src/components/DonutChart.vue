<template>
  <div class="donut-section">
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

  const aiVal = props.data.ai_lines || 0
  const humanVal = props.data.human_lines || 0
  const total = aiVal + humanVal
  const ratio = total > 0 ? ((aiVal / total) * 100).toFixed(0) : 0

    const isHighRes = window.innerWidth > 2500
    const isUltraHighRes = window.innerWidth > 3700
    const ratioFontSize = isUltraHighRes ? 64 : (isHighRes ? 48 : 32)
    const labelFontSize = isUltraHighRes ? 24 : (isHighRes ? 18 : 12)

    const option = {
      backgroundColor: 'transparent',
      tooltip: { 
        trigger: 'item', 
        backgroundColor: 'rgba(8, 15, 33, 0.9)',
        borderColor: '#00f2ff',
        textStyle: { color: '#fff', fontSize: labelFontSize + 2 },
        formatter: '{b}: {c} lines ({d}%)' 
      },
      series: [
        {
          name: 'PR 硅含量',
          type: 'pie',
          radius: ['50%', '75%'],
          center: ['50%', '50%'],
          avoidLabelOverlap: false,
          itemStyle: { 
            borderRadius: 4, 
            borderColor: 'rgba(0,0,0,0.5)', 
            borderWidth: 2 
          },
          label: {
            show: true,
            position: 'center',
            formatter: '{r|' + ratio + '%}\n{t|AI EFFICIENCY}',
            rich: {
              r: { 
                fontSize: ratioFontSize, 
                fontWeight: '800',
                color: '#00f2ff', 
                textShadowBlur: 10,
                textShadowColor: 'rgba(0, 242, 255, 0.5)',
                lineHeight: ratioFontSize * 1.2
              },
              t: {
                fontSize: labelFontSize,
                color: '#8b9eb0',
                letterSpacing: 2
              }
            }
          },
        data: [
          { 
            value: aiVal, 
            name: 'AI 生成', 
            itemStyle: { 
              color: '#00f2ff',
              shadowBlur: 10,
              shadowColor: 'rgba(0, 242, 255, 0.4)'
            }
          },
          { 
            value: humanVal, 
            name: '人工编写', 
            itemStyle: { color: 'rgba(255, 255, 255, 0.1)' }
          }
        ]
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
.donut-section { 
  height: 100%; 
  padding: 10px; 
  display: flex; 
  flex-direction: column; 
}
.chart-container { flex: 1; width: 100%; height: 100%; }
</style>
