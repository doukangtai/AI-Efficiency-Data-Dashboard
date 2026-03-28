<template>
  <div class="admin-layout">
    <nav class="sidebar glass-card">
      <div class="logo">看板后台</div>
      <div class="nav-links">
        <a href="#" class="active">指标纠偏</a>
        <a href="#" @click="logout">退出登录</a>
      </div>
    </nav>

    <main class="content">
      <div class="glass-card section">
        <h3>项目提效数据上报 (企微 CSV)</h3>
        <p class="desc">上传格式: 项目名,阶段,AI人天,传统人天</p>
        <div class="upload-area">
          <input type="file" ref="fileInput" accept=".csv" @change="handleFileUpload" />
          <button @click="$refs.fileInput.click()" class="btn-secondary">选择文件</button>
          <span v-if="selectedFile">{{ selectedFile.name }}</span>
          <button @click="uploadFile" :disabled="!selectedFile" class="btn-primary">上传解析</button>
        </div>
        <div v-if="uploadStatus" class="status-msg">{{ uploadStatus }}</div>
      </div>

      <div class="glass-card section">
        <h3>全局指标手动纠偏</h3>
        <div class="form-grid">
          <div class="input-item">
            <label>Token 总消耗 (如: 1.8M)</label>
            <input v-model="calibration.total_tokens" @change="saveCalibration('total_tokens')" />
          </div>
          <div class="input-item">
            <label>PR 硅含量 (如: 38%)</label>
            <input v-model="calibration.avg_pr_silicon" @change="saveCalibration('avg_pr_silicon')" />
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'

const router = useRouter()
const fileInput = ref(null)
const selectedFile = ref(null)
const uploadStatus = ref('')
const calibration = ref({ total_tokens: '', avg_pr_silicon: '' })

const axiosAdmin = axios.create({
  baseURL: 'http://localhost:8080/api/v1',
  headers: { Authorization: `Bearer ${localStorage.getItem('admin_token')}` }
})

const handleFileUpload = (e) => {
  selectedFile.value = e.target.files[0]
}

const uploadFile = async () => {
  const formData = new FormData()
  formData.append('file', selectedFile.value)
  try {
    await axiosAdmin.post('/admin/upload-efficiency', formData)
    uploadStatus.value = '上传成功!'
    selectedFile.value = null
  } catch (e) {
    uploadStatus.value = '上传失败: ' + (e.response?.data?.error || e.message)
  }
}

const saveCalibration = async (key) => {
  try {
    await axiosAdmin.post('/admin/calibrate', { key, value: calibration.value[key] })
  } catch (e) {
    console.error('Calibration failed', e)
  }
}

const logout = () => {
  localStorage.removeItem('admin_token')
  router.push('/login')
}
</script>

<style scoped>
.admin-layout { display: flex; height: 100vh; background: var(--bg-dark); color: #fff; padding: 20px; gap: 20px; }
.sidebar { width: 240px; padding: 20px; }
.logo { font-size: 20px; font-weight: bold; margin-bottom: 40px; color: var(--accent-cyan); text-align: center; }
.nav-links a { display: block; padding: 12px; color: var(--text-secondary); text-decoration: none; border-radius: 4px; margin-bottom: 10px; }
.nav-links a.active { background: rgba(0, 242, 255, 0.1); color: var(--accent-cyan); }

.content { flex: 1; display: flex; flex-direction: column; gap: 20px; }
.section { padding: 30px; }
.section h3 { margin-bottom: 15px; color: var(--accent-cyan); }
.desc { font-size: 13px; color: var(--text-secondary); margin-bottom: 20px; }

.upload-area { display: flex; align-items: center; gap: 15px; }
.upload-area input { display: none; }
.btn-primary { background: var(--accent-blue); color: #fff; border: none; padding: 10px 20px; border-radius: 4px; cursor: pointer; }
.btn-secondary { background: transparent; border: 1px solid var(--accent-cyan); color: var(--accent-cyan); padding: 10px 20px; border-radius: 4px; cursor: pointer; }

.form-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 20px; }
.input-item label { display: block; font-size: 12px; margin-bottom: 8px; color: var(--text-secondary); }
.input-item input { width: 100%; background: #000; border: 1px solid #333; padding: 10px; color: #fff; outline: none; }
.input-item input:focus { border-color: var(--accent-cyan); }
</style>
