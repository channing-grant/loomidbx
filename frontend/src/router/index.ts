import {
  createRouter,
  createWebHistory,
  type RouteLocationNormalized,
} from "vue-router";
import { useAuthStore } from "@/stores/auth.store";

const routes = [
  {
    path: "/login",
    name: "Login",
    component: () => import("@/pages/Login/LoginPage.vue"),
    meta: { layout: "auth", requiresAuth: false },
  },
  { path: "/", redirect: "/environments" },
  {
    path: "/environments",
    name: "Environments",
    component: () =>
      import("@/pages/Environments/EnvironmentListPage.vue"),
    meta: { requiresAuth: true, breadcrumb: "Environments" },
  },
  {
    path: "/connections",
    name: "Connections",
    component: () => import("@/pages/Connections/ConnectionListPage.vue"),
    meta: { requiresAuth: true, breadcrumb: "Connections" },
  },
  {
    path: "/settings",
    name: "Settings",
    component: () => import("@/pages/Settings/SettingsPage.vue"),
    meta: { requiresAuth: true, breadcrumb: "Settings" },
  },
  {
    path: "/schema",
    name: "SchemaBrowser",
    component: () => import("@/pages/schema/SchemaPlaceholderPage.vue"),
    meta: { requiresAuth: true, breadcrumb: "Schema" },
  },
  { path: "/:pathMatch(.*)*", redirect: "/environments" },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

router.beforeEach(async (to: RouteLocationNormalized, _from: RouteLocationNormalized) => {
  const auth = useAuthStore();
  // 受保护路由：先尝试从 Cookie 恢复登录态，再决定是否跳转登录页
  if (to.meta.requiresAuth) {
    if (!auth.isLoggedIn) {
      await auth.fetchMe();
    }
    if (!auth.isLoggedIn) {
      return { name: "Login", query: { redirect: to.fullPath } };
    }
  }
  if (to.name === "Login" && auth.isLoggedIn) {
    return { name: "Environments" };
  }
});

export default router;
