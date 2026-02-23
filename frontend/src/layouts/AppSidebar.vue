<template>
  <aside class="w-56 shrink-0 border-r border-gray-200 bg-white">
    <nav class="p-3 flex flex-col gap-1">
      <template v-for="group in navGroups" :key="group.label">
        <div class="text-gray-500 text-xs font-medium px-2 py-1">
          {{ group.label }}
        </div>
        <RouterLink
          v-for="item in group.items"
          :key="item.to"
          :to="item.to"
          class="nav-item flex items-center gap-2 px-3 py-2 rounded-md text-gray-700 hover:bg-gray-100"
          active-class="nav-item--active bg-blue-50 text-blue-700"
        >
          <i :class="item.icon" class="pi" />
          <span>{{ item.label }}</span>
        </RouterLink>
      </template>
    </nav>
  </aside>
</template>

<script setup lang="ts">
import { navGroups } from "@/router/nav";
</script>
