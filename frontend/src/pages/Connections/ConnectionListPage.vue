<template>
  <div class="connections-page">
    <div class="flex items-center justify-between mb-4 flex-wrap gap-2">
      <h2 class="text-lg font-semibold text-gray-800">连接管理</h2>
      <div class="flex items-center gap-2">
        <span class="text-sm text-gray-600">环境：</span>
        <select
          v-model="store.environmentIdFilter"
          class="border border-gray-300 rounded px-3 py-1.5 text-sm min-w-[160px]"
          @change="store.fetchList()"
        >
          <option value="">全部</option>
          <option v-for="env in envList" :key="env.id" :value="env.id">
            {{ env.name }}
          </option>
        </select>
        <Button label="新建连接" icon="pi pi-plus" @click="openCreate" />
      </div>
    </div>
    <div v-if="store.error" class="mb-4 text-sm text-red-600 bg-red-50 px-3 py-2 rounded">
      {{ store.error }}
    </div>
    <DataTable
      :value="store.items"
      :loading="store.loading"
      :paginator="true"
      :first="(store.page - 1) * store.pageSize"
      :rows="store.pageSize"
      :totalRecords="store.total"
      :rowsPerPageOptions="[10, 20, 50]"
      lazy
      paginator-template="FirstPageLink PrevPageLink PageLinks NextPageLink LastPageLink RowsPerPageDropdown"
      current-page-report-template="共 {totalRecords} 条"
      @page="onPage"
    >
      <Column field="name" header="名称" />
      <Column field="driver" header="驱动" />
      <Column field="host" header="主机" />
      <Column field="port" header="端口" />
      <Column field="username" header="用户名" />
      <Column header="密码">
        <template #body="{ data }">
          {{ data.password_set ? "已设置" : "未设置" }}
        </template>
      </Column>
      <Column field="database" header="数据库" />
      <Column header="操作" style="width: 160px">
        <template #body="{ data }">
          <Button
            label="编辑"
            icon="pi pi-pencil"
            text
            size="small"
            class="mr-1"
            @click="openEdit(data)"
          />
          <Button
            label="删除"
            icon="pi pi-trash"
            text
            severity="danger"
            size="small"
            @click="confirmDelete(data)"
          />
        </template>
      </Column>
    </DataTable>

    <Dialog
      v-model:visible="dialogVisible"
      :header="editingId ? '编辑连接' : '新建连接'"
      :modal="true"
      :closable="true"
      class="w-full max-w-lg"
      @hide="resetForm"
    >
      <div class="flex flex-col gap-3 py-2">
        <div v-if="!editingId">
          <label class="block text-sm font-medium text-gray-700 mb-1">环境</label>
          <select
            v-model="form.environment_id"
            class="w-full border border-gray-300 rounded px-3 py-2"
            required
          >
            <option value="">请选择</option>
            <option v-for="env in envList" :key="env.id" :value="env.id">
              {{ env.name }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <InputText v-model="form.name" class="w-full" placeholder="连接显示名" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">驱动</label>
          <select v-model="form.driver" class="w-full border border-gray-300 rounded px-3 py-2">
            <option value="mysql">MySQL</option>
            <option value="postgres">PostgreSQL</option>
            <option value="sqlserver">SQL Server</option>
            <option value="oracle">Oracle</option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">主机</label>
            <InputText v-model="form.host" class="w-full" placeholder="host" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">端口</label>
            <InputText v-model="form.port" type="number" class="w-full" placeholder="3306" />
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">用户名</label>
          <InputText v-model="form.username" class="w-full" placeholder="username" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            密码
            <span v-if="editingId" class="text-gray-500 font-normal">（不修改请留空）</span>
          </label>
          <InputText
            v-model="form.password"
            type="password"
            class="w-full"
            :placeholder="editingId ? '留空保留原密码' : '必填'"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">数据库</label>
          <InputText v-model="form.database" class="w-full" placeholder="可选" />
        </div>
        <small v-if="formError" class="text-red-600">{{ formError }}</small>
      </div>
      <template #footer>
        <Button label="取消" text @click="dialogVisible = false" />
        <Button
          v-if="editingId"
          label="测试连接"
          icon="pi pi-check-circle"
          severity="secondary"
          :loading="testLoading"
          :disabled="!canTestConnection"
          @click="testConnection"
        />
        <Button :label="editingId ? '保存' : '创建'" :loading="submitLoading" @click="submitForm" />
      </template>
    </Dialog>

    <Dialog
      v-model:visible="deleteDialogVisible"
      header="确认删除"
      :modal="true"
      :closable="true"
      class="w-full max-w-sm"
    >
      <p>确定要删除连接「{{ connToDelete?.name }}」吗？</p>
      <template #footer>
        <Button label="取消" text @click="deleteDialogVisible = false" />
        <Button label="删除" severity="danger" :loading="deleteLoading" @click="doDelete" />
      </template>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, computed } from "vue";
import DataTable from "primevue/datatable";
import Column from "primevue/column";
import Button from "primevue/button";
import Dialog from "primevue/dialog";
import InputText from "primevue/inputtext";
import { useToast } from "primevue/usetoast";
import { useConnectionsStore } from "@/stores/connections.store";
import { useEnvironmentsStore } from "@/stores/environments.store";
import type { ConnectionPayload } from "@/services/connections.service";
import type { ApiErrorBody } from "@/services/connections.service";
import { testConnection as apiTestConnection } from "@/services/connections.service";

const store = useConnectionsStore();
const envStore = useEnvironmentsStore();
const toast = useToast();

const envList = ref<{ id: string; name: string }[]>([]);

