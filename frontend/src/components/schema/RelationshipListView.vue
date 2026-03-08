<template>
  <div class="relationship-list">
    <div class="px-3 py-2 border-b border-gray-100 flex items-center justify-between">
      <span class="text-xs font-medium text-gray-700">关系列表</span>
      <span v-if="loading" class="text-[11px] text-gray-400">加载中...</span>
      <button
        v-else
        type="button"
        class="text-blue-600 hover:underline text-[11px]"
        @click="fetchRelationships"
      >
        刷新
      </button>
    </div>
    <div v-if="error" class="px-3 py-2 text-xs text-red-600 bg-red-50">
      {{ error }}
    </div>
    <div v-else-if="!snapshotId" class="p-4 text-xs text-gray-500">
      请先选择连接并完成一次扫描。
    </div>
    <div v-else-if="relationships.length === 0 && !loading" class="p-4 text-xs text-gray-500">
      未检测到表间关系。可通过外键自动识别，或手动添加关系。
    </div>
    <div v-else class="overflow-y-auto max-h-[320px]">
      <ul class="divide-y divide-gray-100">
        <li
          v-for="rel in relationships"
          :key="rel.id"
          class="px-3 py-2 text-xs hover:bg-slate-50"
          :class="{ 'bg-amber-50': highlightedRelationshipId === rel.id }"
        >
          <div class="flex items-center justify-between gap-2">
            <div class="flex-1 min-w-0">
              <span class="font-medium text-gray-800">
                {{ formatRelationship(rel) }}
              </span>
              <span
                class="ml-1 inline-flex px-1 py-0.5 rounded text-[10px] uppercase"
                :class="rel.source === 'user' ? 'bg-indigo-50 text-indigo-700' : 'bg-slate-100 text-slate-600'"
              >
                {{ rel.source === "user" ? "手动" : "自动" }}
              </span>
            </div>
            <div v-if="rel.source === 'user'" class="shrink-0">
              <button
                type="button"
                class="text-red-600 hover:text-red-800 text-[10px]"
                title="删除关系"
                @click="onDelete(rel)"
              >
                删除
              </button>
            </div>
          </div>
          <div v-if="rel.fromColumns?.length" class="mt-0.5 text-[11px] text-gray-500">
            {{ rel.fromColumns.join(", ") }} → {{ rel.toColumns?.join(", ") ?? "" }}
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import type { Relationship, SchemaApiError } from "@/services/schemaApi";
import { listRelationships } from "@/services/schemaApi";

const props = withDefaults(
  defineProps<{
    snapshotId: string | null;
    connectionId?: string | null;
    highlightedRelationshipId?: string | null;
    /** 表 ID 到表名的映射，用于展示关系时显示表名 */
    tableIdToName?: Record<string, string>;
  }>(),
  { connectionId: null, highlightedRelationshipId: null, tableIdToName: () => ({}) }
);

const emit = defineEmits<{
  delete: [rel: Relationship];
}>();

const relationships = ref<Relationship[]>([]);
const loading = ref(false);
const error = ref<string | null>(null);

function formatRelationship(rel: Relationship): string {
  const from = props.tableIdToName?.[rel.fromTableId] ?? rel.fromTableId;
  const to = props.tableIdToName?.[rel.toTableId] ?? rel.toTableId;
  return `${from} → ${to}`;
}

async function fetchRelationships() {
  if (!props.snapshotId && !props.connectionId) {
    relationships.value = [];
    return;
  }
  loading.value = true;
  error.value = null;
  try {
    const res = await listRelationships({
      snapshotId: props.snapshotId ?? undefined,
      connectionId: props.connectionId ?? undefined,
    });
    relationships.value = res.items ?? [];
  } catch (e: unknown) {
    const err = e as Partial<SchemaApiError>;
    error.value = err.message ?? "加载关系列表失败";
    relationships.value = [];
  } finally {
    loading.value = false;
  }
}

function onDelete(rel: Relationship) {
  emit("delete", rel);
}

onMounted(() => {
  fetchRelationships();
});

watch(
  () => [props.snapshotId, props.connectionId],
  () => {
    fetchRelationships();
  }
);

defineExpose({
  refresh: fetchRelationships,
});
</script>
