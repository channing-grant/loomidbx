import { defineStore } from "pinia";
import { ref, computed } from "vue";
import type {
  ConnectionPayload,
  ConnectionCreateInput,
  ConnectionUpdateInput,
} from "@/services/connections.service";
import * as connService from "@/services/connections.service";

export const useConnectionsStore = defineStore("connections", () => {
  const items = ref<ConnectionPayload[]>([]);
  const total = ref(0);
  const page = ref(1);
  const pageSize = ref(20);
  const environmentIdFilter = ref<string>("");
  const loading = ref(false);
  const error = ref<string | null>(null);

  /** 分页列表（按环境过滤）；列表中不展示明文密码，仅 password_set */
  async function fetchList(): Promise<void> {
    loading.value = true;
    error.value = null;
    try {
      const res = await connService.listConnections({
        environment_id: environmentIdFilter.value || undefined,
        page: page.value,
        page_size: pageSize.value,
      });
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

  async function create(input: ConnectionCreateInput): Promise<ConnectionPayload> {
    const created = await connService.createConnection(input);
    await fetchList();
    return created;
  }

  /** 更新；未改密码时传空 password 保留原凭证 */
  async function update(
    id: string,
    input: ConnectionUpdateInput
  ): Promise<ConnectionPayload> {
    const updated = await connService.updateConnection(id, input);
    await fetchList();
    return updated;
  }

  async function remove(id: string): Promise<void> {
    await connService.deleteConnection(id);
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
    environmentIdFilter,
    loading,
    error,
    totalPages,
    fetchList,
    create,
    update,
    remove,
  };
});
