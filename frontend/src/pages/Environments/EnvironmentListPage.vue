<template>
  <div class="environments-page">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-semibold text-gray-800">环境管理</h2>
      <Button label="新建环境" icon="pi pi-plus" @click="openCreate" />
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
      <Column header="操作" style="width: 180px">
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
      :header="editingId ? '编辑环境' : '新建环境'"
      :modal="true"
      :closable="true"
      class="w-full max-w-md"
      @hide="resetForm"
    >
      <div class="flex flex-col gap-3 py-2">
        <div>
          <label for="env-name" class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <InputText
            id="env-name"
            v-model="formName"
            class="w-full"
            placeholder="环境名称（全局唯一）"
            :invalid="!!formError"
          />
          <small v-if="formError" class="text-red-600">{{ formError }}</small>
        </div>
      </div>
      <template #footer>
        <Button label="取消" text @click="dialogVisible = false" />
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
      <p>确定要删除环境「{{ envToDelete?.name }}」吗？其下所有连接将一并删除。</p>
      <template #footer>
        <Button label="取消" text @click="deleteDialogVisible = false" />
        <Button label="删除" severity="danger" :loading="deleteLoading" @click="doDelete" />
      </template>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from "vue";
import DataTable from "primevue/datatable";
import Column from "primevue/column";
import Button from "primevue/button";
import Dialog from "primevue/dialog";
import InputText from "primevue/inputtext";
import { useToast } from "primevue/usetoast";
import { useEnvironmentsStore } from "@/stores/environments.store";
import type { EnvironmentPayload } from "@/services/environments.service";
import type { ApiErrorBody } from "@/services/environments.service";

const store = useEnvironmentsStore();
const toast = useToast();

const dialogVisible = ref(false);
const editingId = ref<string | null>(null);
const formName = ref("");
const formError = ref("");
const submitLoading = ref(false);

const deleteDialogVisible = ref(false);
const envToDelete = ref<EnvironmentPayload | null>(null);
const deleteLoading = ref(false);

function openCreate() {
  editingId.value = null;
  formName.value = "";
  formError.value = "";
  dialogVisible.value = true;
}

function openEdit(env: EnvironmentPayload) {
  editingId.value = env.id;
  formName.value = env.name;
  formError.value = "";
  dialogVisible.value = true;
}

function resetForm() {
  formName.value = "";
  formError.value = "";
  editingId.value = null;
}

function onPage(e: { page: number; rows: number }) {
  store.page = e.page + 1;
  store.pageSize = e.rows;
  store.fetchList();
}

async function submitForm() {
  const name = formName.value.trim();
  if (!name) {
    formError.value = "请输入名称";
    return;
  }
  formError.value = "";
  submitLoading.value = true;
  try {
    if (editingId.value) {
      await store.update(editingId.value, name);
      toast.add({ severity: "success", summary: "已保存", life: 3000 });
    } else {
      await store.create(name);
      toast.add({ severity: "success", summary: "已创建", life: 3000 });
    }
    dialogVisible.value = false;
  } catch (e: unknown) {
    const err = e as ApiErrorBody;
    if (err.code === "ENV_NAME_CONFLICT") {
      formError.value = "该名称已存在，请使用其他名称";
    } else {
      formError.value = err.message ?? "操作失败";
    }
  } finally {
    submitLoading.value = false;
  }
}

function confirmDelete(env: EnvironmentPayload) {
  envToDelete.value = env;
  deleteDialogVisible.value = true;
}

async function doDelete() {
  if (!envToDelete.value) return;
  deleteLoading.value = true;
  try {
    await store.remove(envToDelete.value.id);
    toast.add({ severity: "success", summary: "已删除", life: 3000 });
    deleteDialogVisible.value = false;
    envToDelete.value = null;
  } catch (e: unknown) {
    const err = e as ApiErrorBody;
    toast.add({ severity: "error", summary: "删除失败", detail: err.message, life: 5000 });
  } finally {
    deleteLoading.value = false;
  }
}

onMounted(() => {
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
