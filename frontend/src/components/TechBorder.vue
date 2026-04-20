<template>
  <div class="tech-card">
    <!-- SVG Corners -->
    <svg class="corner-svg top-left" width="20" height="20">
      <path d="M 0 20 L 0 0 L 20 0" fill="none" stroke="var(--accent-cyan)" stroke-width="2" />
    </svg>
    <svg class="corner-svg top-right" width="20" height="20">
      <path d="M 0 0 L 20 0 L 20 20" fill="none" stroke="var(--accent-cyan)" stroke-width="2" />
    </svg>
    <svg class="corner-svg bottom-left" width="20" height="20">
      <path d="M 0 0 L 0 20 L 20 20" fill="none" stroke="var(--accent-cyan)" stroke-width="2" />
    </svg>
    <svg class="corner-svg bottom-right" width="20" height="20">
      <path d="M 0 20 L 20 20 L 20 0" fill="none" stroke="var(--accent-cyan)" stroke-width="2" />
    </svg>

    <!-- Content -->
    <div class="tech-content">
      <slot></slot>
    </div>

    <!-- Decorative Lines -->
    <div class="decoration decoration-top"></div>
    <div class="decoration decoration-bottom"></div>
  </div>
</template>

<style scoped>
.tech-card {
  position: relative;
  background: rgba(8, 15, 33, 0.7);
  border: 1px solid rgba(0, 242, 255, 0.1);
  box-shadow: inset 0 0 20px rgba(0, 242, 255, 0.05);
  transition: all 0.4s ease;
  height: 100%;
  width: 100%;
  display: flex;
  flex-direction: column;
}

.tech-card:hover {
  border-color: rgba(0, 242, 255, 0.3);
  box-shadow: inset 0 0 30px rgba(0, 242, 255, 0.1), 0 0 20px rgba(0, 242, 255, 0.1);
}

.corner-svg {
  position: absolute;
  z-index: 2;
  filter: drop-shadow(0 0 5px var(--accent-cyan));
}

.top-left { top: -2px; left: -2px; }
.top-right { top: -2px; right: -2px; }
.bottom-left { bottom: -2px; left: -2px; }
.bottom-right { bottom: -2px; right: -2px; }

.tech-content {
  position: relative;
  min-height: 100%;
  width: 100%;
  padding: var(--section-padding);
  display: flex;
  flex-direction: column;
}

@media (min-width: 2500px) {
  .corner-svg { transform: scale(1.5); }
}

@media (min-width: 3700px) {
  .corner-svg { transform: scale(2.5); }
}

/* Ensure any component child in the slot fills the space */
.tech-content > *:not(.section-label) {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.decoration {
  position: absolute;
  background: var(--accent-cyan);
  opacity: 0.3;
  z-index: 1;
}

.decoration-top {
  top: 0;
  left: 20%;
  right: 20%;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--accent-cyan), transparent);
}

.decoration-bottom {
  bottom: 0;
  left: 20%;
  right: 20%;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--accent-cyan), transparent);
}
</style>
