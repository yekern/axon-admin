<template>
  <div class="table-bar">
    <div class="table-bar-toolbar">
      <div class="table-bar-leading">
        <span class="table-bar-title">{{ title }}</span>
        <slot name="left" />
      </div>
      <div class="table-bar-actions">
        <el-button-group>
          <slot name="buttons" />
          <el-button :icon="RefreshRight" @click="$emit('refresh')">{{
            $t("tableBar.refresh")
          }}</el-button>
        </el-button-group>
      </div>
    </div>
    <slot />
  </div>
</template>

<script setup lang="ts">
defineOptions({ name: "TableBar" });

defineProps<{ title: string }>();
defineEmits<{ refresh: [] }>();
import { RefreshRight } from "@element-plus/icons-vue";
</script>

<style scoped>
.table-bar-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 14px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--axon-border);
}

.table-bar-leading {
  display: flex;
  gap: 16px;
  align-items: center;
}

.table-bar-title {
  font-size: var(--axon-text-section);
  font-weight: 600;
  color: var(--axon-text);
  letter-spacing: -0.01em;
}

.table-bar-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

@media (width <= 760px) {
  .table-bar-toolbar {
    flex-wrap: wrap;
    gap: 10px;
  }

  .table-bar-leading {
    flex-wrap: wrap;
    width: 100%;
  }

  .table-bar-actions {
    justify-content: flex-end;
    width: 100%;
  }
}
</style>
