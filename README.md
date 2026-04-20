# AI Native 研发效能实时看板 (AI Efficiency Dashboard)

![Cyberpunk Dashboard Preview](docs/screenshots/dashboard_v1.png)

这是一个专为 AI Native 研发团队设计的数字化指挥中心。通过赛博朋克（Cyber-V）极简科技风视觉设计，实时监控研发效率、AI 代码产出占比、团队 Token 使用排行等核心指标。

## 核心特性

- **赛博朋克视觉设计**：基于 Midnight Cyber 主题，支持霓虹发光（Neon Glow）和响应式流式布局。
- **全方位指标监控**：
    - **基础设施分析**：监控部署时长与稳定度。
    - **PR 硅含量占比**：实时计算 AI 生成代码与人工编写代码的比例。
    - **全员 AI 使用排行**：多维排行，支持动态头像。
    - **项目提效深度穿透**：对比 AI 辅助与传统模式的研发周期。
    - **团队 AI 使用比例**：穿透各业务线 AI 活跃度。
- **极致自适应**：
    - 完美适配 1080P、2K 和 4K 分辨率。
    - 采用 ResizeObserver 实现零延迟图表重绘。
    - 布局按百分比高度/宽度自适应（Strictly Percentage Layout）。

## 技术栈

- **后端**: Go (Gin), PostgreSQL (GORM)
- **前端**: Vue 3 (Composition API), Vite, ECharts 5
- **样式**: Vanilla CSS (Cyber-V Design System)

## 快速开始

### 1. 后端启动 (Backend)
```bash
# 进入目录
cd backend
# 安装依赖
go mod tidy
# 配置数据库 (修改 config/config.yaml)
# 启动服务
go run main.go
```

### 2. 前端启动 (Frontend)
```bash
# 进入目录
cd frontend
# 安装依赖
npm install
# 开发环境启动
npm run dev
```

## 预览

| 4K 分辨率 (专业大屏) | 1080P 分辨率 (笔记本) |
| :--- | :--- |
| ![4K Preview](docs/screenshots/dashboard_v1.png) | ![1080P Preview](docs/screenshots/dashboard_v1.png) |

---

Developed with ❤️ by Antigravity
