# 组件约定

基于 PrimeVue 4 的组件选型与使用规范。原则：优先使用 PrimeVue 组件，通用交互逻辑封装为复用组件。

## 各页面组件选型

登录页 · LoginPage.vue

| 用途     | PrimeVue 组件                | 注意                |
| :------- | :--------------------------- | :------------------ |
| 表单容器 | `Card`                       | width: 360px，居中  |
| 用户名   | `InputText`                  | fluid，带 label     |
| 密码     | `Password` :feedback="false" | 隐藏强度计          |
| 提交     | `Button` type="submit"       | fluid，loading 状态 |
| 表单校验 | vee-validate + zod           | 字段级实时提示      |
| 错误提示 | `Message` severity="error"   | API 错误码映射      |

列表页通用模式 · EnvironmentListPage / ConnectionListPage

| 用途      | PrimeVue 组件             | 注意                          |
| :-------- | :------------------------ | :---------------------------- |
| 数据列表  | `DataTable` + `Column`    | paginator, rows=20            |
| 新建/编辑 | `Button` → 弹出 Dialog    | 统一放页面右上角              |
| 搜索过滤  | `IconField` + `InputText` | filter by name，本地过滤      |
| 状态展示  | `Tag`                     | severity: success/warn/danger |
| 行操作    | `Button` text+rounded     | Edit / Delete / Test 三个按钮 |
| 删除确认  | `ConfirmDialog` 全局      | 封装成 ConfirmDeleteDialog    |
| 全局通知  | `Toast` 全局唯一          | 放在 AppLayout 挂载           |

表单弹窗通用模式 · *FormDialog.vue

| 用途     | PrimeVue 组件                  | 注意                       |
| :------- | :----------------------------- | :------------------------- |
| 弹窗容器 | `Dialog`                       | modal=true, closable       |
| 文本字段 | `InputText` + `FloatLabel`     | 统一使用 FloatLabel 风格   |
| 下拉选择 | `Select` (原 Dropdown)         | DB类型、环境等             |
| 数字端口 | `InputNumber`                  | min=1 max=65535            |
| 密码字段 | `Password` :feedback="false"   | 连接密码                   |
| 底部操作 | footer slot: Cancel + Save     | Save 带 loading            |
| 连接测试 | `Button` outlined → `Tag` 反馈 | 仅 Connection 表单有此按钮 |

## 连接测试 UX 约定

```
// ConnectionFormDialog 内：测试连接状态机
type TestStatus = 'idle' | 'testing' | 'success' | 'failed'

// UI 状态映射：
// idle    → Button "Test Connection" (outlined)
// testing → Button loading + disabled
// success → Tag severity="success" "Connected"  + 可保存
// failed  → Tag severity="danger"  "Failed"
//           + Message 展示 error.code + error.message

// 重要：修改任意连接字段后，testStatus 重置为 'idle'
watch(formValues, () => { testStatus.value = 'idle' })
```

## 全局 Toast 使用约定

```
// AppLayout.vue 挂载唯一 Toast
<Toast position="top-right" />

// 各页面通过 composable 调用（不直接 inject useToast）
// services/toast.ts 封装：
export const toast = {
  success: (msg: string) => { /* ... */ },
  error:   (code: string, msg: string) => { /* 显示 code + msg */ },
  warn:    (msg: string) => { /* ... */ },
}
```