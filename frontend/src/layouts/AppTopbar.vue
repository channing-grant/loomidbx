<template>
  <header class="h-11 shrink-0 border-b border-gray-200 bg-white flex items-center justify-between px-4">
    <span class="text-gray-700 font-medium">{{ breadcrumb }}</span>
    <button
      type="button"
      class="text-sm text-gray-600 hover:text-gray-900"
      @click="onLogout"
    >
      登出
    </button>
  </header>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useAuthStore } from "@/stores/auth.store";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();

const breadcrumb = computed(
  () => (route.meta.breadcrumb as string) ?? "LoomiDBX"
);

async function onLogout() {
  await auth.logout();
  await router.push({ name: "Login" });
}
</script>
