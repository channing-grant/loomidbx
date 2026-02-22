# 路由约定

所有路由集中声明于 `src/router/index.ts`。通过 `meta.requiresAuth` 驱动全局守卫；通过 `meta.layout` 驱动布局切换。

## 路由表完整结构（含后续占位）

```
const routes: RouteRecordRaw[] = [

  // ── 认证域（无 Shell）──────────────────────
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/pages/Login/LoginPage.vue'),
    meta: { layout: 'auth', requiresAuth: false }
  },

  // ── 应用域（含 Shell）──────────────────────
  {
    path: '/',
    redirect: '/environments'
  },
  {
    path: '/environments',
    name: 'Environments',
    component: () => import('@/pages/Environments/EnvironmentListPage.vue'),
    meta: { requiresAuth: true, breadcrumb: 'Environments' }
  },
  {
    path: '/connections',
    name: 'Connections',
    component: () => import('@/pages/Connections/ConnectionListPage.vue'),
    meta: { requiresAuth: true, breadcrumb: 'Connections' }
  },

  // ── 后续阶段预留（实现时解注释）────────────
  // { path: '/schema',     name: 'Schema',     … }
  // { path: '/generation', name: 'Generation', … }
  // { path: '/templates',  name: 'Templates',  … }
  // { path: '/tasks',      name: 'Tasks',      … }
  // { path: '/audit',      name: 'Audit',      … }
  // { path: '/users',      name: 'Users',      … }
  // { path: '/settings',   name: 'Settings',   … }

  // ── 兜底 ──────────────────────────────────
  { path: '/:pathMatch(.*)*', redirect: '/environments' }
]
```

## 路由守卫

```
router.beforeEach((to, _from, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
  } else if (to.name === 'Login' && auth.isLoggedIn) {
    next({ name: 'Environments' })     // 已登录不允许回登录页
  } else {
    next()
  }
})
```

## meta 字段说明

RouteMetaFields

| 字段           | 类型                 | 说明                                            |
| :------------- | :------------------- | :---------------------------------------------- |
| `layout`       | `'auth' | undefined` | undefined = 使用 AppLayout；'auth' = AuthLayout |
| `requiresAuth` | `boolean`            | 是否要求登录态，守卫据此跳转                    |
| `breadcrumb`   | `string`             | 顶栏面包屑文案，Topbar 从 route.meta 读取       |
| `permission`   | `string?`            | 可选，后续角色权限扩展用（Admin only 页面）     |