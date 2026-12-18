<script setup lang="ts">
import { ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import { IconifyIconOffline, IconifyIconOnline } from "@/components/ReIcon";

defineOptions({
  name: "IconSelecter"
});

const { t } = useI18n();

interface Props {
  modelValue?: string; // v-model 绑定的图标名称
  placeholder?: string; // 输入框占位符
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: "",
  placeholder: ""
});

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

// 弹窗显示状态
const dialogVisible = ref(false);

// 图标分类
const iconCategories = computed(() => [
  { label: t("iconSelecter.all"), value: "all" },
  { label: "Element Plus", value: "ep" },
  { label: "FontAwesome", value: "fa" },
  { label: "Remix Icon", value: "ri" },
  { label: "Material Design", value: "mdi" },
  { label: "Carbon", value: "carbon" },
  { label: "Heroicons", value: "heroicons" },
  { label: "Ant Design", value: "ant-design" }
]);

// 当前选中的分类
const activeCategory = ref("all");

// 常用图标列表（扩展更多图标集）
const iconList = [
  // ========== FontAwesome 图标 ==========
  // Solid 图标
  "fa-solid:home",
  "fa-solid:user",
  "fa-solid:users",
  "fa-solid:cog",
  "fa-solid:cogs",
  "fa-solid:file",
  "fa-solid:file-alt",
  "fa-solid:folder",
  "fa-solid:folder-open",
  "fa-solid:edit",
  "fa-solid:trash",
  "fa-solid:trash-alt",
  "fa-solid:search",
  "fa-solid:plus",
  "fa-solid:minus",
  "fa-solid:times",
  "fa-solid:check",
  "fa-solid:exclamation-triangle",
  "fa-solid:info-circle",
  "fa-solid:check-circle",
  "fa-solid:times-circle",
  "fa-solid:arrow-left",
  "fa-solid:arrow-right",
  "fa-solid:arrow-up",
  "fa-solid:arrow-down",
  "fa-solid:sync",
  "fa-solid:download",
  "fa-solid:upload",
  "fa-solid:eye",
  "fa-solid:eye-slash",
  "fa-solid:lock",
  "fa-solid:unlock",
  "fa-solid:key",
  "fa-solid:comment",
  "fa-solid:comments",
  "fa-solid:bell",
  "fa-solid:star",
  "fa-solid:share",
  "fa-solid:link",
  "fa-solid:copy",
  "fa-solid:expand",
  "fa-solid:compress",
  "fa-solid:calendar",
  "fa-solid:clock",
  "fa-solid:map-marker-alt",
  "fa-solid:phone",
  "fa-solid:envelope",
  "fa-solid:wrench",
  "fa-solid:chart-bar",
  "fa-solid:chart-pie",
  "fa-solid:table",
  "fa-solid:list",
  "fa-solid:filter",
  "fa-solid:sort",
  "fa-solid:ellipsis-h",
  "fa-solid:question-circle",
  "fa-solid:image",
  "fa-solid:images",
  "fa-solid:camera",
  "fa-solid:video",
  "fa-solid:music",
  "fa-solid:heart",
  "fa-solid:bookmark",
  "fa-solid:tag",
  "fa-solid:tags",
  "fa-solid:shopping-cart",
  "fa-solid:credit-card",
  "fa-solid:dollar-sign",
  "fa-solid:percent",
  "fa-solid:database",
  "fa-solid:server",
  "fa-solid:cloud",
  "fa-solid:shield-alt",
  "fa-solid:user-shield",
  "fa-solid:user-cog",
  "fa-solid:user-plus",
  "fa-solid:user-minus",
  "fa-solid:user-check",
  "fa-solid:user-times",
  "fa-solid:sitemap",
  "fa-solid:project-diagram",
  "fa-solid:layer-group",
  "fa-solid:cubes",
  "fa-solid:cube",
  "fa-solid:th",
  "fa-solid:th-large",
  "fa-solid:th-list",
  "fa-solid:bars",
  "fa-solid:grip-horizontal",
  "fa-solid:grip-vertical",
  "fa-solid:palette",
  "fa-solid:paint-brush",
  "fa-solid:magic",
  "fa-solid:sliders-h",
  "fa-solid:tasks",
  "fa-solid:clipboard",
  "fa-solid:clipboard-list",
  "fa-solid:clipboard-check",
  "fa-solid:file-pdf",
  "fa-solid:file-word",
  "fa-solid:file-excel",
  "fa-solid:file-powerpoint",
  "fa-solid:file-image",
  "fa-solid:file-video",
  "fa-solid:file-audio",
  "fa-solid:file-code",
  "fa-solid:file-archive",
  "fa-solid:file-download",
  "fa-solid:file-upload",
  "fa-solid:file-import",
  "fa-solid:file-export",
  // Regular 图标
  "fa-regular:user",
  "fa-regular:file",
  "fa-regular:file-alt",
  "fa-regular:folder",
  "fa-regular:folder-open",
  "fa-regular:edit",
  "fa-regular:trash-alt",
  "fa-regular:eye",
  "fa-regular:eye-slash",
  "fa-regular:comment",
  "fa-regular:comments",
  "fa-regular:bell",
  "fa-regular:star",
  "fa-regular:heart",
  "fa-regular:bookmark",
  "fa-regular:calendar",
  "fa-regular:clock",
  "fa-regular:envelope",
  "fa-regular:image",
  "fa-regular:images",
  "fa-regular:check-circle",
  "fa-regular:times-circle",
  "fa-regular:question-circle",
  "fa-regular:clipboard",
  "fa-regular:copy",
  // Brands 图标
  "fa-brands:github",
  "fa-brands:gitlab",
  "fa-brands:bitbucket",
  "fa-brands:google",
  "fa-brands:facebook",
  "fa-brands:twitter",
  "fa-brands:instagram",
  "fa-brands:linkedin",
  "fa-brands:youtube",
  "fa-brands:weixin",
  "fa-brands:qq",
  "fa-brands:weibo",
  "fa-brands:alipay",
  "fa-brands:apple",
  "fa-brands:android",
  "fa-brands:windows",
  "fa-brands:linux",
  "fa-brands:docker",
  "fa-brands:aws",
  "fa-brands:vuejs",
  "fa-brands:react",
  "fa-brands:angular",
  "fa-brands:node-js",
  "fa-brands:npm",
  "fa-brands:python",
  "fa-brands:java",
  "fa-brands:php",
  "fa-brands:html5",
  "fa-brands:css3-alt",
  "fa-brands:js",
  "fa-brands:sass",
  "fa-brands:less",
  "fa-brands:bootstrap",
  "fa-brands:wordpress",
  "fa-brands:chrome",
  "fa-brands:firefox",
  "fa-brands:safari",
  "fa-brands:edge",
  "fa-brands:slack",
  "fa-brands:trello",
  "fa-brands:jira",
  "fa-brands:confluence",
  // ======================================

  // Element Plus 图标
  "ep:menu",
  "ep:home-filled",
  "ep:user",
  "ep:setting",
  "ep:document",
  "ep:folder",
  "ep:folder-opened",
  "ep:files",
  "ep:tickets",
  "ep:document-copy",
  "ep:edit",
  "ep:delete",
  "ep:search",
  "ep:plus",
  "ep:minus",
  "ep:close",
  "ep:check",
  "ep:warning",
  "ep:info-filled",
  "ep:success-filled",
  "ep:circle-check",
  "ep:circle-close",
  "ep:arrow-left",
  "ep:arrow-right",
  "ep:arrow-up",
  "ep:arrow-down",
  "ep:refresh",
  "ep:refresh-right",
  "ep:refresh-left",
  "ep:download",
  "ep:upload",
  "ep:view",
  "ep:hide",
  "ep:lock",
  "ep:unlock",
  "ep:key",
  "ep:message",
  "ep:bell",
  "ep:star",
  "ep:share",
  "ep:link",
  "ep:copy-document",
  "ep:full-screen",
  "ep:zoom-in",
  "ep:zoom-out",
  "ep:calendar",
  "ep:time",
  "ep:location",
  "ep:phone",
  "ep:email",
  "ep:chat-line-round",
  "ep:tools",
  "ep:operation",
  "ep:data-line",
  "ep:pie-chart",
  "ep:histogram",
  "ep:grid",
  "ep:list",
  "ep:filter",
  "ep:sort",
  "ep:more",
  "ep:more-filled",
  "ep:question-filled",
  "ep:info",
  "ep:success",
  "ep:warning-filled",
  "ep:error",
  // 针对常用菜单的图标
  "ep:key", // 权限管理
  "ep:menu", // 菜单管理
  "ep:user", // 用户管理/角色管理
  "ep:document", // 内容管理/文章管理
  "ep:folder", // 分类管理
  "ep:tickets", // Tag管理
  "ep:collection-tag",
  "ep:price-tag",
  // Remix Icon
  "ri:menu-line",
  "ri:home-line",
  "ri:user-line",
  "ri:settings-line",
  "ri:file-line",
  "ri:folder-line",
  "ri:folder-open-line",
  "ri:file-list-line",
  "ri:file-edit-line",
  "ri:delete-bin-line",
  "ri:search-line",
  "ri:add-line",
  "ri:subtract-line",
  "ri:close-line",
  "ri:check-line",
  "ri:alert-line",
  "ri:information-line",
  "ri:check-circle-line",
  "ri:close-circle-line",
  "ri:arrow-left-line",
  "ri:arrow-right-line",
  "ri:arrow-up-line",
  "ri:arrow-down-line",
  "ri:refresh-line",
  "ri:download-line",
  "ri:upload-line",
  "ri:eye-line",
  "ri:eye-off-line",
  "ri:lock-line",
  "ri:lock-unlock-line",
  "ri:key-line",
  "ri:message-line",
  "ri:notification-line",
  "ri:star-line",
  "ri:share-line",
  "ri:link-line",
  "ri:file-copy-line",
  "ri:fullscreen-line",
  "ri:zoom-in-line",
  "ri:zoom-out-line",
  "ri:calendar-line",
  "ri:time-line",
  "ri:map-pin-line",
  "ri:phone-line",
  "ri:mail-line",
  "ri:chat-1-line",
  "ri:tools-line",
  "ri:bar-chart-line",
  "ri:pie-chart-line",
  "ri:table-line",
  "ri:list-check",
  "ri:filter-line",
  "ri:sort-asc",
  "ri:more-line",
  "ri:question-line",
  "ri:information-line",
  "ri:check-line",
  "ri:error-warning-line",
  // 针对常用菜单的图标
  "ri:key-line", // 权限管理
  "ri:menu-line", // 菜单管理
  "ri:user-line", // 用户管理
  "ri:user-settings-line", // 角色管理
  "ri:file-list-line", // 内容管理
  "ri:article-line", // 文章管理
  "ri:folder-line", // 分类管理
  "ri:price-tag-line", // Tag管理
  "ri:price-tag-3-line",
  // Material Design Icons
  "mdi:home",
  "mdi:account",
  "mdi:cog",
  "mdi:file-document",
  "mdi:folder",
  "mdi:folder-open",
  "mdi:file-edit",
  "mdi:delete",
  "mdi:magnify",
  "mdi:plus",
  "mdi:minus",
  "mdi:close",
  "mdi:check",
  "mdi:alert",
  "mdi:information",
  "mdi:check-circle",
  "mdi:close-circle",
  "mdi:arrow-left",
  "mdi:arrow-right",
  "mdi:arrow-up",
  "mdi:arrow-down",
  "mdi:refresh",
  "mdi:download",
  "mdi:upload",
  "mdi:eye",
  "mdi:eye-off",
  "mdi:lock",
  "mdi:lock-open",
  "mdi:key",
  "mdi:message",
  "mdi:bell",
  "mdi:star",
  "mdi:share",
  "mdi:link",
  "mdi:content-copy",
  "mdi:fullscreen",
  "mdi:zoom-in",
  "mdi:zoom-out",
  "mdi:calendar",
  "mdi:clock",
  "mdi:map-marker",
  "mdi:phone",
  "mdi:email",
  "mdi:chat",
  "mdi:wrench",
  "mdi:chart-bar",
  "mdi:chart-pie",
  "mdi:table",
  "mdi:view-list",
  "mdi:filter",
  "mdi:sort",
  "mdi:dots-horizontal",
  "mdi:help-circle",
  "mdi:check-circle",
  "mdi:alert-circle",
  // 针对常用菜单的图标
  "mdi:key", // 权限管理
  "mdi:menu", // 菜单管理
  "mdi:account-group", // 角色管理
  "mdi:account-multiple", // 用户管理
  "mdi:file-document-multiple", // 内容管理
  "mdi:newspaper", // 文章管理
  "mdi:folder-multiple", // 分类管理
  "mdi:tag-multiple", // Tag管理
  // Carbon Icons
  "carbon:home",
  "carbon:user",
  "carbon:settings",
  "carbon:document",
  "carbon:folder",
  "carbon:folder-open",
  "carbon:edit",
  "carbon:delete",
  "carbon:search",
  "carbon:add",
  "carbon:subtract",
  "carbon:close",
  "carbon:checkmark",
  "carbon:warning",
  "carbon:information",
  "carbon:checkmark-filled",
  "carbon:close-filled",
  "carbon:arrow-left",
  "carbon:arrow-right",
  "carbon:arrow-up",
  "carbon:arrow-down",
  "carbon:renew",
  "carbon:download",
  "carbon:upload",
  "carbon:view",
  "carbon:view-off",
  "carbon:locked",
  "carbon:unlocked",
  "carbon:key",
  "carbon:chat",
  "carbon:notification",
  "carbon:star",
  "carbon:share",
  "carbon:link",
  "carbon:copy",
  "carbon:maximize",
  "carbon:zoom-in",
  "carbon:zoom-out",
  "carbon:calendar",
  "carbon:time",
  "carbon:location",
  "carbon:phone",
  "carbon:email",
  "carbon:tools",
  "carbon:chart-bar",
  "carbon:chart-pie",
  "carbon:table",
  "carbon:list",
  "carbon:filter",
  "carbon:sort",
  "carbon:overflow-menu-horizontal",
  "carbon:help",
  "carbon:checkmark-filled",
  "carbon:error-filled",
  // 针对常用菜单的图标
  "carbon:key", // 权限管理
  "carbon:menu", // 菜单管理
  "carbon:user-role", // 角色管理
  "carbon:user-multiple", // 用户管理
  "carbon:document", // 内容管理
  "carbon:article", // 文章管理
  "carbon:folder", // 分类管理
  "carbon:tag", // Tag管理
  // Heroicons
  "heroicons:home",
  "heroicons:user",
  "heroicons:cog-6-tooth",
  "heroicons:document",
  "heroicons:folder",
  "heroicons:folder-open",
  "heroicons:pencil",
  "heroicons:trash",
  "heroicons:magnifying-glass",
  "heroicons:plus",
  "heroicons:minus",
  "heroicons:x-mark",
  "heroicons:check",
  "heroicons:exclamation-triangle",
  "heroicons:information-circle",
  "heroicons:check-circle",
  "heroicons:x-circle",
  "heroicons:arrow-left",
  "heroicons:arrow-right",
  "heroicons:arrow-up",
  "heroicons:arrow-down",
  "heroicons:arrow-path",
  "heroicons:arrow-down-tray",
  "heroicons:arrow-up-tray",
  "heroicons:eye",
  "heroicons:eye-slash",
  "heroicons:lock-closed",
  "heroicons:lock-open",
  "heroicons:key",
  "heroicons:chat-bubble-left",
  "heroicons:bell",
  "heroicons:star",
  "heroicons:share",
  "heroicons:link",
  "heroicons:document-duplicate",
  "heroicons:arrows-pointing-out",
  "heroicons:magnifying-glass-plus",
  "heroicons:magnifying-glass-minus",
  "heroicons:calendar",
  "heroicons:clock",
  "heroicons:map-pin",
  "heroicons:phone",
  "heroicons:envelope",
  "heroicons:wrench-screwdriver",
  "heroicons:chart-bar",
  "heroicons:chart-pie",
  "heroicons:table-cells",
  "heroicons:list-bullet",
  "heroicons:funnel",
  "heroicons:bars-arrow-up",
  "heroicons:ellipsis-horizontal",
  "heroicons:question-mark-circle",
  "heroicons:check-circle",
  "heroicons:exclamation-circle",
  // 针对常用菜单的图标
  "heroicons:key", // 权限管理
  "heroicons:bars-3", // 菜单管理
  "heroicons:user-group", // 角色管理
  "heroicons:users", // 用户管理
  "heroicons:document-duplicate", // 内容管理
  "heroicons:newspaper", // 文章管理
  "heroicons:folder", // 分类管理
  "heroicons:tag", // Tag管理
  // Ant Design Icons
  "ant-design:home-outlined",
  "ant-design:user-outlined",
  "ant-design:setting-outlined",
  "ant-design:file-outlined",
  "ant-design:folder-outlined",
  "ant-design:folder-open-outlined",
  "ant-design:edit-outlined",
  "ant-design:delete-outlined",
  "ant-design:search-outlined",
  "ant-design:plus-outlined",
  "ant-design:minus-outlined",
  "ant-design:close-outlined",
  "ant-design:check-outlined",
  "ant-design:warning-outlined",
  "ant-design:info-circle-outlined",
  "ant-design:check-circle-outlined",
  "ant-design:close-circle-outlined",
  "ant-design:arrow-left-outlined",
  "ant-design:arrow-right-outlined",
  "ant-design:arrow-up-outlined",
  "ant-design:arrow-down-outlined",
  "ant-design:reload-outlined",
  "ant-design:download-outlined",
  "ant-design:upload-outlined",
  "ant-design:eye-outlined",
  "ant-design:eye-invisible-outlined",
  "ant-design:lock-outlined",
  "ant-design:unlock-outlined",
  "ant-design:key-outlined",
  "ant-design:message-outlined",
  "ant-design:bell-outlined",
  "ant-design:star-outlined",
  "ant-design:share-alt-outlined",
  "ant-design:link-outlined",
  "ant-design:copy-outlined",
  "ant-design:fullscreen-outlined",
  "ant-design:zoom-in-outlined",
  "ant-design:zoom-out-outlined",
  "ant-design:calendar-outlined",
  "ant-design:clock-circle-outlined",
  "ant-design:environment-outlined",
  "ant-design:phone-outlined",
  "ant-design:mail-outlined",
  "ant-design:tool-outlined",
  "ant-design:bar-chart-outlined",
  "ant-design:pie-chart-outlined",
  "ant-design:table-outlined",
  "ant-design:unordered-list-outlined",
  "ant-design:filter-outlined",
  "ant-design:sort-ascending-outlined",
  "ant-design:more-outlined",
  "ant-design:question-circle-outlined",
  "ant-design:check-circle-outlined",
  "ant-design:close-circle-outlined",
  // 针对常用菜单的图标
  "ant-design:key-outlined", // 权限管理
  "ant-design:menu-outlined", // 菜单管理
  "ant-design:team-outlined", // 角色管理
  "ant-design:user-outlined", // 用户管理
  "ant-design:file-text-outlined", // 内容管理
  "ant-design:file-text-outlined", // 文章管理
  "ant-design:folder-outlined", // 分类管理
  "ant-design:tags-outlined" // Tag管理
];

