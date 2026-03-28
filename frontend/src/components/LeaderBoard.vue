<template>
  <div class="leaderboard">
    <div class="subtitle">
      <span class="icon">🏆</span> 全员 Token 使用排行 
      <span class="refresh-tag">10s 自动刷新</span>
    </div>
    <div class="user-list">
      <div v-for="(user, index) in data" :key="user.id" class="user-row" :class="'rank-' + (index + 1)">
        <div class="rank-container">
          <div class="rank-hex" :class="{ 'top-three': index < 3 }">
            <span class="rank-num">{{ index + 1 }}</span>
          </div>
        </div>
        
        <div class="avatar-container">
          <img :src="user.avatar_url || defaultAvatar" class="avatar-img" alt="avatar" />
          <div v-if="index < 3" class="crown"></div>
        </div>

        <div class="user-info">
          <div class="name-row">
            <span class="name">{{ user.user_name }}</span>
            <span class="usage">{{ formatUsage(user.daily_usage) }}</span>
          </div>
          <div class="progress-container">
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: getWidth(user.daily_usage) }">
                <div class="glow"></div>
              </div>
            </div>
            <div class="percentage">{{ Math.round(user.daily_usage / maxUsage * 100) }}%</div>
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

const getWidth = (val) => {
  return (val / maxUsage.value * 100) + '%'
}
</script>

<style scoped>
.leaderboard { padding: 15px 20px; height: 100%; display: flex; flex-direction: column; }

.subtitle { 
  font-family: var(--font-display);
  font-size: 15px; 
  color: var(--text-secondary); 
  margin-bottom: 24px; 
  letter-spacing: 1.5px;
  text-transform: uppercase;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.refresh-tag { 
  background: rgba(0, 242, 255, 0.05);
  padding: 2px 8px;
  border-radius: 4px;
  border: 1px solid rgba(0, 242, 255, 0.1);
  font-size: 14px;
}

.user-list { 
  display: flex; 
  flex-direction: column; 
  gap: 14px; 
  flex: 1;
  overflow-y: auto;
  padding-right: 5px;
  padding-bottom: 50px; /* Ensure last item is fully visible */
}

/* Custom Scrollbar */
.user-list::-webkit-scrollbar { width: 4px; }
.user-list::-webkit-scrollbar-track { background: transparent; }
.user-list::-webkit-scrollbar-thumb { background: rgba(0, 242, 255, 0.2); border-radius: 10px; }

.user-row { 
  display: flex; 
  align-items: center; 
  gap: 16px; 
  padding: 10px;
  background: rgba(255, 255, 255, 0.02);
  border-radius: 8px;
  border: 1px solid transparent;
  transition: all 0.3s ease;
}

.user-row:hover {
  background: rgba(0, 242, 255, 0.05);
  border-color: rgba(0, 242, 255, 0.1);
  transform: translateX(5px);
}

.rank-container { width: 32px; flex-shrink: 0; }
.rank-hex {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.05);
  clip-path: polygon(25% 0%, 75% 0%, 100% 50%, 75% 100%, 25% 100%, 0% 50%);
  font-weight: 800;
  font-size: 15px;
  color: var(--text-secondary);
}

.rank-1 .rank-hex { background: linear-gradient(135deg, #ffd700, #ff8c00); color: #000; box-shadow: 0 0 15px rgba(255, 215, 0, 0.4); }
.rank-2 .rank-hex { background: linear-gradient(135deg, #e0e0e0, #9e9e9e); color: #000; }
.rank-3 .rank-hex { background: linear-gradient(135deg, #cd7f32, #8b4513); color: #000; }

.avatar-container { position: relative; }
.avatar-img { 
  width: 40px; 
  height: 40px; 
  border-radius: 50%; 
  border: 2px solid rgba(255, 255, 255, 0.1);
  object-fit: cover;
  transition: border-color 0.3s;
}

.rank-1 .avatar-img { border-color: #ffd700; }
.rank-2 .avatar-img { border-color: #e0e0e0; }
.rank-3 .avatar-img { border-color: #cd7f32; }

.user-info { flex: 1; display: flex; flex-direction: column; gap: 6px; }
.name-row { display: flex; justify-content: space-between; align-items: flex-end; }
.name { font-weight: 700; font-size: 18px; color: var(--text-primary); }
.usage { color: var(--accent-cyan); font-family: 'JetBrains Mono', monospace; font-size: 16px; font-weight: 600; }
.usage small { font-size: 11px; opacity: 0.6; margin-left: 2px; }

.progress-container { display: flex; align-items: center; gap: 10px; }
.progress-bar { flex: 1; height: 4px; background: rgba(255, 255, 255, 0.05); border-radius: 2px; overflow: hidden; }
.progress-fill { 
  height: 100%; 
  background: linear-gradient(90deg, var(--accent-blue), var(--accent-cyan)); 
  border-radius: 2px; 
  position: relative;
  transition: width 1s cubic-bezier(0.34, 1.56, 0.64, 1);
}

.progress-fill .glow {
  position: absolute;
  top: 0; right: 0; bottom: 0; left: 0;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
  animation: shimmer 2s infinite;
}

@keyframes shimmer {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

.percentage { font-size: 12px; font-weight: 600; color: var(--text-secondary); width: 30px; text-align: right; font-family: 'JetBrains Mono', monospace; }
</style>
