<script setup lang="ts">
import { computed } from "vue";
import { PureTableBar } from "@/components/RePureTableBar";
import { PureTable, type TableColumns } from "@pureadmin/table";
import { deviceDetection } from "@pureadmin/utils";

defineOptions({ name: "PureDataTable" });

defineEmits<{
  "page-size-change": [val: number];
  "page-current-change": [val: number];
  "selection-change": [val: any];
  refresh: [];
}>();

const props = withDefaults(
  defineProps<{
    title?: string;
    columns: TableColumns[];
    data: any[];
    loading?: boolean;
    pagination?: Record<string, any>;
    tableLayout?: "fixed" | "auto";
    adaptive?: boolean;
    border?: boolean;
    stripe?: boolean;
  }>(),
  {
    loading: false,
    tableLayout: "fixed",
    adaptive: true,
    border: false,
    stripe: false
  }
);

const isMobile = computed(() => {
  try {
    return deviceDetection();
  } catch {
    return false;
  }
});

const paginationComputed = computed(() => ({
  pageSize: 10,
  pageSizes: [10, 20, 50, 100],
  ...(props.pagination || {}),
  background: true,
  layout: isMobile.value
    ? "prev, pager, next"
    : "total, sizes, prev, pager, next, jumper"
}));
</script>

<template>
  <PureTableBar :title="title" :columns="columns" @refresh="$emit('refresh')">
    <template v-if="$slots.buttons" #buttons>
      <el-button-group>
        <slot name="buttons" />
      </el-button-group>
    </template>

    <template #default="{ size, dynamicColumns }">
      <PureTable
        row-key="id"
        :adaptive="adaptive"
        :adaptiveConfig="{ offsetBottom: 108 }"
        align-whole="left"
        :table-layout="tableLayout"
        :border="border"
        :stripe="stripe"
        :loading="loading"
        :size="size"
        :data="data"
        :columns="dynamicColumns"
        :pagination="{ ...paginationComputed, size }"
        :header-cell-style="{
          background: 'var(--axon-surface-muted)',
          color: 'var(--axon-text-secondary)',
          fontWeight: '500'
        }"
        @page-size-change="(v: number) => $emit('page-size-change', v)"
        @page-current-change="(v: number) => $emit('page-current-change', v)"
        @selection-change="(v: any) => $emit('selection-change', v)"
      >
        <template
          v-for="name in Object.keys($slots).filter(k => k !== 'buttons')"
          :key="name"
          #[name]="scope"
        >
          <slot :name="name" v-bind="{ ...(scope || {}), size }" />
        </template>
      </PureTable>
    </template>
  </PureTableBar>
</template>
