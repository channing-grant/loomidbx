<template>
  <div class="schema-page p-4 space-y-4">
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <div>
        <h2 class="text-lg font-semibold text-gray-800">Schema 浏览器</h2>
        <p class="text-sm text-gray-500 mt-1">
          选择数据源连接，触发一次 Schema 扫描，查看最新快照概览与任务状态。
        </p>
      </div>
      <div class="flex items-center gap-3 flex-wrap">
        <div class="flex items-center gap-2">
          <span class="text-sm text-gray-600">连接：</span>
          <Select
            v-model="selectedConnectionId"
            :options="connectionOptions"
            option-label="label"
            option-value="value"
            placeholder="请选择连接"
            class="min-w-[220px]"
            :loading="connectionsLoading"
          />
        </div>
        <Button
          label="触发扫描"
          icon="pi pi-refresh"
          :disabled="!selectedConnectionId"
          :loading="triggerLoading"
          @click="onTriggerScan"
        />
      </div>
    </div>

    <div v-if="connectionsError" class="text-sm text-red-700 bg-red-50 border border-red-100 px-3 py-2 rounded">
      {{ connectionsError }}
    </div>

    <div v-if="schemaError" class="text-sm text-red-700 bg-red-50 border border-red-100 px-3 py-2 rounded">
      <div class="font-medium">Schema 接口错误：{{ schemaError }}</div>
      <div v-if="schemaHint" class="mt-0.5 text-xs text-red-600">
        建议：{{ schemaHint }}
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div class="card border border-gray-200 rounded-lg p-4 bg-white">
        <div class="flex items-center justify-between mb-3">
          <h3 class="text-sm font-medium text-gray-800">快照概览</h3>
          <span v-if="snapshotsLoading" class="text-xs text-gray-500">加载中...</span>
        </div>
        <div v-if="!selectedConnectionId" class="text-sm text-gray-500">
          请先选择一个连接。
        </div>
        <div v-else-if="snapshots.length === 0 && !snapshotsLoading" class="text-sm text-gray-500">
          当前连接尚无 Schema 快照。你可以点击右上角「触发扫描」开始第一次扫描。
        </div>
        <div v-else-if="activeSnapshot" class="space-y-2">
          <div class="flex items-center justify-between">
            <div class="text-sm text-gray-700">
              最近一次快照于
              <span class="font-medium">{{ formatDate(activeSnapshot.createdAt) }}</span>
              创建。
            </div>
            <Tag
              v-if="activeSnapshot.hasRelationships"
              severity="success"
              value="包含关系"
              class="text-xs"
            />
            <Tag
              v-else
              severity="secondary"
              value="无关系"
              class="text-xs"
            />
          </div>
          <div class="flex gap-4 text-sm text-gray-700">
            <div>
              <div class="text-xs text-gray-500">表数量</div>
              <div class="font-semibold">{{ activeSnapshot.tablesCount }}</div>
            </div>
            <div>
              <div class="text-xs text-gray-500">列数量</div>
              <div class="font-semibold">{{ activeSnapshot.columnsCount }}</div>
            </div>
            <div>
              <div class="text-xs text-gray-500">数据源类型</div>
              <div class="font-semibold uppercase">{{ activeSnapshot.datasourceType }}</div>
            </div>
          </div>
          <div v-if="snapshots.length > 1" class="mt-2">
            <label class="block text-xs text-gray-500 mb-1">切换快照</label>
            <Select
              v-model="activeSnapshotId"
              :options="snapshotOptions"
              option-label="label"
              option-value="value"
              class="w-full"
            />
          </div>
        </div>
      </div>

      <div class="card border border-gray-200 rounded-lg p-4 bg-white">
        <div class="flex items-center justify-between mb-3">
          <h3 class="text-sm font-medium text-gray-800">扫描任务</h3>
          <span v-if="jobsLoading" class="text-xs text-gray-500">加载中...</span>
        </div>
        <div v-if="!selectedConnectionId" class="text-sm text-gray-500">
          选择连接后将展示最近的扫描任务。
        </div>
        <div v-else-if="jobs.length === 0 && !jobsLoading" class="text-sm text-gray-500">
          当前连接尚无扫描任务记录。
        </div>
        <DataTable
          v-else
          :value="jobs"
          data-key="id"
          size="small"
          scrollable
          scroll-height="260px"
        >
          <Column field="id" header="任务 ID" style="min-width: 180px">
            <template #body="{ data }">
              <span class="font-mono text-[11px] text-gray-700">
                {{ data.id }}
              </span>
            </template>
          </Column>
          <Column field="status" header="状态" style="width: 96px">
            <template #body="{ data }">
              <Tag :value="renderStatusLabel(data.status)" :severity="statusSeverity(data.status)" rounded />
            </template>
          </Column>
          <Column field="tablesScanned" header="表/列" style="width: 104px">
            <template #body="{ data }">
              <span class="text-xs text-gray-700">
                {{ data.tablesScanned }} / {{ data.columnsScanned }}
              </span>
            </template>
          </Column>
          <Column field="requestedAt" header="创建于" style="min-width: 140px">
            <template #body="{ data }">
              <span class="text-xs text-gray-700">
                {{ formatDate(data.requestedAt) }}
              </span>
            </template>
          </Column>
          <Column field="errorCode" header="错误" style="min-width: 120px">
            <template #body="{ data }">
              <span v-if="data.errorCode" class="text-xs text-red-600">
                {{ data.errorCode }}
              </span>
              <span v-else class="text-xs text-gray-400">-</span>
            </template>
          </Column>
        </DataTable>
      </div>
    </div>

    <div class="card border border-gray-200 rounded-lg p-4 bg-white">
      <h3 class="text-sm font-medium text-gray-800 mb-3">表与列结构</h3>
      <p v-if="!activeSnapshotId" class="text-sm text-gray-500">
        请选择一个连接并完成一次扫描后，这里会展示该连接下所有表与列的结构详情。
      </p>
      <SchemaBrowserPanel
        v-else-if="activeSnapshotId"
        :snapshot-id="activeSnapshotId"
        :connection-id="selectedConnectionId"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import Button from "primevue/button";