const dialogVisible = ref(false);
const editingId = ref<string | null>(null);
const form = ref({
  environment_id: "",
  name: "",
  driver: "mysql",
  host: "",
  port: "3306",
  username: "",
  password: "",
  database: "",
});
const formError = ref("");
const submitLoading = ref(false);
const testLoading = ref(false);

const deleteDialogVisible = ref(false);
const connToDelete = ref<ConnectionPayload | null>(null);
const deleteLoading = ref(false);

async function loadEnvironments() {
  await envStore.fetchList();
  envList.value = envStore.items.map((e) => ({ id: e.id, name: e.name }));
}

function openCreate() {
  editingId.value = null;
  form.value = {
    environment_id: store.environmentIdFilter || "",
    name: "",
    driver: "mysql",
    host: "",
    port: "3306",
    username: "",
    password: "",
    database: "",
  };
  formError.value = "";
  dialogVisible.value = true;
}

function openEdit(conn: ConnectionPayload) {
  editingId.value = conn.id;
  form.value = {
    environment_id: conn.environment_id,
    name: conn.name,
    driver: conn.driver,
    host: conn.host,
    port: String(conn.port),
    username: conn.username,
    password: "", // 未改密码留空，保留原凭证
    database: conn.database || "",
  };
  formError.value = "";
  dialogVisible.value = true;
}

function resetForm() {
  formError.value = "";
  editingId.value = null;
}

/** 编辑时：必填项（驱动、主机、端口、用户名）已填即可测试；新建时无 id 不可测试 */
const canTestConnection = computed(() => {
  if (!editingId.value) return false;
  const f = form.value;
  if (!f.driver || !f.host?.trim() || !f.username?.trim()) return false;
  const port = Number(String(f.port).trim()) || 0;
  if (port < 1 || port > 65535) return false;
  return true;
});

async function testConnection() {
  const id = editingId.value;
  if (!id || !canTestConnection.value) {
    toast.add({
      severity: "warn",
      summary: "无法测试",
      detail: "请填写驱动、主机、端口、用户名后再测试；新建连接请先保存后再测试。",
      life: 4000,
    });
    return;
  }
  testLoading.value = true;
  formError.value = "";
  try {
    const f = form.value;
    const port = Number(String(f.port).trim()) || 0;
    const body =
      f.password !== ""
        ? {
            driver: f.driver,
            host: f.host,
            port,
            username: f.username,
            password: f.password,
            database: f.database || undefined,
          }
        : undefined;
    const result = await apiTestConnection(id, body);
    if (result.ok) {
      toast.add({
        severity: "success",
        summary: "连接成功",
        detail: result.message ?? "连接可用",
        life: 3000,
      });
    } else {
      toast.add({
        severity: "error",
        summary: "连接失败",
        detail: result.message ?? "未知错误",
        life: 5000,
      });
    }
  } catch (e: unknown) {
    const err = e as ApiErrorBody;
    toast.add({
      severity: "error",
      summary: "连接测试失败",
      detail: err.message ?? "请检查主机、端口与凭证",
      life: 5000,
    });
  } finally {
    testLoading.value = false;
  }
}

function onPage(e: { page: number; rows: number }) {
  store.page = e.page + 1;
  store.pageSize = e.rows;
  store.fetchList();
}

async function submitForm() {
  const f = form.value;
  if (!f.name?.trim() || !f.driver || !f.host?.trim() || !f.username?.trim()) {
    formError.value = "请填写名称、驱动、主机、用户名";
    return;
  }
  const port = Number(String(f.port).trim()) || 0;
  if (port < 1 || port > 65535) {
    formError.value = "端口为 1–65535";
    return;
  }
  if (!editingId.value && !f.password) {
    formError.value = "新建时密码必填";
    return;
  }
  formError.value = "";
  submitLoading.value = true;
  try {
    if (editingId.value) {
      await store.update(editingId.value, {
        name: f.name,
        driver: f.driver,
        host: f.host,
        port,
        username: f.username,
        password: f.password,
        database: f.database,
      });
      toast.add({ severity: "success", summary: "已保存", life: 3000 });
    } else {
      await store.create({
        environment_id: f.environment_id,
        name: f.name,
        driver: f.driver,
        host: f.host,
        port,
        username: f.username,
        password: f.password,
        database: f.database,
      });
      toast.add({ severity: "success", summary: "已创建", life: 3000 });
    }
    dialogVisible.value = false;
  } catch (e: unknown) {
    const err = e as ApiErrorBody;
    if (err.code === "ENV_NOT_FOUND") {
      formError.value = "所选环境不存在";
    } else {
      formError.value = err.message ?? "操作失败";
    }
  } finally {
    submitLoading.value = false;
  }
}

function confirmDelete(conn: ConnectionPayload) {
  connToDelete.value = conn;
  deleteDialogVisible.value = true;
}

async function doDelete() {
  if (!connToDelete.value) return;
  deleteLoading.value = true;
  try {
    await store.remove(connToDelete.value.id);
    toast.add({ severity: "success", summary: "已删除", life: 3000 });
    deleteDialogVisible.value = false;
    connToDelete.value = null;
  } catch (e: unknown) {
    const err = e as ApiErrorBody;
    toast.add({ severity: "error", summary: "删除失败", detail: err.message, life: 5000 });
  } finally {
    deleteLoading.value = false;
  }
}

onMounted(async () => {
  await loadEnvironments();
  store.fetchList();
});

watch(
  () => [store.page, store.pageSize],
  () => {
    if (store.items.length === 0 && store.total > 0 && store.page > 1) {
      store.page = 1;
      store.fetchList();
    }
  }
);
</script>
