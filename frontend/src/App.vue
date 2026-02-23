<template>
  <component :is="currentLayout">
    <router-view />
  </component>
  <Toast />
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import AppLayout from "@/layouts/AppLayout.vue";
import AuthLayout from "@/layouts/AuthLayout.vue";
import Toast from "primevue/toast";

const route = useRoute();
const currentLayout = computed(() =>
  route.meta.layout === "auth" ? AuthLayout : AppLayout
);
</script>
