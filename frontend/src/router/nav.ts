/**
 * 导航注册表，与路由解耦。侧边栏根据 navGroups 渲染。
 * 参见 docs/ui-skeleton/navigator.md
 */
export interface NavItem {
  label: string;
  to: string;
  icon: string;
  badge?: string;
}

export interface NavGroup {
  label: string;
  items: NavItem[];
}

export const navGroups: NavGroup[] = [
  {
    label: "Infrastructure",
    items: [
      { label: "Environments", to: "/environments", icon: "pi pi-th-large" },
      { label: "Connections", to: "/connections", icon: "pi pi-server" },
    ],
  },
  {
    label: "System",
    items: [
      { label: "Settings", to: "/settings", icon: "pi pi-cog" },
      { label: "Schema", to: "/schema", icon: "pi pi-sitemap" },
    ],
  },
];
