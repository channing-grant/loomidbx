/// <reference types="vite/client" />

declare module "*.vue" {
  import type { DefineComponent } from "vue";
  const component: DefineComponent<object, object, unknown>;
  export default component;
}

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}

// 路由 meta 与 docs/ui-skeleton/router.md 约定一致
declare module "vue-router" {
  interface RouteMeta {
    layout?: "auth";
    requiresAuth?: boolean;
    breadcrumb?: string;
  }
}