// 搜索关键词
const searchKeyword = ref("");

// 过滤后的图标列表（本地搜索 + 分类筛选）
const filteredIcons = computed(() => {
  let result = iconList;

  // 按分类筛选
  if (activeCategory.value !== "all") {
    const prefix = activeCategory.value;
    result = result.filter(icon => {
      // 处理不同的前缀格式
      if (prefix === "fa") {
        return (
          icon.startsWith("fa-solid:") ||
          icon.startsWith("fa-regular:") ||
          icon.startsWith("fa-brands:")
        );
      }
      return icon.startsWith(prefix + ":");
    });
  }

  // 按关键词搜索
  if (searchKeyword.value) {
    const lowerQuery = searchKeyword.value.toLowerCase();
    result = result.filter(icon => icon.toLowerCase().includes(lowerQuery));
  }

  return result;
});

// 当前选中的图标
const selectedIcon = ref(props.modelValue);

// 判断图标是在线还是离线（根据是否包含 : 符号）
const isOnlineIcon = (icon: string) => {
  return icon && icon.includes(":");
};

// 选择图标
const selectIcon = (icon: string) => {
  selectedIcon.value = icon;
  emit("update:modelValue", icon);
  dialogVisible.value = false;
};

// 清空选择
const clearIcon = () => {
  selectedIcon.value = "";
  emit("update:modelValue", "");
};

