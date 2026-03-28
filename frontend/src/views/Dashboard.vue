<template>
  <div class="dashboard-container">
    <header class="header">
      <div class="header-left">
        <div class="live-indicator">
          <span class="pulse"></span>
          <span class="text">系统实时在线</span>
        </div>
        <div class="stats-mini">
          <div class="stat-item">
            <span class="label">今日 Token 消耗</span>
            <span class="value cyan">1.8M</span>
          </div>
          <div class="stat-item">
            <span class="label">平均 PR 硅含量</span>
            <span class="value green">38%</span>
          </div>
        </div>
      </div>
      <h1 class="title">AI Native 研发效能实时看板</h1>
      <div class="header-right">
        <div class="timestamp">{{ currentTime }}</div>
      </div>
    </header>

    <!-- Column 1: Infra & PR Silicon -->
    <div class="section-left-top glass-card">
      <div class="section-label">基础设施与团队分析</div>
      <DeploymentChart :data="deployments" />
    </div>
    <div class="section-left-bottom glass-card">
      <div class="section-label">PR 硅含量占比</div>
      <DonutChart :data="prSilicon" />
    </div>

    <!-- Column 2: AI Usage Overview (Dominant) -->
    <div class="section-center glass-card">
      <div class="section-label">全员 AI 使用概览</div>
      <LeaderBoard :data="tokenRanking" />
    </div>

    <!-- Column 3: Project & Team Monitoring -->
    <div class="section-right-top glass-card">
      <div class="section-label">项目提效深度穿透</div>
      <EfficiencyChart :projects="projects" />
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
  dataInterval = setInterval(fetchData, 10000) // 10s refresh for all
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
  gap: 30px;
}

.live-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(0, 242, 255, 0.1);
  padding: 4px 12px;
  border-radius: 20px;
  border: 1px solid rgba(0, 242, 255, 0.2);
}

.live-indicator .text {
  font-size: 13px;
  font-weight: 700;
  color: var(--accent-cyan);
  letter-spacing: 1.2px;
}

.pulse {
  width: 8px;
  height: 8px;
  background: var(--accent-cyan);
  border-radius: 50%;
  box-shadow: 0 0 0 rgba(0, 242, 255, 0.7);
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(0, 242, 255, 0.7); }
  70% { transform: scale(1); box-shadow: 0 0 0 6px rgba(0, 242, 255, 0); }
  100% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(0, 242, 255, 0); }
}

.stats-mini {
  display: flex;
  gap: 20px;
}

.stat-item {
  display: flex;
  flex-direction: column;
}

.stats-mini .label { 
  font-size: 14px;
  color: var(--text-secondary);
  letter-spacing: 1px;
  margin-bottom: 2px;
}

.stats-mini .value { 
  font-weight: 700; 
  font-size: 20px; 
  font-family: var(--font-display);
}

.stats-mini .cyan { color: var(--accent-cyan); text-shadow: 0 0 10px rgba(0, 242, 255, 0.3); }
.stats-mini .green { color: #50ff64; text-shadow: 0 0 10px rgba(80, 255, 100, 0.3); }

.section-label {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 1.5px;
  text-transform: uppercase;
  color: var(--text-secondary);
  margin-bottom: 12px;
}
</style>
