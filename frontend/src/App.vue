<template>
  <main>
    <h1>LoomiDBX</h1>
    <p>Stage 1 frontend skeleton is running.</p>
    <p v-if="healthStatus === 'loading'">后端健康检查：检查中…</p>
    <p v-else-if="healthStatus === 'ok'">后端健康检查：就绪</p>
    <p v-else-if="healthStatus === 'error'">后端健康检查：不可用</p>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { getHealth } from "./services/health";

const healthStatus = ref<"loading" | "ok" | "error">("loading");
// @ts-ignore
const baseURL = import.meta.env.VITE_API_BASE_URL ?? "";

onMounted(async () => {
  try {
    const result = await getHealth(baseURL);
    healthStatus.value = result.status === "ok" ? "ok" : "error";
  } catch {
    healthStatus.value = "error";
  }
});
</script>
