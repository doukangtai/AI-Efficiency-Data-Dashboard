<template>
  <div class="dashboard-container">
    <header class="header">
      <div class="header-left">
        <div class="stats-mini">
          <span class="label">今日 Token 总消耗</span>
          <span class="value cyan">1.8M</span>
          <span class="divider"></span>
          <span class="label">30天平均 PR 硅含量</span>
          <span class="value green">38%</span>
        </div>
      </div>
      <h1 class="title">AI Native 研发效能实时看板</h1>
      <div class="timestamp">{{ currentTime }}</div>
    </header>

    <!-- Column 1: Ranking & PR Silicon -->
    <div class="section-left-top glass-card">
      <div class="section-label">全员 AI 使用概览</div>
      <LeaderBoard :data="tokenRanking" />
    </div>
    <div class="section-left-bottom glass-card">
      <div class="section-label">PR 硅含量占比</div>
      <DonutChart :data="prSilicon" />
    </div>

    <!-- Column 2: Project Efficiency Deep Dive -->
    <div class="section-center glass-card">
      <div class="section-label">项目提效深度穿透</div>
      <EfficiencyChart :projects="projects" />
    </div>

    <!-- Column 3: Infra & Team Analysis -->
    <div class="section-right-top glass-card">
      <div class="section-label">基础设施与团队分析</div>
      <DeploymentChart :data="deployments" />
    </div>
    <div class="section-right-bottom glass-card">
      <div class="section-label">各团队 AI 使用比例</div>
      <TeamUsageChart :data="teamUsage" />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import axios from 'axios'
import LeaderBoard from '../components/LeaderBoard.vue'
import DonutChart from '../components/DonutChart.vue'
import EfficiencyChart from '../components/EfficiencyChart.vue'
import DeploymentChart from '../components/DeploymentChart.vue'
import TeamUsageChart from '../components/TeamUsageChart.vue'

const currentTime = ref('')
const tokenRanking = ref([])
const prSilicon = ref({})
const deployments = ref([])
const teamUsage = ref([])
const projects = ref([])

const updateTime = () => {
  const now = new Date()
  currentTime.value = now.toLocaleString('zh-CN', { 
    year: 'numeric', month: '2-digit', day: '2-digit', 
    hour: '2-digit', minute: '2-digit', second: '2-digit', 
    hour12: false 
  }) + ' CST'
}

const fetchData = async () => {
  try {
    const res = await axios.get('http://localhost:8080/api/v1/dashboard')
    const d = res.data
    tokenRanking.value = d.token_ranking
    prSilicon.value = d.pr_silicon
    deployments.value = d.deployments
    teamUsage.value = d.team_usage
    projects.value = d.projects
  } catch (e) {
    console.error('Failed to fetch dashboard data', e)
  }
}

let timeInterval, dataInterval
onMounted(() => {
  updateTime()
  fetchData()
  timeInterval = setInterval(updateTime, 1000)
  dataInterval = setInterval(fetchData, 60000) // 1 min refresh for all
})

onUnmounted(() => {
  clearInterval(timeInterval)
  clearInterval(dataInterval)
})
</script>

<style scoped>
.header-left {
  display: flex;
  align-items: center;
}

.stats-mini {
  display: flex;
  gap: 15px;
  font-size: 13px;
}

.stats-mini .label { color: var(--text-secondary); }
.stats-mini .value { font-weight: bold; font-size: 18px; }
.stats-mini .cyan { color: var(--accent-cyan); }
.stats-mini .green { color: #50ff64; }
.stats-mini .divider { width: 1px; height: 20px; background: rgba(255,255,255,0.2); margin: 0 5px; }

.section-label {
  font-weight: 600;
  letter-spacing: 1px;
}
</style>