// 打开弹窗
const openDialog = () => {
  selectedIcon.value = props.modelValue;
  searchKeyword.value = "";
  dialogVisible.value = true;
};

// 关闭弹窗
const closeDialog = () => {
  dialogVisible.value = false;
  searchKeyword.value = "";
};
</script>

<template>
  <div class="icon-selecter">
    <el-input
      :model-value="modelValue"
      :placeholder="placeholder || $t('iconSelecter.placeholder')"
      readonly
      class="icon-input"
      @click="openDialog"
    >
      <template #prefix>
        <component
          :is="
            isOnlineIcon(modelValue) ? IconifyIconOnline : IconifyIconOffline
          "
          v-if="modelValue"
          :icon="modelValue"
          width="16"
          height="16"
          class="icon-preview"
        />
      </template>
      <template #suffix>
        <IconifyIconOnline
          v-if="modelValue"
          icon="ep:close"
          width="14"
          height="14"
          class="icon-clear"
          @click.stop="clearIcon"
        />
        <IconifyIconOnline
          v-else
          icon="ep:arrow-down"
          width="14"
          height="14"
          class="icon-select"
        />
      </template>
    </el-input>

    <el-dialog
      v-model="dialogVisible"
      :title="$t('iconSelecter.selectTitle')"
      width="700px"
      :close-on-click-modal="false"
    >
      <div class="icon-selecter-content">
        <!-- 搜索框 -->
        <el-input
          v-model="searchKeyword"
          :placeholder="$t('iconSelecter.searchPlaceholder')"
          clearable
          class="icon-search"
        >
          <template #prefix>
            <IconifyIconOnline icon="ep:search" width="16" height="16" />
          </template>
        </el-input>

        <!-- 分类标签 -->
        <div class="icon-categories">
          <el-radio-group v-model="activeCategory" size="small">
            <el-radio-button
              v-for="cat in iconCategories"
              :key="cat.value"
              :value="cat.value"
            >
              {{ cat.label }}
            </el-radio-button>
          </el-radio-group>
        </div>

        <!-- 图标列表 -->
        <div class="icon-list">
          <div
            v-for="icon in filteredIcons"
            :key="icon"
            :class="['icon-item', { active: selectedIcon === icon }]"
            :title="icon"
            @click="selectIcon(icon)"
          >
            <component
              :is="isOnlineIcon(icon) ? IconifyIconOnline : IconifyIconOffline"
              :icon="icon"
              width="24"
              height="24"
              class="icon-display"
            />
            <div class="icon-name">{{ icon }}</div>
          </div>
        </div>

        <!-- 空状态 -->
        <el-empty
          v-if="filteredIcons.length === 0"
          :description="$t('iconSelecter.empty')"
          :image-size="100"
        />
      </div>

      <template #footer>
        <el-button @click="closeDialog">{{
          $t("iconSelecter.cancel")
        }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style lang="scss" scoped>
.icon-selecter {
  width: 100%;

  .icon-input {
    cursor: pointer;

    :deep(.el-input__inner) {
      cursor: pointer;
    }

    .icon-preview {
      display: flex;
      align-items: center;
      color: var(--el-text-color-regular);
    }

    .icon-clear {
      display: flex;
      align-items: center;
      color: var(--el-text-color-placeholder);
      cursor: pointer;
      transition: color 0.2s;

      &:hover {
        color: var(--el-text-color-primary);
      }
    }

    .icon-select {
      display: flex;
      align-items: center;
      color: var(--el-text-color-placeholder);
    }
  }
}

.icon-selecter-content {
  .icon-search {
    margin-bottom: 16px;
  }

  .icon-categories {
    margin-bottom: 16px;

    :deep(.el-radio-group) {
      flex-wrap: wrap;
      gap: 8px;
    }

    :deep(.el-radio-button__inner) {
      border: 1px solid var(--el-border-color) !important;
      border-radius: var(--axon-radius-xs, 6px) !important;
    }

    :deep(.el-radio-button:first-child .el-radio-button__inner) {
      border-left: 1px solid var(--el-border-color) !important;
      border-radius: var(--axon-radius-xs, 6px) !important;
    }

    :deep(.el-radio-button:last-child .el-radio-button__inner) {
      border-radius: var(--axon-radius-xs, 6px) !important;
    }
  }

  .icon-list {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 12px;
    max-height: 400px;
    padding: 10px 0;
    overflow-y: auto;

    .icon-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      padding: 16px 8px;
      cursor: pointer;
      background-color: var(--el-bg-color);
      border: 1px solid var(--el-border-color-light);
      border-radius: var(--axon-radius-xs, 6px);
      transition: all 0.2s;

      &:hover {
        background-color: var(--el-color-primary-light-9);
        border-color: var(--el-color-primary);
        box-shadow: 0 2px 8px rgb(0 0 0 / 10%);
        transform: translateY(-2px);
      }

      &.active {
        color: var(--el-color-primary);
        background-color: var(--el-color-primary-light-9);
        border-color: var(--el-color-primary);
      }

      .icon-display {
        display: flex;
        align-items: center;
        justify-content: center;
        margin-bottom: 8px;
        color: var(--el-text-color-regular);
      }

      .icon-name {
        display: -webkit-box;
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        -webkit-line-clamp: 2;
        line-clamp: 2;
        font-size: 12px;
        line-height: 1.4;
        color: var(--el-text-color-secondary);
        text-align: center;
        word-break: break-all;
        -webkit-box-orient: vertical;
      }
    }
  }
}
</style>
