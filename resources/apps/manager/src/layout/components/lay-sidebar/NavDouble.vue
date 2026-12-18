<script setup lang="ts">
import {
  computed,
  onBeforeUnmount,
  onMounted,
  ref,
  toRaw,
  watch,
  watchEffect
} from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { DArrowLeft, DArrowRight } from "@element-plus/icons-vue";
import { posix } from "path-browserify";
import { useNav } from "@/layout/hooks/useNav";
import { usePermissionStoreHook } from "@/store/modules/permission";
import { useRenderIcon } from "@/components/ReIcon/src/hooks";
import { findRouteByPath, getParentPaths } from "@/router/utils";
import { isAllEmpty, storageLocal, useGlobal } from "@pureadmin/utils";
import { responsiveStorageNameSpace } from "@/config";
import { emitter } from "@/utils/mitt";
import type { menuType } from "@/layout/types";
import LaySidebarItem from "./components/SidebarItem.vue";

const router = useRouter();
const { t } = useI18n();
const { $storage } = useGlobal<GlobalPropertiesApi>();
const { route, title, getLogo, backTopMenu, tooltipEffect } = useNav();

const showLogo = ref(
  storageLocal().getItem<StorageConfigs>(
    `${responsiveStorageNameSpace()}configure`
  )?.showLogo ?? true
);

const activeTopPath = ref("");

/** 双列侧栏的两个状态：收起二级栏 / 固定（不随 hover 自动收起）。 */
const pinned = ref($storage.configure?.doublePinned ?? true);
const collapsed = ref($storage.configure?.doubleCollapsed ?? false);
const hovering = ref(false);

const wholeMenus = computed(() => usePermissionStoreHook().wholeMenus);

const activeTop = computed(() => {
  const path = activeTopPath.value || wholeMenus.value[0]?.path;
  return (
    (findRouteByPath(path, wholeMenus.value) as menuType) ||
    (wholeMenus.value[0] as menuType)
  );
});

const secondaryItems = computed<menuType[]>(() => {
  const top = activeTop.value;
  if (!top) return [];
  const items = top.children?.length ? top.children : [top];
  const fallbackIcon = top.meta?.icon;
  if (!fallbackIcon) return items;
  // 单页目录(如本地路由 首页 → /welcome)的子路由常不带图标,
  // 二级栏回落到一级菜单图标,避免双列下只剩一行无图标的文字。
  return items.map(item =>
    item.meta?.icon
      ? item
      : { ...item, meta: { ...item.meta, icon: fallbackIcon } }
  );
});

const activeMenu = computed(() =>
  !isAllEmpty(route.meta?.activePath) ? route.meta.activePath : route.path
);

const loading = computed(() => wholeMenus.value.length === 0);

/** 固定时二级栏常驻；取消固定后仅 hover 展开，内容区始终按 80px 计算。 */
const showSecondary = computed(
  () => !collapsed.value && (pinned.value || hovering.value)
);
const contentOffset = computed(() =>
  pinned.value && !collapsed.value ? 296 : 80
);

watchEffect(() => {
  document.body.style.setProperty(
    "--axon-double-offset",
    `${contentOffset.value}px`
  );
});

function persistSidebarState() {
  const configure = $storage.configure;
  if (!configure) return;
  $storage.configure = {
    ...configure,
    doublePinned: pinned.value,
    doubleCollapsed: collapsed.value
  };
}

function toggleCollapse() {
  collapsed.value = !collapsed.value;
  hovering.value = false;
  persistSidebarState();
}

function togglePin() {
  pinned.value = !pinned.value;
  if (pinned.value) collapsed.value = false;
  hovering.value = false;
  persistSidebarState();
}

function expandFromPrimary() {
  pinned.value = true;
  collapsed.value = false;
  hovering.value = false;
  persistSidebarState();
}

function onSidebarEnter() {
  if (!pinned.value) hovering.value = true;
}

