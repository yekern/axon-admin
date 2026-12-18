<template>
  <div class="page-container">
    <!-- 页面标题：扁平化，不再用卡片包裹，减少首屏的盒子层级 -->
    <header class="page-header">
      <div class="page-header-main">
        <h2>{{ title }}</h2>
        <p v-if="desc" class="page-header-desc" :title="desc">{{ desc }}</p>
      </div>
      <slot name="header-extra" />
    </header>

    <!-- 筛选 + 内容共用一张表面，避免「标题卡 / 筛选卡 / 表格卡」三层嵌套 -->
    <div class="page-surface">
      <div v-if="$slots.filter" class="page-filter">
        <slot name="filter" />
      </div>
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
defineOptions({
  name: "PageLayout"
});

defineProps<{
  title: string;
  desc?: string;
}>();
</script>

<style scoped>
.page-container {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  min-height: 0;
}

.page-header {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  padding: 0 2px;
}

.page-header-main {
  display: flex;
  flex: 1;
  gap: 14px;
  align-items: baseline;
  min-width: 0;
}

.page-header h2 {
  flex: none;
  margin: 0;
  font-size: var(--axon-text-page);
  font-weight: 600;
  line-height: 1.35;
  color: var(--el-text-color-primary);
  letter-spacing: -0.015em;
}

.page-header p {
  display: -webkit-box;
  min-width: 0;
  max-width: min(820px, 64vw);
  margin: 0;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.page-surface {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  padding: 20px;
  background: var(--axon-surface);
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--axon-elevation-1);
}

.page-filter {
  padding-bottom: 14px;
  margin-bottom: 14px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

@media (width <= 760px) {
  .page-header {
    flex-direction: column;
    gap: 10px;
    align-items: flex-start;
  }

  .page-header-main {
    flex-direction: column;
    gap: 4px;
    width: 100%;
  }

  .page-header p {
    max-width: 100%;
  }

  .page-surface {
    padding: 14px;
  }
}
</style>
