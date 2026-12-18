<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useNotifyStoreHook } from "@/store/modules/notify";
import { formatDateTime } from "@/utils/formatTime";
import type { NotifyItem, NotifyLevel } from "@/api/notify";
import BellIcon from "~icons/lucide/bell";

defineOptions({ name: "NotifyBell", inheritAttrs: false });

const { t } = useI18n();
const router = useRouter();
const notifyStore = useNotifyStoreHook();
const visible = ref(false);

/** 悬停打开/离开延迟关闭,避免鼠标从铃铛移入弹层时闪断 */
let openTimer: number | undefined;
let closeTimer: number | undefined;

function clearOpenTimer() {
  if (openTimer) {
    window.clearTimeout(openTimer);
    openTimer = undefined;
  }
}

function clearCloseTimer() {
  if (closeTimer) {
    window.clearTimeout(closeTimer);
    closeTimer = undefined;
  }
}

function onTriggerEnter() {
  clearOpenTimer();
  clearCloseTimer();
  openTimer = window.setTimeout(() => {
    visible.value = true;
  }, 120);
}

function scheduleClose() {
  clearCloseTimer();
  closeTimer = window.setTimeout(() => {
    visible.value = false;
  }, 220);
}

function onTriggerLeave() {
  clearOpenTimer();
  scheduleClose();
}

function cancelClose() {
  clearCloseTimer();
}

/** 级别 → 色点令牌（浅/暗主题自适应） */
const DOT_VAR: Record<NotifyLevel, string> = {
  info: "var(--el-color-info)",
  success: "var(--el-color-success)",
  warning: "var(--el-color-warning)",
  error: "var(--el-color-danger)"
};

/** 相对时间：7 天内用本地化相对文案，更早直接给绝对时间 */
function relativeTime(ts: number): string {
  const diff = Math.floor(Date.now() / 1000) - ts;
  if (diff < 60) return t("framework.notify.justNow");
  const minutes = Math.floor(diff / 60);
  if (minutes < 60) return t("framework.notify.minutesAgo", { n: minutes });
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return t("framework.notify.hoursAgo", { n: hours });
  const days = Math.floor(hours / 24);
  if (days < 7) return t("framework.notify.daysAgo", { n: days });
  return formatDateTime(ts);
}

async function onItemClick(item: NotifyItem) {
  await notifyStore.markRead(item.id);
  visible.value = false;
  if (item.link) router.push(item.link);
}

onMounted(() => {
  notifyStore.refresh();
  notifyStore.startPolling();
});

onBeforeUnmount(() => {
  clearOpenTimer();
  clearCloseTimer();
  notifyStore.stopPolling();
});
</script>

<template>
  <el-popover
    v-model:visible="visible"
    placement="bottom-end"
    trigger="click"
    :width="360"
    popper-class="notify-popover"
    @show="notifyStore.refresh()"
  >
    <template #reference>
      <span
        v-bind="$attrs"
        class="notify-trigger navbar-bg-hover"
        :title="t('framework.notify.title')"
        @mouseenter="onTriggerEnter"
        @mouseleave="onTriggerLeave"
      >
        <el-badge
          :value="notifyStore.unread"
          :max="99"
          :hidden="notifyStore.unread === 0"
        >
          <span class="notify-bell">
            <IconifyIconOffline :icon="BellIcon" />
          </span>
        </el-badge>
      </span>
    </template>

    <div
      class="notify-panel"
      @mouseenter="cancelClose"
      @mouseleave="onTriggerLeave"
    >
      <div class="notify-head">
        <span class="notify-head-title">{{ t("framework.notify.title") }}</span>
        <el-link
          :disabled="notifyStore.unread === 0"
          underline="never"
          @click="notifyStore.markAllRead()"
        >
          {{ t("framework.notify.markAllRead") }}
        </el-link>
      </div>

      <el-scrollbar max-height="360px">
        <div v-if="notifyStore.items.length" class="notify-list">
          <div
            v-for="item in notifyStore.items"
            :key="item.id"
            class="notify-item"
            :class="{ 'is-unread': !item.is_read }"
            @click="onItemClick(item)"
          >
            <span
              class="notify-dot"
              :style="{ background: DOT_VAR[item.level] || DOT_VAR.info }"
            />
            <div class="notify-item-body">
              <div class="notify-item-title">{{ item.title }}</div>
              <div v-if="item.content" class="notify-item-content">
                {{ item.content }}
              </div>
              <div class="notify-item-time">
                {{ relativeTime(item.created_at) }}
              </div>
            </div>
          </div>
        </div>
        <el-empty
          v-else
          :description="t('framework.notify.empty')"
          :image-size="72"
        />
      </el-scrollbar>
    </div>
  </el-popover>
</template>

<style lang="scss" scoped>
.notify-trigger {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 52px;
  color: var(--axon-text);
  cursor: pointer;

  svg {
    width: 18px;
    height: 18px;
  }
}

.notify-bell {
  display: flex;
  align-items: center;
  justify-content: center;
}

.notify-trigger:hover .notify-bell {
  transform-origin: 50% 12%;
  animation: notify-bell-shake 0.7s var(--axon-ease-out, ease-out);
}

@keyframes notify-bell-shake {
  0%,
  100% {
    transform: rotate(0);
  }

  18% {
    transform: rotate(13deg);
  }

  36% {
    transform: rotate(-11deg);
  }

  54% {
    transform: rotate(7deg);
  }

  72% {
    transform: rotate(-4deg);
  }

  88% {
    transform: rotate(2deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .notify-trigger:hover .notify-bell {
    animation: none;
  }
}

/* 徽标微微右移，避免与铃铛重叠 */
.notify-trigger :deep(.el-badge__content) {
  top: 12px;
  right: 6px;
}
</style>

<!-- 弹层 teleport 到 body，scoped 够不着；用 popper-class 命名空间做全局样式 -->
<style lang="scss">
.notify-popover.el-popover.el-popper {
  padding: 0;
  overflow: hidden;
}

.notify-popover .notify-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.notify-popover .notify-head-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.notify-popover .notify-list {
  padding: 4px 0;
}

.notify-popover .notify-item {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  padding: 10px 14px;
  cursor: pointer;
  transition: background 0.2s;
}

.notify-popover .notify-item:hover {
  background: var(--el-fill-color-light);
}

.notify-popover .notify-dot {
  flex: none;
  width: 8px;
  height: 8px;
  margin-top: 6px;
  border-radius: 50%;
}

.notify-popover .notify-item-body {
  flex: 1;
  min-width: 0;
}

.notify-popover .notify-item-title {
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 13px;
  font-weight: 400;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.notify-popover .notify-item.is-unread .notify-item-title {
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.notify-popover .notify-item-content {
  display: -webkit-box;
  margin-top: 2px;
  overflow: hidden;
  -webkit-line-clamp: 2;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
  -webkit-box-orient: vertical;
}

.notify-popover .notify-item-time {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
