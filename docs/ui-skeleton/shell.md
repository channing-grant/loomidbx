# Shell 结构

两个布局组件，通过 Vue Router 的 `meta.layout` 字段切换。`App.vue` 只做动态布局分发。

## App.vue — 布局分发器

```
// src/App.vue
<template>
  <component :is="currentLayout">
    <router-view />
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout  from '@/layouts/AppLayout.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'

const route = useRoute()
const currentLayout = computed(() =>
  route.meta.layout === 'auth' ? AuthLayout : AppLayout
)
</script>
```

## AppLayout.vue — 主壳结构

```
<template>
  <div class="flex h-screen bg-surface-ground overflow-hidden">

    <!-- 侧边导航 -->
    <AppSidebar class="w-56 shrink-0" />

    <!-- 右侧容器 -->
    <div class="flex flex-col flex-1 min-w-0 overflow-hidden">

      <!-- 顶栏：面包屑 + 用户头像 -->
      <AppTopbar class="h-11 shrink-0" />

      <!-- 主内容 -->
      <main class="flex-1 overflow-y-auto p-5">
        <router-view />
      </main>

    </div>
  </div>
</template>
```

侧边栏宽度固定为 `w-56 (224px)`，响应式折叠为可选增强，不在当前阶段强制。

## AppSidebar.vue — 侧边栏实现要点

```
// 消费 nav.ts 导航注册表，动态渲染导航项
import { navGroups } from '@/router/nav'

// PrimeVue: 不使用 PanelMenu（折叠逻辑太重）
// 改用原生 div + RouterLink，更易控制激活样式
<RouterLink
  v-for="item in group.items"
  :to="item.to"
  class="nav-item"
  active-class="nav-item--active"
>
  <i :class="item.icon" />
  <span>{{ item.label }}</span>
</RouterLink>
```

## AuthLayout.vue — 登录壳

```
// 极简：居中展示 slot 内容，不含导航
<template>
  <div class="min-h-screen flex items-center justify-center bg-surface-ground">
    <slot />
  </div>
</template>
```