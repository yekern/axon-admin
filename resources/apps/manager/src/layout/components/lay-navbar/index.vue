<script setup lang="ts">
import { useNav } from "@/layout/hooks/useNav";
import HeaderActions from "../HeaderActions/index.vue";
import LayNavMix from "../lay-sidebar/NavMix.vue";
import LaySidebarBreadCrumb from "../lay-sidebar/components/SidebarBreadCrumb.vue";
import LaySidebarTopCollapse from "../lay-sidebar/components/SidebarTopCollapse.vue";

const { layout, device, pureApp, toggleSideBar } = useNav();
</script>

<template>
  <div class="navbar">
    <LaySidebarTopCollapse
      v-if="device === 'mobile'"
      class="hamburger-container"
      :is-active="pureApp.sidebar.opened"
      @toggleClick="toggleSideBar"
    />

    <LaySidebarBreadCrumb
      v-if="layout !== 'mix' && device !== 'mobile'"
      class="breadcrumb-container"
    />

    <LayNavMix v-if="layout === 'mix'" />

    <div
      v-if="layout === 'vertical' || layout === 'double'"
      class="vertical-header-right"
    >
      <HeaderActions />
    </div>
  </div>
</template>

<style lang="scss" scoped>
.navbar {
  width: 100%;
  height: 52px;
  overflow: hidden;
  background: var(--axon-surface);
  border-bottom: 1px solid var(--axon-border);

  .hamburger-container {
    float: left;
    height: 100%;
    line-height: 52px;
    cursor: pointer;
  }

  .vertical-header-right {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    min-width: 280px;
    height: 52px;
    color: var(--axon-text);
  }

  .breadcrumb-container {
    float: left;
    margin-left: 16px;
  }
}
</style>
