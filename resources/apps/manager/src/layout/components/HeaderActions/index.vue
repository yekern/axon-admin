<script setup lang="ts">
import { ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useNav } from "@/layout/hooks/useNav";
import { useUserStoreHook } from "@/store/modules/user";
import { resolveAvatarUrl } from "@/utils/avatar";
import Avatar from "@/assets/user.jpg";
import { useLockStoreHook } from "@/store/modules/lock";
import LaySearch from "../lay-search/index.vue";
import LangSwitcher from "../LangSwitcher/index.vue";
import NotifyBell from "../NotifyBell/index.vue";
import LaySidebarFullScreen from "../lay-sidebar/components/SidebarFullScreen.vue";

import LogoutCircleRLine from "~icons/ri/logout-circle-r-line";
import Setting from "~icons/ri/settings-3-line";
import UserSettingsLine from "~icons/ri/user-settings-line";
import LockLine from "~icons/ri/lock-line";

// 三种布局(vertical/horizontal/mix)共用的顶栏操作区:
// 搜索、全屏、语言、通知、锁屏、个人中心/退出、系统设置。
// 放在独立组件里避免 NavHorizontal/NavMix/LayNavbar 三份实现漂移。
const router = useRouter();
const lockStore = useLockStoreHook();
const userStore = useUserStoreHook();
const { logout, onPanel, username, avatarsStyle } = useNav();
const avatarSrc = ref(Avatar);

watch(
  () => userStore.avatar,
  async avatar => {
    const url = await resolveAvatarUrl(avatar);
    avatarSrc.value = url || Avatar;
  },
  { immediate: true }
);

const goToProfile = () => {
  router.push("/permission/user/profile");
};
</script>

<template>
  <div class="header-actions">
    <!-- 菜单搜索 -->
    <LaySearch id="header-search" />
    <!-- 全屏 -->
    <LaySidebarFullScreen id="full-screen" />
    <!-- 语言切换 -->
    <LangSwitcher id="header-lang" />
    <!-- 系统通知 -->
    <NotifyBell id="header-notify" />
    <!-- 锁屏 -->
    <span
      v-tippy="{
        content: $t('framework.lockScreen'),
        placement: 'bottom',
        zIndex: 41000
      }"
      class="set-icon navbar-bg-hover"
      :aria-label="$t('framework.lockScreen')"
      @click="lockStore.lock()"
    >
      <IconifyIconOffline :icon="LockLine" />
    </span>
    <!-- 系统设置 -->
    <span
      v-tippy="{
        content: $t('framework.openSetting'),
        placement: 'bottom',
        zIndex: 41000
      }"
      class="set-icon navbar-bg-hover"
      :aria-label="$t('framework.openSetting')"
      @click="onPanel"
    >
      <IconifyIconOffline :icon="Setting" />
    </span>
    <!-- 个人中心 / 退出登录 -->
    <el-dropdown trigger="click">
      <span class="el-dropdown-link navbar-bg-hover select-none">
        <img :src="avatarSrc" :style="avatarsStyle" />
        <p v-if="username" class="dark:text-white">{{ username }}</p>
      </span>
      <template #dropdown>
        <el-dropdown-menu class="logout">
          <el-dropdown-item @click="goToProfile">
            <IconifyIconOffline :icon="UserSettingsLine" style="margin: 5px" />
            {{ $t("framework.profile") }}
          </el-dropdown-item>
          <el-dropdown-item divided @click="logout">
            <IconifyIconOffline :icon="LogoutCircleRLine" style="margin: 5px" />
            {{ $t("framework.logout") }}
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </div>
</template>

<style lang="scss" scoped>
.header-actions {
  display: flex;
  align-items: center;
  height: 52px;
  color: var(--axon-text);

  /* double 布局下这几个触发器不在 sidebar mixin 的宽度规则内，补齐统一 40px 命中区 */
  :deep(.fullscreen-icon),
  :deep(.set-icon) {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 52px;
  }

  /* 顶栏图标统一视觉尺寸（语言下拉箭头单独控制） */
  :deep(.search-container svg),
  :deep(.fullscreen-icon svg),
  :deep(.notify-trigger svg),
  :deep(.set-icon > svg) {
    width: 18px;
    height: 18px;
  }

  .el-dropdown-link {
    display: flex;
    align-items: center;
    justify-content: space-around;
    height: 52px;
    padding: 10px;
    color: var(--axon-text);
    cursor: pointer;

    p {
      font-size: 14px;
    }

    img {
      width: 24px;
      height: 24px;
      border-radius: 50%;
    }
  }
}

.logout {
  width: 150px;

  ::v-deep(.el-dropdown-menu__item) {
    display: inline-flex;
    flex-wrap: wrap;
    min-width: 100%;
  }
}
</style>
