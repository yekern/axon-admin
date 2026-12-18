<script setup lang="ts">
import LaySidebarBreadCrumb from "./SidebarBreadCrumb.vue";
</script>

<template>
  <div class="breadcrumb-bar">
    <LaySidebarBreadCrumb compact />
  </div>
</template>

<style scoped lang="scss">
/* 水平/混合布局：顶部一级菜单下方的紧凑面包屑条（32px，不计入菜单高度） */
.breadcrumb-bar {
  display: flex;
  flex: 0 0 32px;
  align-items: center;
  height: 32px;
  padding: 0 24px;
  overflow: hidden;
  background: var(--axon-surface);
  border-bottom: 1px solid var(--axon-border);

  :deep(.el-breadcrumb) {
    font-size: 13px;
    line-height: 32px !important;
  }

  :deep(.el-breadcrumb__inner),
  :deep(.el-breadcrumb__inner a) {
    font-weight: 400;
    color: var(--axon-text-secondary);
  }

  :deep(.el-breadcrumb__inner a:hover) {
    color: var(--el-color-primary);
  }

  :deep(.el-breadcrumb__separator) {
    margin: 0 6px;
    color: var(--axon-text-tertiary);
  }

  :deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
    font-weight: 500;
    color: var(--axon-text);
  }
}

@media (width <= 760px) {
  .breadcrumb-bar {
    padding: 0 16px;
  }
}
</style>
