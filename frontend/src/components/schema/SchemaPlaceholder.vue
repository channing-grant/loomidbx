<template>
  <div class="schema-browser flex flex-col md:flex-row gap-4">
    <div class="w-full md:w-1/3 border border-gray-200 rounded-lg bg-white shrink-0">
      <div class="px-3 py-2 border-b border-gray-100 flex items-center justify-between">
        <span class="text-xs font-medium text-gray-700">表列表</span>
        <span v-if="tablesLoading" class="text-[11px] text-gray-400">加载中...</span>
      </div>
      <div class="p-3 border-b border-gray-100">
        <input
          v-model="search"
          type="text"
          class="w-full border border-gray-300 rounded px-2 py-1.5 text-xs"
          placeholder="按表名搜索..."
          @keyup.enter="fetchTables"
        />
        <div class="mt-1 flex justify-between items-center text-[11px] text-gray-500">
          <span>共 {{ total }} 张表</span>
          <button
            type="button"
            class="text-blue-600 hover:underline disabled:text-gray-300"
            :disabled="tablesLoading"
            @click="fetchTables"
          >
            刷新
          </button>
        </div>
      </div>
      <div
        v-if="permissionLimited"
        class="mx-3 mt-2 mb-1 rounded bg-amber-50 border border-amber-100 px-2 py-1.5 text-[11px] text-amber-800"
      >
        部分对象因权限未列出，仅展示当前用户可访问的表。
      </div>
      <div class="overflow-y-auto max-h-[360px]">
        <ul v-if="tables.length > 0" class="divide-y divide-gray-100">
          <li
            v-for="table in tables"
            :key="table.id"
            class="px-3 py-2 cursor-pointer text-xs hover:bg-slate-50 flex items-center justify-between"
            :class="table.id === selectedTableId ? 'bg-slate-100' : ''"
            @click="selectTable(table.id)"
          >
            <div class="flex flex-col">
              <span class="font-medium text-gray-800">
                {{ table.tableName }}
              </span>
              <span v-if="table.comment" class="text-[11px] text-gray-500">
                {{ table.comment }}
              </span>
            </div>
            <span v-if="typeof table.rowEstimate === 'number'" class="text-[11px] text-gray-400 ml-2">
              {{ formatRowEstimate(table.rowEstimate) }}
            </span>
          </li>
        </ul>
        <div v-else class="px-3 py-4 text-xs text-gray-500">
          该快照下尚无可见表，或尚未完成一次成功扫描。
        </div>
      </div>
    </div>

    <div class="w-full md:flex-1 border border-gray-200 rounded-lg bg-white min-w-0 flex flex-col">
      <div class="flex border-b border-gray-100">
        <button
          v-for="tab in detailTabs"
          :key="tab.id"
          type="button"
          class="px-3 py-2 text-xs font-medium transition-colors"
          :class="activeDetailTab === tab.id
            ? 'text-blue-600 border-b-2 border-blue-600 bg-blue-50/50'
            : 'text-gray-600 hover:text-gray-800 hover:bg-gray-50'"
          @click="activeDetailTab = tab.id"
        >
          {{ tab.label }}
        </button>
      </div>
      <div v-show="activeDetailTab === 'table'" class="flex-1 overflow-auto">
        <div v-if="!selectedTable" class="p-4 text-sm text-gray-500">
          从左侧选择一张表后，这里将展示该表的列结构与约束信息。
        </div>
        <div v-else class="p-3 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="text-sm font-semibold text-gray-800">
              {{ selectedTable.tableName }}
            </div>
            <div class="text-xs text-gray-500 space-x-1">
              <template v-if="selectedTable.comment">
                <span>描述: {{ selectedTable.comment }}</span>
                <span> | </span>
              </template>
              <span>{{ formatRowEstimate(selectedTable.rowEstimate) }}</span>
            </div>
          </div>
        </div>

        <div>
          <h4 class="text-xs font-medium text-gray-700 mb-2">列</h4>
          <div class="border border-gray-200 rounded">
            <table class="min-w-full text-xs">
              <thead class="bg-slate-50 text-[11px] text-gray-500">
                <tr>
                  <th class="px-2 py-1 text-left font-medium">列名</th>
                  <th class="px-2 py-1 text-left font-medium">类型</th>
                  <th class="px-2 py-1 text-left font-medium">约束</th>
                  <th class="px-2 py-1 text-left font-medium">默认值</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="col in selectedTable.columns"
                  :key="col.id"
                  class="border-t border-gray-100 hover:bg-slate-50"
                >
                  <td class="px-2 py-1 align-top">
                    <div class="font-medium text-gray-800">
                      {{ col.columnName }}
                    </div>
                  </td>
                  <td class="px-2 py-1 align-top">
                    <div class="text-gray-800">
                      {{ col.dataType }}
                    </div>
                    <div class="text-[11px] text-gray-500">
                      {{ col.nativeType }}
                    </div>
                  </td>
                  <td class="px-2 py-1 align-top">
                    <div class="flex flex-wrap gap-1">
                      <span
                        v-if="col.isPrimaryKey"
                        class="inline-flex items-center px-1.5 py-0.5 rounded-full bg-emerald-50 text-emerald-700 text-[10px] font-medium"
                      >
                        PK
                      </span>
                      <span
                        v-if="col.isUnique"
                        class="inline-flex items-center px-1.5 py-0.5 rounded-full bg-sky-50 text-sky-700 text-[10px] font-medium"
                      >
                        Unique
                      </span>
                      <span
                        v-if="!col.isNullable"
                        class="inline-flex items-center px-1.5 py-0.5 rounded-full bg-amber-50 text-amber-700 text-[10px] font-medium"
                      >
                        Not Null
                      </span>
                      <span
                        v-if="col.isAutoIncrement"
                        class="inline-flex items-center px-1.5 py-0.5 rounded-full bg-indigo-50 text-indigo-700 text-[10px] font-medium"
                      >
                        Auto Inc
                      </span>
                    </div>
                  </td>
                  <td class="px-2 py-1 align-top">
                    <span class="text-[11px] text-gray-700">
                      {{ col.defaultValue ?? "—" }}
                    </span>
                  </td>
                </tr>
                <tr v-if="selectedTable.columns.length === 0">
                  <td colspan="4" class="px-2 py-2 text-center text-xs text-gray-500">
                    当前表没有可见列。
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div>
          <h4 class="text-xs font-medium text-gray-700 mb-2">关系</h4>
          <div v-if="selectedTable.relationships.length === 0" class="text-xs text-gray-500">
            未检测到与其他表的关系。
          </div>
          <ul v-else class="space-y-1 text-xs text-gray-700">
            <li
              v-for="rel in selectedTable.relationships"
              :key="rel.id"
              class="flex items-center justify-between gap-2"
            >
              <span class="min-w-0">
                <span class="font-medium">
                  {{ rel.fromTableId === selectedTable.id ? "本表" : (tableIdToName[rel.fromTableId] ?? rel.fromTableId) }}
                </span>
                <span class="text-gray-500">
                  &nbsp;⇨&nbsp;
                </span>
                <span class="font-medium">
                  {{ rel.toTableId === selectedTable.id ? "本表" : (tableIdToName[rel.toTableId] ?? rel.toTableId) }}
                </span>
                <span v-if="rel.fromColumns?.length" class="text-[11px] text-gray-500 ml-1">
                  ({{ rel.fromColumns.join(", ") }} → {{ rel.toColumns?.join(", ") ?? "" }})
                </span>
              </span>
              <span class="shrink-0 text-[11px] uppercase text-gray-500">
                {{ rel.source === "user" ? "手动" : "自动" }}
              </span>
            </li>
          </ul>
        </div>
        </div>
      </div>
      <div v-show="activeDetailTab === 'relationships'" class="flex-1 overflow-auto min-h-[280px]">
        <RelationshipListView
          ref="relationshipListRef"
          :snapshot-id="snapshotId"
          :connection-id="connectionId"
          :highlighted-relationship-id="highlightedRelationshipId"
          :table-id-to-name="tableIdToName"
          @delete="onRelationshipDelete"
        />
      </div>
      <div v-show="activeDetailTab === 'er'" class="flex-1 overflow-auto min-h-[280px]">
        <ErGraphView
          ref="erGraphRef"
          :snapshot-id="snapshotId"
          :connection-id="connectionId"
          :highlighted-table-id="selectedTableId"
          :highlighted-relationship-id="highlightedRelationshipId"
          @node-click="onErNodeClick"
          @edge-click="onErEdgeClick"
        />
      </div>
      <div v-show="activeDetailTab === 'generator'" class="flex-1 overflow-auto p-4">
        <div class="text-sm text-gray-500">
          生成器配置区域（占位，后续实现）。
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useToast } from "primevue/usetoast";
import ErGraphView from "@/components/schema/ErGraphView.vue";
import RelationshipListView from "@/components/schema/RelationshipListView.vue";
import type {
  ListTablesInSnapshotResponse,
  Relationship,
  TableDetail,
  TableSummary,
  SchemaApiError,
} from "@/services/schemaApi";
import {
  deleteRelationship,
  getTableDetail,
  listTablesInSnapshot,
} from "@/services/schemaApi";

