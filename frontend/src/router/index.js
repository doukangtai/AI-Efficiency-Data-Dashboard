import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../views/Dashboard.vue'
import Login from '../views/Login.vue'
import AdminPortal from '../views/AdminPortal.vue'

const routes = [
  { path: '/', component: Dashboard },
  { path: '/login', component: Login },
  { 
    path: '/admin', 
    component: AdminPortal,
    beforeEnter: (to, from, next) => {
      const token = localStorage.getItem('admin_token')
      if (!token) next('/login')
      else next()
    }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