function onSidebarLeave() {
  hovering.value = false;
}

function currentTopPath(): string {
  const parents = getParentPaths(route.path, wholeMenus.value);
  return parents[0] || route.path;
}

function syncActiveTop() {
  const path = currentTopPath();
  const hit = findRouteByPath(path, wholeMenus.value);
  if (hit) activeTopPath.value = path;
  else activeTopPath.value = wholeMenus.value[0]?.path || "";
}

watch(
  () => [route.path, wholeMenus.value],
  () => syncActiveTop(),
  { immediate: true }
);

function isUnder(path: string, base: string) {
  if (!base) return false;
  return path === base || path.startsWith(`${base.replace(/\/$/, "")}/`);
}

/** 顶层目录取第一个叶子路由；顶层叶子则用自身 redirect/path。 */
function firstLeafPath(item: menuType): string {
  let node: any = item;
  let path = item.path || "";
  while (node.children?.length) {
    node = node.children[0];
    path = node.path?.startsWith("/")
      ? node.path
      : posix.resolve(path, node.path || "");
  }
  return node.redirect || path;
}

function selectTop(item: menuType) {
  activeTopPath.value = item.path || "";
  if (!item.path || isUnder(route.path, item.path)) return;
  const target = firstLeafPath(item);
  if (target) router.push(target);
}

const primaryIcon = (item: menuType) => {
  const icon = toRaw(item.meta?.icon);
  return icon ? useRenderIcon(icon) : null;
};

onMounted(() => {
  emitter.on("logoChange", key => {
    showLogo.value = key;
  });
});

onBeforeUnmount(() => {
  emitter.off("logoChange");
});
</script>

<template>
  <aside
    v-loading="loading"
    class="sidebar-container double-sidebar"
    :style="{ width: showSecondary ? '296px' : '80px' }"
    @mouseenter="onSidebarEnter"
    @mouseleave="onSidebarLeave"
  >
    <div class="double-sidebar__primary">
      <button
        v-if="showLogo"
        type="button"
        class="double-logo"
        :title="title"
        @click="backTopMenu"
      >
        <img :src="getLogo()" alt="logo" />
      </button>
      <div v-else class="double-logo is-empty" />
      <div class="double-primary-scroll">
        <button
          v-for="item in wholeMenus"
          :key="item.path"
          v-tippy="{
            content: item.meta?.title || item.path,
            placement: 'right',
            zIndex: 41000
          }"
          type="button"
          class="double-primary-item"
          :aria-label="item.meta?.title || item.path"
          :class="{ 'is-active': activeTop?.path === item.path }"
          @click="selectTop(item as menuType)"
        >
          <span
            v-if="primaryIcon(item as menuType)"
            class="double-primary-icon"
          >
            <component :is="primaryIcon(item as menuType)" />
          </span>
          <span v-else class="double-primary-fallback">
            {{ (item.meta?.title || item.path || "?").slice(0, 1) }}
          </span>
          <span class="double-primary-label">{{
            item.meta?.title || item.path
          }}</span>
        </button>
      </div>
      <div v-if="!showSecondary" class="double-primary-footer">
        <button
          type="button"
          class="double-control"
          :title="t('framework.setting.doubleExpand')"
          :aria-label="t('framework.setting.doubleExpand')"
          @click="expandFromPrimary"
        >
          <el-icon><DArrowRight /></el-icon>
        </button>
      </div>
    </div>

    <div v-show="showSecondary" class="double-sidebar__secondary">
      <div v-if="showLogo" class="double-secondary-header">
        <span class="double-secondary-title" :title="title">{{ title }}</span>
      </div>
      <el-scrollbar class="double-secondary-scroll">
        <!-- key 只随顶层菜单变：同一顶层板块内切换路由不应重挂二级栏，
             否则 el-menu 会重建，展开项与滚动位置闪一下（三级菜单点击时最明显）。 -->
        <el-menu
          :key="activeTop?.path || ''"
          :default-active="activeMenu"
          :unique-opened="true"
          :collapse="false"
          :popper-effect="tooltipEffect"
          class="double-secondary-menu"
        >
          <LaySidebarItem
            v-for="item in secondaryItems"
            :key="item.path"
            :item="item"
            :base-path="item.path || activeTop?.path || ''"
          />
        </el-menu>
      </el-scrollbar>
      <div class="double-secondary-footer">
        <button
          type="button"
          class="double-control"
          :title="t('framework.setting.doubleCollapse')"
          :aria-label="t('framework.setting.doubleCollapse')"
          @click="toggleCollapse"
        >
          <el-icon><DArrowLeft /></el-icon>
        </button>
        <button
          type="button"
          class="double-control"
          :class="{ 'is-active': pinned }"
          :title="
            t(
              pinned
                ? 'framework.setting.doubleUnpin'
                : 'framework.setting.doublePin'
            )
          "
          :aria-label="
            t(
              pinned
                ? 'framework.setting.doubleUnpin'
                : 'framework.setting.doublePin'
            )
          "
          @click="togglePin"
        >
          <svg
            class="double-pin-icon"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.7"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path
              d="M12 17v5M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"
            />
            <line v-if="!pinned" x1="3" y1="3" x2="21" y2="21" />
          </svg>
        </button>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.double-sidebar {
  position: fixed;
  top: 0;
  bottom: 0;
  left: 0;
  z-index: 1001;
  display: flex;
  width: 296px;
  height: 100%;
  overflow: hidden;
  background: var(--pure-theme-sub-menu-bg, var(--el-bg-color-overlay));
  border-right: 1px solid var(--axon-nav-border, var(--axon-border));
  transition: width var(--pure-transition-duration);
}