import DataTable from "primevue/datatable";
import Column from "primevue/column";
import Tag from "primevue/tag";
import Select from "primevue/select";
import { useToast } from "primevue/usetoast";
import type { ConnectionPayload } from "@/services/connections.service";
import { listConnections } from "@/services/connections.service";
import SchemaBrowserPanel from "@/components/schema/SchemaPlaceholder.vue";
import type {
  ListSchemaScanJobsResponse,
  ListSchemaSnapshotsResponse,
  SchemaScanJob,
  SchemaScanStatus,
  SchemaSnapshotOverview,
  SchemaApiError,
} from "@/services/schemaApi";
import {
  getSchemaScanJob,
  listSchemaScanJobs,
  listSchemaSnapshots,
  triggerSchemaScan,
} from "@/services/schemaApi";

const toast = useToast();

const connections = ref<ConnectionPayload[]>([]);
const connectionsLoading = ref(false);
const connectionsError = ref<string | null>(null);
const selectedConnectionId = ref<string | null>(null);

const snapshots = ref<SchemaSnapshotOverview[]>([]);
const snapshotsLoading = ref(false);
const activeSnapshotId = ref<string | null>(null);

const jobs = ref<SchemaScanJob[]>([]);
const jobsLoading = ref(false);

const schemaError = ref<string | null>(null);
const schemaHint = ref<string | null>(null);
const triggerLoading = ref(false);

const connectionOptions = computed(() =>
  connections.value.map((c) => ({
    label: `${c.name} (${c.driver})`,
    value: c.id,
  }))
);

const activeSnapshot = computed(() =>
  snapshots.value.find((s) => s.snapshotId === activeSnapshotId.value) ?? null
);

const snapshotOptions = computed(() =>
  snapshots.value.map((s) => ({
    label: `${formatDate(s.createdAt)} · 表 ${s.tablesCount} / 列 ${s.columnsCount}`,
    value: s.snapshotId,
  }))
);

function clearSchemaError() {
  schemaError.value = null;
  schemaHint.value = null;
}

function applySchemaError(err: unknown) {
  const e = err as Partial<SchemaApiError>;
  schemaError.value =
    (typeof e.message === "string" && e.message) || "Schema API 调用失败";
  schemaHint.value =
    typeof e.hint === "string" && e.hint
      ? e.hint
      : "请稍后重试，或检查后端服务与连接配置。";
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return "-";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString();
}

function renderStatusLabel(status: SchemaScanStatus): string {
  switch (status) {
    case "pending":
      return "等待中";
    case "running":
      return "进行中";
    case "succeeded":
      return "成功";
    case "failed":
      return "失败";
    case "cancelled":
      return "已取消";
    default:
      return status;
  }
}

function statusSeverity(status: SchemaScanStatus): "info" | "success" | "danger" | "warn" {
  switch (status) {
    case "pending":
      return "info";
    case "running":
      return "warn";
    case "succeeded":
      return "success";
    case "failed":
      return "danger";
    case "cancelled":
      return "warn";
    default:
      return "info";
  }
}

