import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './assets/theme.css'

// Add Google Fonts
const link = document.createElement('link')
link.rel = 'stylesheet'
link.href = 'https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&family=Outfit:wght@500;700&display=swap'
document.head.appendChild(link)

const app = createApp(App)
app.use(router)
app.mount('#app')