.double-sidebar__primary {
  display: flex;
  flex: 0 0 80px;
  flex-direction: column;
  align-items: center;
  overflow: hidden;
  background: var(--pure-theme-menu-bg);
  border-right: 1px solid var(--axon-nav-border, var(--axon-border));
}

.double-logo {
  display: flex;
  flex: 0 0 56px;
  align-items: center;
  justify-content: center;
  width: 100%;
  padding: 0;
  cursor: pointer;
  background: transparent;
  border: 0;

  img {
    width: 28px;
    height: 28px;
    object-fit: contain;
    border-radius: var(--axon-radius-sm, 8px);
  }

  &.is-empty {
    cursor: default;
  }
}

.double-primary-scroll {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 8px;
  width: 100%;
  min-height: 0;
  padding: 4px 6px 12px;
  overflow: hidden auto;
}

.double-primary-item {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 3px;
  align-items: center;
  justify-content: center;
  width: 68px;
  min-height: 52px;
  padding: 6px 2px;
  margin: 0 auto;
  font: inherit;
  font-weight: 500;
  color: var(--pure-theme-menu-text);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-radius: var(--axon-radius-base, 8px);
  transition:
    color var(--axon-duration-fast) var(--axon-ease-out),
    background-color var(--axon-duration-fast) var(--axon-ease-out);

  &:hover {
    color: var(--pure-theme-menu-title-hover);
    background: var(--pure-theme-menu-hover);
  }

  &.is-active {
    color: var(--axon-on-primary);
    background: var(--el-color-primary);
    box-shadow: 0 6px 14px -10px var(--el-color-primary);
  }

  &.is-active .double-primary-label {
    font-weight: 600;
    color: var(--axon-on-primary);
  }
}

.double-primary-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  font-size: 22px;
  line-height: 0;

  :deep(svg) {
    width: 1em;
    height: 1em;
  }
}

.double-primary-fallback {
  font-size: 15px;
  font-weight: 600;
  line-height: 22px;
}

.double-primary-label {
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 13px;
  line-height: 1.2;
  color: inherit;
  text-align: center;
  white-space: nowrap;
}

