<template>
  <div class="settings-page">
    <h2 class="text-lg font-semibold text-gray-800 mb-4">设置</h2>

    <div class="card max-w-2xl">
      <h3 class="text-base font-medium text-gray-700 mb-3">配置库切换</h3>
      <p class="text-sm text-gray-500 mb-4">
        将当前配置存储切换到目标后端；可选迁移现有环境与连接数据。切换后需重启服务生效。
      </p>
      <div v-if="message" class="mb-4 text-sm rounded px-3 py-2" :class="messageSeverity === 'error' ? 'bg-red-50 text-red-700' : 'bg-blue-50 text-blue-700'">
        {{ message }}
      </div>
      <div class="flex flex-col gap-4">
        <div>
          <label for="driver" class="block text-sm font-medium text-gray-700 mb-1">存储驱动</label>
          <Select
            id="driver"
            v-model="driver"
            :options="driverOptions"
            option-label="label"
            option-value="value"
            placeholder="选择驱动"
            class="w-full"
          />
        </div>
        <div>
          <label for="dsn" class="block text-sm font-medium text-gray-700 mb-1">连接串或路径</label>
          <InputText
            id="dsn"
            v-model="dsnOrPath"
            class="w-full"
            placeholder="SQLite 时为数据库文件路径，如 data/new.db"
          />
        </div>
        <div class="flex items-center gap-2">
          <Checkbox id="migrate" v-model="migrate" :binary="true" input-id="migrate" />
          <label for="migrate" class="text-sm text-gray-700">迁移当前环境与连接到目标库（合并，可区分来源）</label>
        </div>
        <Button
          label="切换配置库"
          icon="pi pi-refresh"
          :loading="submitting"
          :disabled="!dsnOrPath?.trim()"
          @click="submit"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import Button from "primevue/button";
import InputText from "primevue/inputtext";
import Select from "primevue/select";
import Checkbox from "primevue/checkbox";
import { useToast } from "primevue/usetoast";
import { switchConfigStore } from "@/services/config-store.service";

const toast = useToast();
const driver = ref("sqlite");
const dsnOrPath = ref("");
const migrate = ref(false);
const submitting = ref(false);
const message = ref("");
const messageSeverity = ref<"info" | "error">("info");

const driverOptions = [
  { label: "SQLite", value: "sqlite" },
];

async function submit() {
  const path = dsnOrPath.value?.trim();
  if (!path) {
    message.value = "请输入连接串或路径";
    messageSeverity.value = "error";
    return;
  }
  message.value = "";
  submitting.value = true;
  try {
    const res = await switchConfigStore({
      driver: driver.value,
      dsn_or_path: path,
      migrate: migrate.value,
    });
    toast.add({
      severity: "success",
      summary: "切换成功",
      detail: res.data.restart_required ? "请重启服务后生效。" : undefined,
      life: 5000,
    });
    if (res.data.restart_required) {
      message.value = "配置已更新，需重启服务后新存储才会生效。";
      messageSeverity.value = "info";
    }
  } catch (e: unknown) {
    const err = e as Error;
    message.value = err.message ?? "切换失败";
    messageSeverity.value = "error";
    toast.add({ severity: "error", summary: "切换失败", detail: err.message, life: 5000 });
  } finally {
    submitting.value = false;
  }
}
</script>