const props = withDefaults(
  defineProps<{
    snapshotId: string;
    connectionId?: string | null;
  }>(),
  { connectionId: null }
);

const toast = useToast();

const detailTabs = [
  { id: "table", label: "表详情" },
  { id: "relationships", label: "关系列表" },
  { id: "er", label: "ER 图" },
  { id: "generator", label: "生成器配置" },
];
const activeDetailTab = ref<"table" | "relationships" | "er" | "generator">("table");
const highlightedRelationshipId = ref<string | null>(null);
const relationshipListRef = ref<InstanceType<typeof RelationshipListView> | null>(null);
const erGraphRef = ref<InstanceType<typeof ErGraphView> | null>(null);

const tables = ref<TableSummary[]>([]);
// 连接下仅一个数据库/schema，表名不缀 schema 前缀
const tableIdToName = computed(() => {
  const map: Record<string, string> = {};
  for (const t of tables.value) {
    map[t.id] = t.tableName;
  }
  return map;
});
const total = ref(0);
const tablesLoading = ref(false);
const permissionLimited = ref(false);
const search = ref("");

const selectedTableId = ref<string | null>(null);
const selectedTable = ref<TableDetail | null>(null);
const detailLoading = ref(false);

function formatRowEstimate(value: number | null | undefined): string {
  if (value == null) {
    return "Rows:未知";
  }
  const abs = Math.abs(value);
  if (abs < 1000) return `Rows:${value}`;
  if (abs < 1_000_000) return `Rows:${Math.round(value / 1000)}K`;
  if (abs < 1_000_000_000) return `Rows:${Math.round(value / 1_000_000)}M`;
  return `Rows:${Math.round(value / 1_000_000_000)}B`;
}

