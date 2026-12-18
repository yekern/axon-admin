import { ref } from "vue";

/**
 * 分页列表页公共状态机:收敛各列表页重复的分页样板
 * (tableData/total/loading/paginationRef/fetchList/筛选回第一页)。
 *
 * 用法(模板中 RePagination 的 ref 名保持 "paginationRef" 即自动绑定):
 * ```ts
 * const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
 *   useTablePage(async ({ page, pageSize }) => {
 *     const res: any = await xxxPage({ page, page_size: pageSize, ...query });
 *     if (!isOk(res)) {
 *       ElMessage.error(errText(res, "获取失败"));
 *       return null; // 失败保持当前列表
 *     }
 *     return { items: res.data?.items || [], total: res.data?.total || 0 };
 *   });
 * const handleSearch = () => refreshToFirst();
 * const handleRefresh = () => (paginationRef.value as any)?.refresh();
 * ```
 */
export interface PageResult<T> {
  items: T[];
  total: number;
}

export function useTablePage<T>(
  request: (params: {
    page: number;
    pageSize: number;
  }) => Promise<PageResult<T> | null | undefined>
) {
  const tableData = ref<T[]>([]);
  const total = ref(0);
  const loading = ref(false);
  const paginationRef = ref();

  /** 供 RePagination fetch-data 绑定:成功写入列表,失败保持现状 */
  const fetchList = async ({
    page,
    pageSize
  }: {
    page: number;
    pageSize: number;
  }) => {
    loading.value = true;
    try {
      const res = await request({ page, pageSize });
      if (res) {
        tableData.value = res.items;
        total.value = res.total;
        return res;
      }
      return { items: tableData.value, total: total.value };
    } finally {
      loading.value = false;
    }
  };

  /** 回到第一页再拉取(筛选条件变化);已在第一页则直接刷新 */
  const refreshToFirst = () => {
    const pagination: any = paginationRef.value;
    if (!pagination) return;
    if (pagination.currentPage !== 1) {
      pagination.currentPage = 1;
    } else {
      pagination.refresh();
    }
  };

  return {
    tableData,
    total,
    loading,
    paginationRef,
    fetchList,
    refreshToFirst
  };
}
