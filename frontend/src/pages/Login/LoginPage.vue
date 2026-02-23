<template>
  <div class="auth-placeholder flex flex-col items-center justify-center min-h-[320px] w-full max-w-md mx-auto p-6">
    <h1 class="text-xl font-semibold text-gray-800 mb-6">管理员登录</h1>
    <form @submit.prevent="onSubmit" class="w-full space-y-4">
      <div class="flex flex-col gap-2">
        <label for="username" class="text-sm font-medium text-gray-700">账号</label>
        <input
          id="username"
          v-model="username"
          type="text"
          autocomplete="username"
          class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
          placeholder="用户名"
          required
        />
      </div>
      <div class="flex flex-col gap-2">
        <label for="password" class="text-sm font-medium text-gray-700">密码</label>
        <input
          id="password"
          v-model="password"
          type="password"
          autocomplete="current-password"
          class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
          placeholder="密码"
          required
        />
      </div>
      <div v-if="errorMessage" class="text-sm text-red-600 bg-red-50 px-3 py-2 rounded">
        {{ errorMessage }}
      </div>
      <button
        type="submit"
        :disabled="loading"
        class="w-full py-2 px-4 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {{ loading ? "登录中…" : "登录" }}
      </button>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useAuthStore } from "@/stores/auth.store";
import type { ApiError } from "@/services/auth.service";

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();

const username = ref("");
const password = ref("");
const loading = ref(false);
const errorMessage = ref("");

async function onSubmit() {
  errorMessage.value = "";
  loading.value = true;
  try {
    await auth.login(username.value, password.value);
    const redirect = (route.query.redirect as string) || "/environments";
    await router.push(redirect);
  } catch (e) {
    const err = e as ApiError;
    errorMessage.value = err.message ?? "登录失败，请检查账号与密码";
    if (err.code === "AUTH_RATE_LIMIT_EXCEEDED") {
      errorMessage.value = "尝试次数过多，请稍后再试";
    }
  } finally {
    loading.value = false;
  }
}
</script>
