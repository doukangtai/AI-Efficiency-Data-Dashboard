export const mockDashboardData = {
  token_ranking: [
    { id: 1, user_name: '张伟', daily_usage: 850000, avatar_url: 'https://i.pravatar.cc/150?u=1' },
    { id: 2, user_name: '李娜', daily_usage: 720000, avatar_url: 'https://i.pravatar.cc/150?u=2' },
    { id: 3, user_name: '王强', daily_usage: 680000, avatar_url: 'https://i.pravatar.cc/150?u=3' },
    { id: 4, user_name: '刘洋', daily_usage: 550000, avatar_url: 'https://i.pravatar.cc/150?u=4' },
    { id: 5, user_name: '陈静', daily_usage: 490000, avatar_url: 'https://i.pravatar.cc/150?u=5' },
    { id: 6, user_name: '杨波', daily_usage: 420000, avatar_url: 'https://i.pravatar.cc/150?u=6' },
    { id: 7, user_name: '赵敏', daily_usage: 380000, avatar_url: 'https://i.pravatar.cc/150?u=7' },
    { id: 8, user_name: '黄磊', daily_usage: 310000, avatar_url: 'https://i.pravatar.cc/150?u=8' },
    { id: 9, user_name: '周飞', daily_usage: 280000, avatar_url: 'https://i.pravatar.cc/150?u=9' },
    { id: 10, user_name: '徐峥', daily_usage: 250000, avatar_url: 'https://i.pravatar.cc/150?u=10' }
  ],
  pr_silicon: {
    ai_lines: 4500,
    human_lines: 7500
  },
  deployments: [
    { timestamp: '2024-04-20T10:00:00Z', duration_sec: 45, user_name: '张伟' },
    { timestamp: '2024-04-20T11:30:00Z', duration_sec: 32, user_name: '李娜' },
    { timestamp: '2024-04-20T13:15:00Z', duration_sec: 58, user_name: '王强' },
    { timestamp: '2024-04-20T14:45:00Z', duration_sec: 25, user_name: '刘洋' },
    { timestamp: '2024-04-20T16:00:00Z', duration_sec: 40, user_name: '陈静' }
  ],
  team_usage: [
    { team_name: 'AI 平台组', ai_user_count: 15, non_ai_user_count: 3 },
    { team_name: '基础架构部', ai_user_count: 12, non_ai_user_count: 8 },
    { team_name: '业务开发 A', ai_user_count: 25, non_ai_user_count: 10 },
    { team_name: '业务开发 B', ai_user_count: 18, non_ai_user_count: 12 },
    { team_name: '搜索与推荐', ai_user_count: 20, non_ai_user_count: 5 }
  ],
  projects: [
    { project_name: '智能助手 2.0', phase: '需求', ai_days: 2, trad_days: 5 },
    { project_name: '智能助手 2.0', phase: '设计', ai_days: 3, trad_days: 8 },
    { project_name: '智能助手 2.0', phase: '编码', ai_days: 10, trad_days: 25 },
    { project_name: '智能助手 2.0', phase: '测试', ai_days: 5, trad_days: 12 },
    { project_name: '智能助手 2.0', phase: '端到端', ai_days: 4, trad_days: 10 },
    { project_name: '核心支付系统', phase: '需求', ai_days: 3, trad_days: 6 },
    { project_name: '核心支付系统', phase: '设计', ai_days: 4, trad_days: 10 },
    { project_name: '核心支付系统', phase: '编码', ai_days: 15, trad_days: 35 },
    { project_name: '核心支付系统', phase: '测试', ai_days: 8, trad_days: 20 },
    { project_name: '核心支付系统', phase: '端到端', ai_days: 6, trad_days: 15 }
  ]
}

export const mockLogin = async (username, password) => {
  return new Promise((resolve, reject) => {
    setTimeout(() => {
      if (username === 'admin' && password === 'admin') {
        resolve({ token: 'mock-jwt-token-for-admin' })
      } else {
        reject(new Error('用户名或密码错误 (Mock Mode: Use admin/admin)'))
      }
    }, 500)
  })
}
