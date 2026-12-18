<template>
  <div class="data-table">
    <el-table
      v-loading="loading"
      v-bind="$attrs"
      :data="data"
      :empty-text="emptyText"
      class="axon-data-table"
    >
      <slot />
      <template v-if="$slots.empty" #empty>
        <slot name="empty" />
      </template>
      <template v-else #empty>
        <div class="data-table-empty">
          <el-icon><Box /></el-icon>
          <span>{{ emptyText || t("common.empty") }}</span>
        </div>
      </template>
      <template v-if="$slots.append" #append>
        <slot name="append" />
      </template>
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { Box } from "@element-plus/icons-vue";
import { useI18n } from "vue-i18n";

defineOptions({ name: "DataTable", inheritAttrs: false });

withDefaults(
  defineProps<{
    data: any[];
    loading?: boolean;
    emptyText?: string;
  }>(),
  { loading: false, emptyText: "" }
);

const { t } = useI18n();
</script>

<style scoped>
.data-table {
  width: 100%;
  min-width: 0;
}

.data-table-empty {
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: center;
  padding: 28px 0;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.data-table-empty .el-icon {
  font-size: 30px;
  color: var(--el-text-color-placeholder);
}
</style>
