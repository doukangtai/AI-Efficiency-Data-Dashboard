<template>
  <div class="donut-section">
    <div class="subtitle">30天 PR 硅含量占比</div>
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
    tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
    legend: { textStyle: { color: '#ccc' }, bottom: 0, icon: 'circle' },
    series: [
      {
        name: 'PR 硅含量',
        type: 'pie',
        radius: ['55%', '75%'],
        avoidLabelOverlap: false,
        itemStyle: { borderRadius: 10, borderColor: '#060b19', borderWidth: 2 },
        label: {
          show: true,
          position: 'center',
          formatter: () => `{val|${ratio}%}\n{lbl|AI 生产代\n码行数}`,
          rich: {
            val: { fontSize: 24, fontWeight: 'bold', color: '#fff' },
            lbl: { fontSize: 12, color: '#888', lineHeight: 18 }
          }
        },
        data: [
          { 
            value: aiVal, 
            name: 'AI 协助代码', 
            itemStyle: { color: new echarts.graphic.LinearGradient(0,0,0,1, [{offset:0, color: '#a033ff'}, {offset:1, color: '#6d28d9'}]) }
          },
          { 
            value: humanVal, 
            name: '人类手写代码', 
            itemStyle: { color: '#334455' }
          }
        ]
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
.donut-section { height: 100%; padding: 10px; }
.subtitle { font-size: 14px; color: var(--text-secondary); margin-bottom: 20px; }
.chart-container { height: calc(100% - 40px); }
</style>
