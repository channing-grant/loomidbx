import { defineStore } from "pinia";
import { ref, computed } from "vue";
import type { EnvironmentPayload } from "@/services/environments.service";
import * as envService from "@/services/environments.service";

export const useEnvironmentsStore = defineStore("environments", () => {
  const items = ref<EnvironmentPayload[]>([]);
  const total = ref(0);
  const page = ref(1);
  const pageSize = ref(20);
  const loading = ref(false);
  const error = ref<string | null>(null);

  /** 分页列表 */
  async function fetchList(): Promise<void> {
    loading.value = true;
    error.value = null;
    try {
      const res = await envService.listEnvironments(page.value, pageSize.value);
      items.value = res.data;
      total.value = res.total;
    } catch (e: unknown) {
      const err = e as { message?: string };
      error.value = err.message ?? "加载失败";
      items.value = [];
      total.value = 0;
    } finally {
      loading.value = false;
    }
  }

  /** 创建环境；重名时抛出 { code: 'ENV_NAME_CONFLICT', message } */
  async function create(name: string): Promise<EnvironmentPayload> {
    const created = await envService.createEnvironment(name);
    await fetchList();
    return created;
  }

  /** 更新环境；重名时抛出 ENV_NAME_CONFLICT */
  async function update(id: string, name: string): Promise<EnvironmentPayload> {
    const updated = await envService.updateEnvironment(id, name);
    await fetchList();
    return updated;
  }

  /** 删除环境 */
  async function remove(id: string): Promise<void> {
    await envService.deleteEnvironment(id);
    await fetchList();
  }

  const totalPages = computed(() =>
    pageSize.value > 0 ? Math.ceil(total.value / pageSize.value) : 0
  );

  return {
    items,
    total,
    page,
    pageSize,
    loading,
    error,
    totalPages,
    fetchList,
    create,
    update,
    remove,
  };
});