async function loadConnections() {
  connectionsLoading.value = true;
  connectionsError.value = null;
  try {
    const res = await listConnections({ page: 1, page_size: 100 });
    connections.value = res.data;
    if (!selectedConnectionId.value && connections.value.length > 0) {
      selectedConnectionId.value = connections.value[0].id;
    }
  } catch (e: unknown) {
    const err = e as { message?: string };
    connectionsError.value = err.message ?? "加载连接列表失败";
    connections.value = [];
  } finally {
    connectionsLoading.value = false;
  }
}

async function refreshSchemaData() {
  clearSchemaError();
  const connId = selectedConnectionId.value;
  if (!connId) {
    snapshots.value = [];
    activeSnapshotId.value = null;
    jobs.value = [];
    return;
  }

  snapshotsLoading.value = true;
  jobsLoading.value = true;

  try {
    const [snapRes, jobsRes]: [ListSchemaSnapshotsResponse, ListSchemaScanJobsResponse] =
      await Promise.all([
        listSchemaSnapshots({ connectionId: connId }),
        listSchemaScanJobs({ connectionId: connId, limit: 20, offset: 0 }),
      ]);

    snapshots.value = snapRes.items ?? [];
    if (snapshots.value.length > 0) {
      // 默认选中最新一个快照（assume 接口按时间倒序）
      activeSnapshotId.value = snapshots.value[0].snapshotId;
    } else {
      activeSnapshotId.value = null;
    }

    jobs.value = jobsRes.items ?? [];
  } catch (e: unknown) {
    applySchemaError(e);
    snapshots.value = [];
    activeSnapshotId.value = null;
    jobs.value = [];
  } finally {
    snapshotsLoading.value = false;
    jobsLoading.value = false;
  }
}

const pollIntervalRef = ref<ReturnType<typeof setInterval> | null>(null);

function isTerminalStatus(status: SchemaScanStatus): boolean {
  return status === "succeeded" || status === "failed" || status === "cancelled";
}

async function pollUntilComplete(jobId: string) {
  const poll = async () => {
    try {
      const job = await getSchemaScanJob(jobId);
      if (isTerminalStatus(job.status)) {
        if (pollIntervalRef.value) {
          clearInterval(pollIntervalRef.value);
          pollIntervalRef.value = null;
        }
        await refreshSchemaData();
        if (job.status === "succeeded") {
          toast.add({
            severity: "success",
            summary: "扫描完成",
            detail: `已扫描 ${job.tablesScanned} 张表、${job.columnsScanned} 列。`,
            life: 4000,
          });
        } else if (job.status === "failed") {
          toast.add({
            severity: "error",
            summary: "扫描失败",
            detail: job.errorMessage || job.errorCode || "未知错误",
            life: 5000,
          });
        }
      }
    } catch {
      // 忽略轮询错误，下次再试
    }
  };
  pollIntervalRef.value = setInterval(poll, 2000);
  await poll();
}

async function onTriggerScan() {
  const connId = selectedConnectionId.value;
  if (!connId) {
    toast.add({
      severity: "warn",
      summary: "请选择连接",
      life: 3000,
    });
    return;
  }
  clearSchemaError();
  triggerLoading.value = true;
  try {
    const job = await triggerSchemaScan({ connectionId: connId, mode: "full" });
    toast.add({
      severity: "info",
      summary: "扫描已触发",
      detail: `任务 ID：${job.id}，状态：${renderStatusLabel(job.status)}。扫描完成后将自动刷新。`,
      life: 5000,
    });
    await refreshSchemaData();
    if (!isTerminalStatus(job.status)) {
      await pollUntilComplete(job.id);
    }
  } catch (e: unknown) {
    applySchemaError(e);
  } finally {
    triggerLoading.value = false;
  }
}

onMounted(async () => {
  await loadConnections();
  if (selectedConnectionId.value) {
    await refreshSchemaData();
  }
});

watch(selectedConnectionId, () => {
  if (pollIntervalRef.value) {
    clearInterval(pollIntervalRef.value);
    pollIntervalRef.value = null;
  }
  refreshSchemaData();
});

onUnmounted(() => {
  if (pollIntervalRef.value) {
    clearInterval(pollIntervalRef.value);
  }
});
</script>

<style scoped>
.card {
  box-shadow: 0 1px 2px rgb(15 23 42 / 0.06);
}
</style>

