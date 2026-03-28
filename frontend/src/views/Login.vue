<template>
  <div class="login-container">
    <div class="glass-card login-box">
      <h2 class="title">后台管理登录</h2>
      <div class="form-group">
        <label>用户名</label>
        <input v-model="username" type="text" placeholder="Admin username" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input v-model="password" type="password" placeholder="••••••••" />
      </div>
      <div v-if="error" class="error-msg">{{ error }}</div>
      <button @click="handleLogin" :disabled="loading" class="btn-login">
        {{ loading ? '登陆中...' : '进入系统' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'

const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

const handleLogin = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await axios.post('http://localhost:8080/api/v1/login', {
      username: username.value,
      password: password.value
    })
    localStorage.setItem('admin_token', res.data.token)
    router.push('/admin')
  } catch (e) {
    error.value = '登陆失败: ' + (e.response?.data?.error || '服务器连接异常')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-container { height: 100vh; display: flex; align-items: center; justify-content: center; background: radial-gradient(circle, #0a162d, #060b19); }
.login-box { width: 400px; padding: 40px; }
.title { text-align: center; margin-bottom: 30px; letter-spacing: 2px; }
.form-group { margin-bottom: 20px; }
.form-group label { display: block; margin-bottom: 8px; font-size: 13px; color: var(--accent-cyan); }
.form-group input { width: 100%; padding: 12px; background: rgba(0,0,0,0.3); border: 1px solid var(--border-glass); border-radius: 4px; color: #fff; outline: none; }
.form-group input:focus { border-color: var(--accent-cyan); box-shadow: var(--glow-cyan); }
.error-msg { color: #ff4d4f; font-size: 12px; margin-bottom: 15px; }
.btn-login { width: 100%; padding: 14px; background: var(--accent-blue); border: none; border-radius: 4px; color: #fff; cursor: pointer; font-weight: bold; transition: opacity 0.3s; }
.btn-login:hover { opacity: 0.8; }
.btn-login:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
