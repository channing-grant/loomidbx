## LoomiDBX 页面框架约定

本文档是前端框架的全局约定，覆盖 Shell 结构、路由、导航注册、组件选型与状态管理。

## 🏗 设计目标

当前阶段：登录页、主壳、环境/连接 CRUD、测试连接。

后续阶段无需改壳，只需向路由与导航配置注册新模块（Schema、Generation、Tasks…）。

## 🔑 核心决策

**两层布局：**登录页完全独立于 Shell；其余页面均渲染于主 Shell 的 `<router-view>` 内。

**声明式导航：**导航配置集中在 `src/router/nav.ts`，后续加模块只改此文件。

## 📦 技术栈确认

Vite + Vue 3 + TypeScript
PrimeVue 4 (Unstyled / Aura 主题)
TailwindCSS v4
Pinia + Vue Router 4
Axios（封装于 services/）

### 文件结构索引

```
frontend/src/
├── layouts/
│   ├── AuthLayout.vue        # 登录页专用壳（无侧边栏）
│   └── AppLayout.vue         # 主壳：Sidebar + Topbar + <router-view>
├── router/
│   ├── index.ts              # createRouter，守卫
│   └── nav.ts                # ★ 导航注册表（NavItem[]）
├── pages/
│   ├── Login/
│   │   └── LoginPage.vue
│   ├── Environments/
│   │   ├── EnvironmentListPage.vue
│   │   └── EnvironmentFormDialog.vue
│   ├── Connections/
│   │   ├── ConnectionListPage.vue
│   │   └── ConnectionFormDialog.vue
│   └── # 后续阶段在此追加：Schema/ Generation/ Tasks/ …
├── components/             # 全局复用组件
│   ├── AppSidebar.vue
│   ├── AppTopbar.vue
│   ├── StatusBadge.vue
│   └── ConfirmDeleteDialog.vue
├── stores/
│   ├── auth.ts
│   ├── environments.ts
│   └── connections.ts
├── services/               # axios 封装，每模块一个文件
│   ├── http.ts               # axios 实例 + 拦截器
│   ├── auth.service.ts
│   ├── environments.service.ts
│   └── connections.service.ts
└── composables/            # 业务逻辑 hooks
    ├── useEnvironments.ts
    └── useConnections.ts
```

## 文档引用：
1. Shell 结构：`docs/ui-skeleton/shell.md`
2. 路由约定：`docs/ui-skeleton/router.md`
3. 导航注册约定：`docs/ui-skeleton/navigator.md`
4. 组件约定：`docs/ui-skeleton/components.md`
5. 状态管理约定：`docs/ui-skeleton/status_manage.md`

如果需要参考页面原型，请参照：`docs/ui-skeleton/loomidbx-visual-mockup.html`