async function fetchTables() {
  if (!props.snapshotId) return;
  tablesLoading.value = true;
  try {
    const res: ListTablesInSnapshotResponse = await listTablesInSnapshot(
      props.snapshotId,
      {
        search: search.value || undefined,
        limit: 200,
        offset: 0,
      }
    );
    tables.value = res.items ?? [];
    total.value = res.total ?? tables.value.length;
    permissionLimited.value = !!res.permissionLimited;
    if (!selectedTableId.value && tables.value.length > 0) {
      await selectTable(tables.value[0].id);
    }
  } catch (e: unknown) {
    const err = e as Partial<SchemaApiError>;
    // 这里只做静默失败，由上层页面统一展示错误信息
    // eslint-disable-next-line no-console
    console.error("load tables failed", err);
    tables.value = [];
    total.value = 0;
    permissionLimited.value = false;
  } finally {
    tablesLoading.value = false;
  }
}

async function selectTable(id: string) {
  selectedTableId.value = id;
  detailLoading.value = true;
  try {
    const detail = await getTableDetail(id);
    selectedTable.value = detail;
  } catch (e: unknown) {
    const err = e as Partial<SchemaApiError>;
    // eslint-disable-next-line no-console
    console.error("load table detail failed", err);
    selectedTable.value = null;
  } finally {
    detailLoading.value = false;
  }
}

async function onRelationshipDelete(rel: Relationship) {
  try {
    await deleteRelationship(rel.id);
    toast.add({ severity: "success", summary: "已删除关系", life: 3000 });
    relationshipListRef.value?.refresh?.();
    erGraphRef.value?.refresh?.();
    if (selectedTable.value) {
      await selectTable(selectedTable.value.id);
    }
  } catch (e: unknown) {
    const err = e as Partial<SchemaApiError>;
    toast.add({
      severity: "error",
      summary: "删除失败",
      detail: err.message ?? "无法删除该关系",
      life: 4000,
    });
  }
}

function onErNodeClick(tableId: string) {
  selectedTableId.value = tableId;
  selectTable(tableId);
  activeDetailTab.value = "table";
}

function onErEdgeClick(relationshipId: string) {
  highlightedRelationshipId.value = relationshipId;
  activeDetailTab.value = "relationships";
}

onMounted(() => {
  if (props.snapshotId) {
    fetchTables();
  }
});

watch(
  () => props.snapshotId,
  () => {
    // 快照切换时重置表列表与选中状态
    tables.value = [];
    total.value = 0;
    selectedTableId.value = null;
    selectedTable.value = null;
    fetchTables();
  }
);
</script>

<style scoped>
.schema-browser {
  min-height: 280px;
}
</style>

