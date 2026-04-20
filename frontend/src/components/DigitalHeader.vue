<template>
  <header class="digital-header">
    <!-- Left Wing -->
    <div class="header-side left">
      <div class="header-decoration">
        <svg width="240" height="60" viewBox="0 0 240 60">
          <path d="M 0 30 L 80 30 L 100 10 L 220 10 L 240 30" fill="none" stroke="var(--accent-cyan)" stroke-width="1" opacity="0.4" />
          <path d="M 40 40 L 130 40 L 150 20 L 210 20" fill="none" stroke="var(--accent-blue)" stroke-width="2" opacity="0.2" />
        </svg>
      </div>
      <div class="status-indicator">
        <span class="dot pulse"></span>
        <span class="label">SYSTEM LIVE</span>
      </div>
    </div>

    <!-- Center Title -->
    <div class="header-center">
      <div class="title-bg"></div>
      <h1 class="title">AI Native 研发效能看板</h1>
      <div class="title-glow-line"></div>
    </div>

    <!-- Right Wing -->
    <div class="header-side right">
      <div class="timestamp">{{ time }}</div>
      <div class="header-decoration">
        <svg width="240" height="60" viewBox="0 0 240 60">
          <path d="M 240 30 L 160 30 L 140 10 L 20 10 L 0 30" fill="none" stroke="var(--accent-cyan)" stroke-width="1" opacity="0.4" />
          <path d="M 200 40 L 110 40 L 90 20 L 30 20" fill="none" stroke="var(--accent-blue)" stroke-width="2" opacity="0.2" />
        </svg>
      </div>
    </div>
  </header>
</template>

<script setup>
defineProps(['time'])
</script>

<style scoped>
.digital-header {
  height: var(--header-height);
  width: 100%;
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  padding: 0 10px;
  position: relative;
}

.header-side {
  display: flex;
  align-items: center;
  gap: calc(var(--font-size-base) * 1);
}

.header-side.right {
  justify-content: flex-end;
}

.header-center {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  padding: 10px 40px;
  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 10;
}

.title-bg {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(0, 242, 255, 0.08) 0%, transparent 100%);
  clip-path: polygon(10% 0, 90% 0, 100% 100%, 0 100%);
  border-top: 2px solid var(--accent-cyan);
  z-index: -1;
}

.title {
  margin: 0;
  font-size: calc(var(--font-size-base) * 2) !important;
  white-space: nowrap;
  letter-spacing: calc(var(--font-size-base) * 0.25);
}

.title-glow-line {
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--accent-cyan), transparent);
  width: 120%;
  margin-top: 4px;
  box-shadow: 0 0 12px var(--accent-cyan);
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--accent-cyan);
  font-family: 'JetBrains Mono', monospace;
  font-size: calc(var(--font-size-base) * 0.7);
  letter-spacing: 0.5px;
  margin-left: 10px;
}

.dot {
  width: calc(var(--font-size-base) * 0.5);
  height: calc(var(--font-size-base) * 0.5);
  background: var(--accent-cyan);
  border-radius: 50%;
}

.pulse {
  animation: pulse-glow 2s infinite;
}

@keyframes pulse-glow {
  0% { transform: scale(1); box-shadow: 0 0 0 0 rgba(0, 242, 255, 0.7); }
  70% { transform: scale(1.4); box-shadow: 0 0 0 8px rgba(0, 242, 255, 0); }
  100% { transform: scale(1); box-shadow: 0 0 0 0 rgba(0, 242, 255, 0); }
}

.timestamp { 
  font-family: 'JetBrains Mono', monospace;
  color: var(--text-secondary); 
  font-size: calc(var(--font-size-base) * 0.8);
  letter-spacing: 0.5px;
}

.header-decoration {
  opacity: 0.6;
}

@media (min-width: 2500px) {
  .header-decoration { transform: scale(1.5); }
}

@media (min-width: 3700px) {
  .header-decoration { transform: scale(2.2); }
}
</style>
