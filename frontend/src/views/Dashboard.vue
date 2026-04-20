<template>
  <div class="dashboard-container">
    <DigitalHeader :time="currentTime" />

    <!-- Column 1: Infra & PR Silicon -->
    <div class="section-left-top">
      <TechBorder>
        <div class="section-label">基础设施分析</div>
        <DeploymentChart :data="deployments" />
      </TechBorder>
    </div>
    <div class="section-left-bottom">
      <TechBorder>
        <div class="section-label">PR 硅含量占比</div>
        <DonutChart :data="prSilicon" />
      </TechBorder>
    </div>

    <!-- Column 2: AI Usage Overview (Dominant) -->
    <div class="section-center">
      <TechBorder>
        <div class="section-label">全员 AI 使用概览</div>
        <LeaderBoard :data="tokenRanking" />
      </TechBorder>
    </div>

    <!-- Column 3: Project & Team Monitoring -->
    <div class="section-right-top">
      <TechBorder>
        <div class="section-label">项目提效深度穿透</div>
        <EfficiencyChart :projects="projects" />
      </TechBorder>
    </div>
    <div class="section-right-bottom">
      <TechBorder>
        <div class="section-label">各团队 AI 使用比例</div>
        <TeamUsageChart :data="teamUsage" />
      </TechBorder>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { mockDashboardData } from '../api/mock'
import TechBorder from '../components/TechBorder.vue'
import DigitalHeader from '../components/DigitalHeader.vue'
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
  const d = mockDashboardData
  tokenRanking.value = d.token_ranking
  prSilicon.value = d.pr_silicon
  deployments.value = d.deployments
  teamUsage.value = d.team_usage
  projects.value = d.projects
}

let timeInterval, dataInterval
onMounted(() => {
  updateTime()
  fetchData()
  timeInterval = setInterval(updateTime, 1000)
  dataInterval = setInterval(fetchData, 10000)
})

onUnmounted(() => {
  clearInterval(timeInterval)
  clearInterval(dataInterval)
})
</script>

<style scoped>
/* Grid Layout System */
.dashboard-container {
  display: grid;
  grid-template-columns: 28% 44% 28%;
  grid-template-rows: var(--header-height) 1fr 1fr;
  height: 100vh;
  gap: var(--section-gap);
  padding: 0 var(--section-padding) var(--section-padding);
  overflow: hidden;
}

.dashboard-container > *:first-child {
  grid-column: 1 / -1;
}

.section-left-top { grid-column: 1; grid-row: 2; height: 100%; min-width: 0; }
.section-left-bottom { grid-column: 1; grid-row: 3; height: 100%; min-width: 0; }
.section-center { grid-column: 2; grid-row: 2 / 4; height: 100%; min-width: 0; }
.section-right-top { grid-column: 3; grid-row: 2; height: 100%; min-width: 0; }
.section-right-bottom { grid-column: 3; grid-row: 3; height: 100%; min-width: 0; }

@media (max-width: 1400px) {
  .dashboard-container {
    grid-template-columns: 1fr 1.3fr 1fr;
    grid-template-rows: var(--header-height) 1fr 1fr;
  }
}

@media (max-width: 1200px) {
  .dashboard-container {
    display: flex;
    flex-direction: column;
    height: auto;
    gap: 20px;
    padding-top: 100px; /* Space for fixed header if needed */
  }
  .section-center, .section-left-top, .section-left-bottom, .section-right-top, .section-right-bottom {
    width: 100%;
    height: 450px;
    margin-bottom: 20px;
  }
}

.section-label {
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 2px;
  text-transform: uppercase;
  color: var(--accent-cyan);
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
  text-shadow: 0 0 10px rgba(0, 242, 255, 0.4);
}

.section-label::before {
  content: "";
  width: 3px;
  height: 12px;
  background: var(--accent-cyan);
  box-shadow: 0 0 8px var(--accent-cyan);
}

.chart-container {
  flex: 1;
  height: 100%;
  width: 100%;
}
</style>
