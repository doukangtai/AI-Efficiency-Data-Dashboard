<template>
  <div class="admin-container">
    <div class="admin-header">
      <h2 class="title">数据校准与分析控制台</h2>
      <button @click="logout" class="logout-btn">DISCONNECT</button>
    </div>

    <div class="admin-grid">
      <!-- Calibration Section -->
      <TechBorder>
        <div class="p-20">
          <h3 class="section-title">指标纠偏 (Metric Calibration)</h3>
          <div class="control-group">
            <label>AI 生成比重校准系数</label>
            <input v-model="calibrationData.aiWeight" type="number" step="0.1" />
          </div>
          <div class="control-group">
            <label>Token 消耗折算率</label>
            <input v-model="calibrationData.tokenRate" type="number" step="0.01" />
          </div>
          <button @click="saveCalibration" :disabled="saving" class="apply-btn">
            RUN CALIBRATION
          </button>
        </div>
      </TechBorder>

      <!-- Upload Section -->
      <TechBorder>
        <div class="p-20">
          <h3 class="section-title">数据灌入 (Data Ingestion)</h3>
          <p class="desc">支持 CSV/JSON 格式的效能数据包</p>
          <div class="upload-area">
            <input type="file" @change="handleFileChange" id="fileInput" />
            <label for="fileInput" class="file-label">
              {{ fileName || 'SELECT DATA PACKAGE' }}
            </label>
          </div>
          <button @click="uploadFile" :disabled="!selectedFile || uploading" class="apply-btn">
            INGEST DATA
          </button>
        </div>
      </TechBorder>
    </div>
    
    <div v-if="message" class="toast">{{ message }}</div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import TechBorder from '../components/TechBorder.vue'

const router = useRouter()
const message = ref('')
const saving = ref(false)
const uploading = ref(false)
const selectedFile = ref(null)
const fileName = ref('')

const calibrationData = ref({ aiWeight: 1.2, tokenRate: 0.85 })

const showToast = (txt) => {
  message.value = txt
  setTimeout(() => message.value = '', 3000)
}

const saveCalibration = async () => {
  saving.value = true
  setTimeout(() => {
    saving.value = false
    showToast('CALIBRATION SUCCESSFUL')
  }, 1000)
}

const handleFileChange = (e) => {
  const file = e.target.files[0]
  if (file) {
    selectedFile.value = file
    fileName.value = file.name
  }
}

const uploadFile = async () => {
  uploading.value = true
  setTimeout(() => {
    uploading.value = false
    selectedFile.value = null
    fileName.value = ''
    showToast('DATA INGESTED SUCCESSFULLY')
  }, 1500)
}

const logout = () => {
  localStorage.removeItem('isAuthenticated')
  router.push('/login')
}
</script>

<style scoped>
.admin-container {
  padding: 40px;
  max-width: 1200px;
  margin: 0 auto;
}

.admin-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 40px;
}

.title {
  color: var(--accent-cyan);
  font-family: var(--font-display);
  letter-spacing: 2px;
}

.admin-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 30px;
}

.p-20 { padding: 30px; }

.section-title {
  font-size: 18px;
  color: #fff;
  margin-bottom: 24px;
  border-left: 3px solid var(--accent-cyan);
  padding-left: 12px;
}

.desc { color: var(--text-secondary); margin-bottom: 20px; font-size: 14px; }

.control-group { margin-bottom: 20px; }
.control-group label { display: block; margin-bottom: 8px; font-size: 13px; color: var(--text-secondary); }

input[type="number"] {
  width: 100%;
  padding: 10px 14px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #fff;
  outline: none;
}

input[type="number"]:focus {
  border-color: var(--accent-cyan);
}

.upload-area { margin-bottom: 24px; }
#fileInput { display: none; }
.file-label {
  display: block;
  padding: 20px;
  border: 2px dashed rgba(0, 242, 255, 0.2);
  text-align: center;
  color: var(--accent-cyan);
  cursor: pointer;
  font-size: 13px;
}

.apply-btn {
  width: 100%;
  padding: 12px;
  background: transparent;
  border: 1px solid var(--accent-cyan);
  color: var(--accent-cyan);
  font-family: var(--font-display);
  font-weight: bold;
  cursor: pointer;
  transition: all 0.3s;
}

.apply-btn:hover:not(:disabled) {
  background: var(--accent-cyan);
  color: #000;
  box-shadow: 0 0 15px var(--accent-cyan);
}

.logout-btn {
  background: transparent;
  border: 1px solid #ff4d4d;
  color: #ff4d4d;
  padding: 8px 16px;
  font-family: 'JetBrains Mono', monospace;
  cursor: pointer;
}

.toast {
  position: fixed;
  bottom: 40px;
  right: 40px;
  background: var(--accent-cyan);
  color: #000;
  padding: 12px 24px;
  font-weight: bold;
  box-shadow: 0 0 20px rgba(0, 242, 255, 0.4);
  animation: slideIn 0.3s ease;
}

@keyframes slideIn {
  from { transform: translateX(100%); opacity: 0; }
  to { transform: translateX(0); opacity: 1; }
}
</style>
