<template>
  <div class="leaderboard">
    <div class="subtitle">全员 Token 使用排行 <span class="refresh-tag">60s 辅助</span></div>
    <div class="user-list">
      <div v-for="(user, index) in data" :key="user.id" class="user-row">
        <div class="rank" :class="{ 'top-three': index < 3 }">
          {{ index + 1 }}
        </div>
        <div class="avatar">
           <div class="avatar-ph"></div>
        </div>
        <div class="user-info">
          <div class="name-row">
            <span class="name">{{ user.user_name }}</span>
            <span class="usage">{{ formatUsage(user.daily_usage) }}</span>
          </div>
          <div class="progress-bar">
            <div class="progress-fill" :style="{ width: getWidth(user.daily_usage) }"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const props = defineProps(['data'])

const formatUsage = (val) => {
  if (val > 1000) return (val / 1000).toFixed(1) + 'K'
  return val
}

const getWidth = (val) => {
  const max = Math.max(...props.data.map(u => u.daily_usage), 1)
  return (val / max * 100) + '%'
}
</script>

<style scoped>
.leaderboard { padding: 10px; }
.subtitle { font-size: 12px; color: var(--text-secondary); margin-bottom: 15px; }
.refresh-tag { float: right; opacity: 0.6; }

.user-list { display: flex; flex-direction: column; gap: 12px; }
.user-row { display: flex; align-items: center; gap: 10px; }

.rank { width: 24px; font-weight: bold; color: var(--text-secondary); }
.top-three { color: gold; text-shadow: 0 0 5px rgba(255, 215, 0, 0.5); }

.avatar-ph { width: 32px; height: 32px; background: rgba(255,255,255,0.1); border-radius: 50%; border: 1px solid var(--accent-cyan); }

.user-info { flex: 1; display: flex; flex-direction: column; gap: 4px; }
.name-row { display: flex; justify-content: space-between; font-size: 14px; }
.name { font-weight: 500; }
.usage { color: var(--accent-cyan); font-family: monospace; }

.progress-bar { height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px; overflow: hidden; }
.progress-fill { height: 100%; background: linear-gradient(90deg, var(--accent-blue), var(--accent-cyan)); border-radius: 3px; box-shadow: 0 0 8px var(--accent-cyan); transition: width 0.5s ease; }
</style>
