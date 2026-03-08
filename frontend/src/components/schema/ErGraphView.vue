<template>
  <div class="er-graph-view">
    <div class="px-3 py-2 border-b border-gray-100 flex items-center justify-between">
      <span class="text-xs font-medium text-gray-700">ER 图</span>
      <span v-if="loading" class="text-[11px] text-gray-400">加载中...</span>
      <button
        v-else
        type="button"
        class="text-blue-600 hover:underline text-[11px]"
        @click="fetchGraph"
      >
        刷新
      </button>
    </div>
    <div v-if="error" class="px-3 py-2 text-xs text-red-600 bg-red-50">
      {{ error }}
    </div>
    <div v-else-if="!snapshotId && !connectionId" class="p-4 text-xs text-gray-500">
      请先选择连接并完成一次扫描。
    </div>
    <div v-else-if="graphNodesCount === 0 && !loading" class="p-4 text-xs text-gray-500">
      当前快照无表或未检测到关系，无法绘制 ER 图。
    </div>
    <div v-else class="graph-container">
      <v-network-graph
        :nodes="graphNodes"
        :edges="graphEdges"
        :layouts="layouts"
        :configs="configs"
        :event-handlers="eventHandlers"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { ForceLayout } from "v-network-graph/lib/force-layout";
import type { ErGraph, SchemaApiError } from "@/services/schemaApi";
import { getErGraph } from "@/services/schemaApi";

const props = withDefaults(
  defineProps<{
    snapshotId: string | null;
    connectionId?: string | null;
    highlightedTableId?: string | null;
    highlightedRelationshipId?: string | null;
  }>(),
  {
    connectionId: null,
    highlightedTableId: null,
    highlightedRelationshipId: null,
  }
);

const emit = defineEmits<{
  "node-click": [tableId: string];
  "edge-click": [relationshipId: string];
}>();

const graph = ref<ErGraph | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

const graphNodesCount = computed(() => graph.value?.nodes?.length ?? 0);

// v-network-graph 需要 { [id]: { name: string } } 格式的 nodes
const graphNodes = computed(() => {
  const g = graph.value;
  if (!g?.nodes?.length) return {};
  const nodes: Record<string, { name: string }> = {};
  for (const n of g.nodes) {
    nodes[n.tableId] = { name: n.tableName };
  }
  return nodes;
});

// v-network-graph 需要 { [id]: { source: string, target: string } } 格式的 edges
const graphEdges = computed(() => {
  const g = graph.value;
  if (!g?.edges?.length) return {};
  const edges: Record<string, { source: string; target: string }> = {};
  for (const e of g.edges) {
    edges[e.relationshipId] = {
      source: e.fromTableId,
      target: e.toTableId,
    };
  }
  return edges;
});

// 力导向布局需要初始位置，使用简单环形作为起点
const layouts = computed(() => {
  const g = graph.value;
  if (!g?.nodes?.length) return { nodes: {} };
  const nodes: Record<string, { x: number; y: number }> = {};
  const n = g.nodes.length;
  const radius = 180;
  g.nodes.forEach((node, i) => {
    const angle = (2 * Math.PI * i) / n - Math.PI / 2;
    nodes[node.tableId] = {
      x: 250 + radius * Math.cos(angle),
      y: 200 + radius * Math.sin(angle),
    };
  });
  return { nodes };
});

const forceLayout = new ForceLayout();
const configs = computed(() => ({
  view: {
    layoutHandler: forceLayout,
    minZoomLevel: 0.2,
    maxZoomLevel: 2,
  },
  node: {
    selectable: true,
    normal: {
      radius: 24,
      color: "#e2e8f0",
      borderColor: "#94a3b8",
      borderWidth: 1,
    },
    hover: {
      radius: 26,
      color: "#cbd5e1",
      borderColor: "#64748b",
      borderWidth: 2,
    },
    selected: {
      radius: 26,
      color: "#fef3c7",
      borderColor: "#f59e0b",
      borderWidth: 2,
    },
  },
  edge: {
    selectable: true,
    normal: {
      width: 1.5,
      color: "#94a3b8",
    },
    hover: {
      width: 2,
      color: "#64748b",
    },
    selected: {
      width: 2,
      color: "#f59e0b",
    },
  },
}));

const eventHandlers = computed(() => ({
  "node:click": ({ node }: { node: string }) => {
    emit("node-click", node);
  },
  "edge:click": ({ edge }: { edge: string }) => {
    emit("edge-click", edge);
  },
}));

async function fetchGraph() {
  if (!props.snapshotId && !props.connectionId) {
    graph.value = null;
    return;
  }
  loading.value = true;
  error.value = null;
  try {
    const g = await getErGraph({
      snapshotId: props.snapshotId ?? undefined,
      connectionId: props.connectionId ?? undefined,
    });
    graph.value = g;
  } catch (e: unknown) {
    const err = e as Partial<SchemaApiError>;
    error.value = err.message ?? "加载 ER 图失败";
    graph.value = null;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchGraph();
});

watch(
  () => [props.snapshotId, props.connectionId],
  () => {
    fetchGraph();
  }
);

defineExpose({
  refresh: fetchGraph,
});
</script>

<style scoped>
.graph-container {
  width: 100%;
  height: 360px;
  min-height: 280px;
  border: 1px solid #e2e8f0;
  border-radius: 4px;
}

.er-graph-view :deep(.v-network-graph) {
  width: 100%;
  height: 100%;
}
</style>
