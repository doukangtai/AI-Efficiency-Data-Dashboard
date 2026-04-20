<template>
  <div class="login-container">
    <div class="login-box">
      <TechBorder>
        <div class="login-content">
          <h2 class="title">AI看板系统登录</h2>
          <div class="input-group">
            <input v-model="username" placeholder="Username" type="text" />
          </div>
          <div class="input-group">
            <input v-model="password" placeholder="Password" type="password" />
          </div>
          <button @click="handleLogin" :disabled="loading" class="login-btn">
            {{ loading ? 'AUTHENTICATING...' : 'ACCESS GRANTED' }}
          </button>
          <p v-if="error" class="error-msg">{{ error }}</p>
        </div>
      </TechBorder>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { mockLogin } from '../api/mock'
import TechBorder from '../components/TechBorder.vue'

const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

const handleLogin = async () => {
  loading.value = true
  error.value = ''
  
  try {
    const success = await mockLogin(username.value, password.value)
    if (success) {
      localStorage.setItem('isAuthenticated', 'true')
      router.push('/admin')
    } else {
      error.value = 'CREDENTIALS REJECTED'
    }
  } catch (err) {
    error.value = 'SYSTEM ERROR'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-container {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}

.login-box {
  width: 400px;
}

.login-content {
  padding: 40px;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.title {
  color: var(--accent-cyan);
  text-align: center;
  font-family: var(--font-display);
  letter-spacing: 2px;
  margin-bottom: 10px;
}

input {
  width: 100%;
  padding: 12px 16px;
  background: rgba(0, 242, 255, 0.05);
  border: 1px solid rgba(0, 242, 255, 0.2);
  color: #fff;
  font-family: var(--font-main);
  outline: none;
  transition: all 0.3s;
}

input:focus {
  border-color: var(--accent-cyan);
  box-shadow: 0 0 15px rgba(0, 242, 255, 0.2);
  background: rgba(0, 242, 255, 0.1);
}

.login-btn {
  width: 100%;
  padding: 14px;
  background: var(--accent-cyan);
  color: #000;
  border: none;
  font-weight: 800;
  font-family: var(--font-display);
  letter-spacing: 2px;
  cursor: pointer;
  transition: all 0.3s;
}

.login-btn:hover:not(:disabled) {
  filter: brightness(1.2);
  box-shadow: 0 0 20px rgba(0, 242, 255, 0.5);
}

.login-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.error-msg {
  color: #ff4d4d;
  font-size: 14px;
  text-align: center;
  font-family: 'JetBrains Mono', monospace;
}
</style>
