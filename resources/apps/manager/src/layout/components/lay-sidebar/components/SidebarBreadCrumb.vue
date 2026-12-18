<script setup lang="ts">
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { ref, watch } from "vue";
import { findRouteByPath, getParentPaths } from "@/router/utils";
import { usePermissionStoreHook } from "@/store/modules/permission";
import type { RouteRecordRaw } from "vue-router";

withDefaults(defineProps<{ compact?: boolean }>(), { compact: false });

const route = useRoute();
const router = useRouter();
const { locale } = useI18n();
const permissionStore = usePermissionStoreHook();
const levelList = ref<RouteRecordRaw[]>([]);

/**
 * 面包屑以 wholeMenus 的层级为准（目录 → 页面）。
 * 动态菜单在 router.options.routes 里会被拍平成根级叶子，部分页面
 * route.matched 也只拿到拍平项；wholeMenus 保留了真实父子关系。
 * 本地路由（个人中心等）不在菜单里，再回落到 route.matched。
 */
const getBreadcrumb = (): void => {
  const menuRoutes = permissionStore.wholeMenus as unknown as RouteRecordRaw[];
  const parentPaths = route.name
    ? getParentPaths(route.name as string, menuRoutes, "name")
    : [];

  let matched: RouteRecordRaw[] = [];

  if (parentPaths.length) {
    parentPaths.forEach(path => {
      if (path === "/") return;
      const parent = findRouteByPath(path, menuRoutes);
      if (parent?.meta?.title) matched.push(parent);
    });
    const current = findRouteByPath(route.path, menuRoutes);
    if (current?.meta?.title) matched.push(current);
  } else {
    matched = route.matched.filter(
      item => item.path !== "/" && Boolean(item.meta?.title)
    ) as unknown as RouteRecordRaw[];
  }

  // 单页目录的父/子路由常共用同一标题，只保留一条
  levelList.value = matched.filter(
    (item, index, arr) =>
      index === 0 || item.meta?.title !== arr[index - 1].meta?.title
  );
};

// locale 变化后 meta.title 被就地重写（非响应式），需主动重算
watch(
  [() => route.fullPath, locale, () => permissionStore.wholeMenus],
  getBreadcrumb,
  { immediate: true }
);

const handleLink = item => {
  const { redirect, name, path } = item;
  if (redirect) {
    router.push(redirect as any);
  } else if (name) {
    router.push({ name });
  } else {
    router.push({ path });
  }
};
</script>

<template>
  <el-breadcrumb
    :class="
      compact ? 'leading-[32px]! select-none' : 'leading-[52px]! select-none'
    "
    separator="/"
  >
    <transition-group name="breadcrumb">
      <el-breadcrumb-item
        v-for="(item, index) in levelList"
        :key="item.path"
        class="inline! items-stretch!"
      >
        <span
          v-if="index === levelList.length - 1"
          class="breadcrumb-current"
          aria-current="page"
        >
          {{ item.meta.title }}
        </span>
        <a v-else @click.prevent="handleLink(item)">
          {{ item.meta.title }}
        </a>
      </el-breadcrumb-item>
    </transition-group>
  </el-breadcrumb>
</template>

<style scoped>
.breadcrumb-current {
  font-weight: 500;
  color: var(--axon-text);
  cursor: default;
}

:deep(.el-breadcrumb__inner),
:deep(.el-breadcrumb__inner a) {
  color: var(--axon-text-secondary);
  transition: color var(--axon-duration-fast) var(--axon-ease-out);
}

:deep(.el-breadcrumb__inner a:hover) {
  color: var(--el-color-primary);
}

:deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  font-weight: 500;
  color: var(--axon-text);
}
</style>
