# 导航注册约定

导航配置与路由解耦，集中在 `src/router/nav.ts`。后续新增模块只需在对应分组追加一个 `NavItem`，侧边栏自动渲染。

## nav.ts 完整结构

```
// src/router/nav.ts
export interface NavItem {
  label: string
  to:    string
  icon:  string       // PrimeIcons class，如 'pi pi-server'
  badge?: string      // 可选角标（如 'New'）
}

export interface NavGroup {
  label: string
  items: NavItem[]
}

export const navGroups: NavGroup[] = [

  // ── 当前阶段已实现 ─────────────────────
  {
    label: 'Infrastructure',
    items: [
      { label: 'Environments', to: '/environments', icon: 'pi pi-th-large'  },
      { label: 'Connections',  to: '/connections',  icon: 'pi pi-server'    },
    ]
  },

  // ── 后续阶段预留（visible: false 可隐藏）──
  {
    label: 'Data Studio',
    items: [
      { label: 'Schema',     to: '/schema',     icon: 'pi pi-sitemap'  },
      { label: 'Generation', to: '/generation', icon: 'pi pi-bolt'     },
      { label: 'Templates',  to: '/templates',  icon: 'pi pi-copy'     },
    ]
  },
  {
    label: 'Operations',
    items: [
      { label: 'Tasks',   to: '/tasks',   icon: 'pi pi-play-circle' },
      { label: 'Audit',   to: '/audit',   icon: 'pi pi-list-check'  },
    ]
  },
  {
    label: 'Administration',
    items: [
      { label: 'Users',    to: '/users',    icon: 'pi pi-users'   },
      { label: 'Settings', to: '/settings', icon: 'pi pi-cog'     },
    ]
  },
]
```

### 🔑 后续阶段扩展方式

新增 Schema 扫描页面时，仅需：

① 在 `nav.ts` 的 Data Studio 分组中将 Schema 项的 `visible` 改为 `true`（或直接解注释）

② 在 `router/index.ts` 中解注释对应路由

③ 创建 `pages/Schema/SchemaPage.vue`

**不需要修改任何布局或 Shell 代码。**