# 状态管理约定

Pinia stores 只负责服务端状态的本地映射，不含 UI 状态（loading/dialog open 等）。UI 状态用 `ref()` 在组件/composable 内管理。

## Store 职责边界

### Pinia Store 负责

从 API 获取的数据列表、当前选中项、分页信息。支持跨页面/组件共享的服务端状态。

```
// stores/environments.ts
const useEnvironmentsStore = defineStore('environments', () => {
  const list = ref<Environment[]>([])
  const fetch = async () => { /* ... */ }
  const create = async (dto) => { /* ... */ }
  const update = async (id, dto) => { /* ... */ }
  const remove = async (id) => { /* ... */ }
  return { list, fetch, create, update, remove }
})
```

### 组件/Composable 负责

Dialog 的 open/close、表单 loading、当前编辑行等 UI 状态，不放入 store。

```
// composables/useEnvironments.ts
export function useEnvironments() {
  const store = useEnvironmentsStore()
  const dialogOpen  = ref(false)
  const editTarget  = ref<Environment | null>(null)
  const submitting  = ref(false)

  const openCreate = () => {
    editTarget.value = null
    dialogOpen.value = true
  }
  const openEdit = (env: Environment) => {
    editTarget.value = env
    dialogOpen.value = true
  }
  return { ...store, dialogOpen, editTarget, submitting, openCreate, openEdit }
}
```

## auth store 结构

```
// stores/auth.ts
const useAuthStore = defineStore('auth', () => {
  const user       = ref<User | null>(null)
  const token      = ref<string | null>(localStorage.getItem('token'))
  const isLoggedIn = computed(() => !!token.value)

  const login  = async (credentials) => { /* POST /api/v1/auth/login */ }
  const logout = async () => { /* POST /api/v1/auth/logout; clear token */ }

  return { user, token, isLoggedIn, login, logout }
}, { persist: true })
```

## HTTP 层约定

```
// services/http.ts — axios 实例
const http = axios.create({ baseURL: import.meta.env.VITE_API_BASE_URL })

// Request 拦截：自动注入 Authorization 头
http.interceptors.request.use(cfg => {
  const { token } = useAuthStore()
  if (token.value) cfg.headers.Authorization = `Bearer ${token.value}`
  return cfg
})

// Response 拦截：统一错误处理
http.interceptors.response.use(
  res => res.data,           // 直接解包 data
  err => {
    const { code, message } = err.response?.data ?? {}
    // 401 → 清除 token 跳转登录
    if (err.response?.status === 401) { useAuthStore().logout() }
    return Promise.reject({ code, message })
  }
)
```

## env 配置约定

```
# .env.development
VITE_API_BASE_URL=http://localhost:8080/api/v1

# .env.production（嵌入 Go 时同源，留空或 /api/v1）
VITE_API_BASE_URL=/api/v1
```