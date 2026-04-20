<template>
  <div class="leaderboard">
    <div class="subtitle">
      <div class="title-main">
        <span class="icon">🏆</span> 全员 Token 使用排行
      </div>
      <span class="refresh-tag">REALTIME SYNC</span>
    </div>
    
    <div class="user-list">
      <div v-for="(user, index) in data" :key="user.id" class="user-row" :style="{ '--delay': index * 0.1 + 's' }">
        <div class="scanline"></div>
        
        <div class="rank-container">
          <div class="rank-hex" :class="{ 'top-three': index < 3 }">
            {{ index + 1 }}
          </div>
        </div>
        
        <div class="avatar-container">
          <img :src="user.avatar_url || defaultAvatar" class="avatar-img" />
          <div v-if="index < 3" class="glow-ring" :class="'rank-' + (index + 1)"></div>
        </div>

        <div class="user-info">
          <div class="name-row">
            <span class="name">{{ user.user_name }}</span>
            <span class="usage">{{ formatUsage(user.daily_usage) }}</span>
          </div>
          <div class="progress-outer">
            <div class="progress-inner" :style="{ width: getWidth(user.daily_usage) }">
              <div class="progress-glow"></div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import defaultAvatar from '../assets/avatar_default.png'
const props = defineProps(['data'])

const formatUsage = (val) => {
  if (val > 1000000) return (val / 1000000).toFixed(2) + 'M'
  if (val > 1000) return (val / 1000).toFixed(1) + 'K'
  return val
}

const maxUsage = computed(() => Math.max(...props.data.map(u => u.daily_usage), 1))
const getWidth = (val) => (val / maxUsage.value * 100) + '%'
</script>

<style scoped>
.leaderboard { 
  padding: 20px; 
  height: 100%; 
  display: flex; 
  flex-direction: column;
}

.subtitle { 
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.title-main {
  font-family: var(--font-display);
  font-size: 16px;
  color: var(--accent-cyan);
  letter-spacing: 1px;
  font-weight: 700;
}

.refresh-tag {
  font-family: 'JetBrains Mono', monospace;
  font-size: 11px;
  color: var(--accent-purple);
  border: 1px solid rgba(188, 78, 216, 0.3);
  padding: 1px 6px;
  border-radius: 2px;
}

.user-list { 
  flex: 1;
  overflow-y: auto;
  padding-right: 8px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.user-list::-webkit-scrollbar { width: 4px; }
.user-list::-webkit-scrollbar-thumb { background: var(--accent-cyan); border-radius: 2px; }

.user-row { 
  position: relative;
  display: flex; 
  align-items: center; 
  gap: 15px; 
  padding: 10px 14px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-left: 3px solid transparent;
  transition: all 0.3s ease;
  animation: fadeIn 0.5s ease backwards;
  animation-delay: var(--delay);
  overflow: hidden;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateX(-10px); }
  to { opacity: 1; transform: translateX(0); }
}

.user-row:hover {
  background: rgba(0, 242, 255, 0.08);
  border-color: rgba(0, 242, 255, 0.2);
  border-left-color: var(--accent-cyan);
}

.scanline {
  position: absolute;
  top: 0; left: 0; right: 0; height: 100%;
  background: linear-gradient(to bottom, transparent, rgba(0, 242, 255, 0.05), transparent);
  transform: translateY(-100%);
  animation: scan 4s linear infinite;
  pointer-events: none;
}

@keyframes scan {
  0% { transform: translateY(-100%); }
  50% { transform: translateY(100%); }
  100% { transform: translateY(100%); }
}

.rank-hex {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.1);
  clip-path: polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%);
  font-weight: 800;
  color: var(--text-secondary);
  font-size: 14px;
}

.top-three { background: var(--accent-cyan); color: #000; }

.avatar-img { 
  width: 44px; height: 44px; border-radius: 4px;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.glow-ring {
  position: absolute;
  inset: -2px;
  border: 2px solid transparent;
  border-radius: 6px;
  animation: ring-rotate 4s linear infinite;
}

.rank-1 { border-color: var(--accent-gold); box-shadow: 0 0 10px var(--accent-gold); }
.rank-2 { border-color: #e0e0e0; }
.rank-3 { border-color: #cd7f32; }

.user-info { flex: 1; min-width: 0; }
.name-row { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 2px; }
.name { 
  font-weight: 700; 
  color: #fff; 
  font-size: 15px; 
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-right: 8px;
}
.usage { 
  color: var(--accent-cyan); 
  font-family: 'JetBrains Mono', monospace; 
  font-weight: bold; 
  flex-shrink: 0;
  font-size: 14px;
}

.progress-outer { position: relative; height: 6px; background: rgba(255, 255, 255, 0.05); border-radius: 3px; }
.progress-inner { 
  height: 100%; background: linear-gradient(90deg, var(--accent-blue), var(--accent-cyan));
  border-radius: 3px;
  position: relative;
  transition: width 1s ease;
}

.progress-glow {
  position: absolute;
  top: 0; right: 0; bottom: 0; width: 10px;
  background: #fff;
  box-shadow: 0 0 10px 2px var(--accent-cyan);
  opacity: 0.8;
}

</style>