.double-sidebar__secondary {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  background: var(--pure-theme-sub-menu-bg, var(--el-bg-color-overlay));
}

.double-secondary-header {
  display: flex;
  flex: 0 0 56px;
  align-items: center;
  height: 56px;
  padding: 0 18px;
  overflow: hidden;
}

.double-secondary-title {
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--pure-theme-menu-title-hover);
  white-space: nowrap;
}

.double-primary-footer,
.double-secondary-footer {
  display: flex;
  flex: 0 0 44px;
  align-items: center;
  height: 44px;
  border-top: 1px solid var(--axon-nav-border, var(--axon-border));
}

.double-primary-footer {
  justify-content: center;
}

.double-secondary-footer {
  justify-content: space-between;
  padding: 0 8px;
}

.double-control {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  padding: 0;
  color: var(--pure-theme-menu-text);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-radius: var(--axon-radius-base, 8px);
  transition:
    color var(--axon-duration-fast) var(--axon-ease-out),
    background-color var(--axon-duration-fast) var(--axon-ease-out);

  :deep(.el-icon) {
    font-size: 16px;
  }

  .double-pin-icon {
    width: 16px;
    height: 16px;
  }

  &:hover {
    color: var(--pure-theme-menu-title-hover);
    background: var(--pure-theme-menu-hover);
  }

  &.is-active {
    color: var(--pure-theme-sub-menu-active-text);
    background: color-mix(in srgb, var(--el-color-primary) 18%, transparent);
  }
}

.double-secondary-scroll {
  flex: 1;
  min-height: 0;
  padding: 8px 6px;
}

.double-secondary-menu {
  --el-menu-text-color: var(--pure-theme-menu-text);
  --el-menu-hover-text-color: var(--pure-theme-menu-title-hover);
  --el-menu-bg-color: transparent;
  --el-menu-hover-bg-color: var(--pure-theme-menu-hover);
  --el-menu-active-color: var(--pure-theme-sub-menu-active-text);

  height: 100%;
  background: transparent;
  border: 0;

  :deep(.el-menu-item),
  :deep(.el-sub-menu__title) {
    height: 42px;
    margin: 2px 0;
    font-size: var(--menu-font-size, 15px);
    font-weight: 500;
    color: var(--pure-theme-menu-text);
    border-radius: var(--axon-radius-base, 8px);
  }

  :deep(.el-menu-item:hover),
  :deep(.el-sub-menu__title:hover) {
    color: var(--pure-theme-menu-title-hover);
    background: var(--pure-theme-menu-hover);
  }

  :deep(.el-menu--inline) {
    background: transparent;
  }

  /* 双列二级栏统一用自己的 active 背景+左内阴影；禁掉全局嵌套菜单的
     第二套 ::before/::after 标识，避免三级 active 出现双竖条。 */
  :deep(.el-menu-item.is-active.nest-menu)::before,
  :deep(.el-menu-item.is-active.nest-menu)::after {
    content: none;
  }

  /* Element Plus 图标组件不带 width/height 属性,菜单里又是裸 svg(非 el-icon);
     不显式给尺寸时二级栏只有带内联宽高的 iconify 图标(如 carbon:*)可见。 */
  :deep(.sub-menu-icon) {
    flex: 0 0 16px;
    width: 16px;
    height: 16px;
    font-size: 16px;

    svg {
      width: 1em;
      height: 1em;
    }
  }

  :deep(.el-menu-item.is-active),
  :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
    color: var(--pure-theme-sub-menu-active-text) !important;
    background: color-mix(
      in srgb,
      var(--el-color-primary) 12%,
      transparent
    ) !important;
    box-shadow: inset 3px 0 0 var(--el-color-primary);
  }

  :deep(.el-menu-item.is-active) {
    font-weight: 600;
  }
}

@media (width <= 760px) {
  .double-sidebar {
    display: none;
  }
}
</style>
