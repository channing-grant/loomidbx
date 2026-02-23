import { defineStore } from "pinia";
import { ref, computed } from "vue";
import * as authService from "@/services/auth.service";

export const useAuthStore = defineStore("auth", () => {
  const user = ref<authService.UserInfo | null>(null);

  const isLoggedIn = computed(() => !!user.value);

  /** 登录：成功后更新 user，失败抛出 ApiError */
  async function login(username: string, password: string): Promise<void> {
    const data = await authService.login(username, password);
    user.value = data.user;
  }

  /** 登出：调用 API 并清除本地 user */
  async function logout(): Promise<void> {
    try {
      await authService.logout();
    } finally {
      user.value = null;
    }
  }

  /** 拉取当前用户（用于刷新后恢复登录态或路由守卫前校验） */
  async function fetchMe(): Promise<void> {
    const u = await authService.me();
    user.value = u;
  }

  return { user, isLoggedIn, login, logout, fetchMe };
});
