<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from "vue";
import type { PaginationProps, PaginationSize, FetchParams } from "./type";

defineOptions({
  name: "RePagination"
});

const props = withDefaults(defineProps<PaginationProps>(), {
  defaultPageSize: 10,
  total: 0,
  pagerCount: 7,
  defaultCurrentPage: 1,
  layout: "total, sizes, prev, pager, next, jumper",
  pageSizes: () => [10, 20, 30, 40, 50, 100],
  background: true,
  size: "default" as PaginationSize,
  disabled: false,
  hideOnSinglePage: false,
  prevText: "",
  nextText: "",
  autoLoad: true
});

const emit = defineEmits<{
  "update:data": [data: any[]];
  "update:current-page": [page: number];
  "update:page-size": [size: number];
  "update:total": [total: number];
  "size-change": [size: number];
  "current-change": [page: number];
  change: [page: number, size: number];
  "prev-click": [page: number];
  "next-click": [page: number];
}>();

// 内部状态管理
const internalCurrentPage = ref(props.currentPage ?? props.defaultCurrentPage);
const internalPageSize = ref(props.pageSize ?? props.defaultPageSize);
const internalTotal = ref(props.total);
const internalData = ref<any[]>(props.data ?? []);
const loading = ref(false);
const isInitialized = ref(false);

// 计算当前页（支持 v-model 和内部状态）
const currentPageModel = computed({
  get: () => props.currentPage ?? internalCurrentPage.value,
  set: (val: number) => {
    internalCurrentPage.value = val;
    emit("update:current-page", val);
    emit("current-change", val);
    emit("change", val, pageSizeModel.value);
  }
});

// 计算每页条数（支持 v-model 和内部状态）
const pageSizeModel = computed({
  get: () => props.pageSize ?? internalPageSize.value,
  set: (val: number) => {
    internalPageSize.value = val;
    emit("update:page-size", val);
    emit("size-change", val);
    emit("change", currentPageModel.value, val);
  }
});

// 计算总条数
const totalModel = computed(() => props.total ?? internalTotal.value);

// 获取数据
const fetchData = async () => {
  if (!props.fetchData) return;

  loading.value = true;
  try {
    const params: FetchParams = {
      page: currentPageModel.value,
      pageSize: pageSizeModel.value
    };
    const result = await props.fetchData(params);

    // 更新数据和总数
    internalData.value = result.items || [];
    internalTotal.value = result.total || 0;

    // 触发更新事件
    emit("update:data", internalData.value);
    emit("update:total", internalTotal.value);
  } catch (error) {
    console.error("分页数据获取失败:", error);
  } finally {
    loading.value = false;
  }
};

// 监听分页变化，自动请求数据
watch(
  [currentPageModel, pageSizeModel],
  ([newPage, newSize], [oldPage, oldSize]) => {
    if (!props.fetchData || !isInitialized.value) return;

    // 如果只是 pageSize 变化，且当前页不是第一页，先重置到第一页
    if (newSize !== oldSize && newPage !== 1) {
      nextTick(() => {
        currentPageModel.value = 1;
      });
      return;
    }

    // 其他情况直接请求
    fetchData();
  },
  { immediate: false }
);

// 处理页码变化
const handleCurrentChange = (page: number) => {
  currentPageModel.value = page;
};

// 处理每页条数变化
const handleSizeChange = (size: number) => {
  pageSizeModel.value = size;
  // 如果当前不是第一页，重置到第一页（watch 会自动处理）
  if (currentPageModel.value !== 1) {
    currentPageModel.value = 1;
  }
};

// 处理上一页点击
const handlePrevClick = (page: number) => {
  emit("prev-click", page);
};

// 处理下一页点击
const handleNextClick = (page: number) => {
  emit("next-click", page);
};

// 暴露刷新方法
const refresh = () => {
  fetchData();
};

// 暴露给外部使用
defineExpose({
  refresh,
  currentPage: currentPageModel,
  pageSize: pageSizeModel,
  total: totalModel,
  data: internalData,
  loading
});

// 自动加载
onMounted(async () => {
  if (props.autoLoad && props.fetchData) {
    await fetchData();
  }
  isInitialized.value = true;
});
</script>

<template>
  <el-pagination
    v-model:current-page="currentPageModel"
    v-model:page-size="pageSizeModel"
    :total="totalModel"
    :page-count="pageCount"
    :pager-count="pagerCount"
    :layout="layout"
    :page-sizes="pageSizes"
    :background="background"
    :size="size"
    :disabled="disabled"
    :hide-on-single-page="hideOnSinglePage"
    :prev-text="prevText"
    :next-text="nextText"
    @size-change="handleSizeChange"
    @current-change="handleCurrentChange"
    @prev-click="handlePrevClick"
    @next-click="handleNextClick"
  />
</template>
