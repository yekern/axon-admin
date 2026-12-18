<template>
  <el-dropdown trigger="click" placement="bottom-end" @command="onCommand">
    <span
      v-tippy="{
        content:
          $t('framework.switchLanguage') +
          ' · ' +
          LOCALE_NAMES[localeStore.locale],
        placement: 'bottom',
        zIndex: 41000
      }"
      class="lang-trigger navbar-bg-hover select-none"
      :aria-label="$t('framework.switchLanguage')"
    >
      <span class="lang-flag">
        <IconifyIconOffline :icon="FLAGS[localeStore.locale]" />
      </span>
      <IconifyIconOffline class="lang-caret" :icon="ArrowDownSLine" />
    </span>
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item
          v-for="lang in SUPPORT_LOCALES"
          :key="lang"
          :command="lang"
          :disabled="lang === localeStore.locale"
        >
          {{ LOCALE_NAMES[lang] }}
        </el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup lang="ts">
import { isLocale } from "@/locales";
import { LOCALE_NAMES, SUPPORT_LOCALES } from "@/locales";
import { useLocaleStoreHook } from "@/store/modules/locale";
import ArrowDownSLine from "~icons/ri/arrow-down-s-line";
import FlagCN from "~icons/circle-flags/cn";
import FlagUS from "~icons/circle-flags/us";
import FlagKR from "~icons/circle-flags/kr";

const FLAGS = { zh: FlagCN, en: FlagUS, ko: FlagKR };

defineOptions({ name: "LangSwitcher" });

const localeStore = useLocaleStoreHook();

function onCommand(command: string | number | object) {
  if (isLocale(command)) localeStore.setLocale(command);
}
</script>

<style scoped>
.lang-trigger {
  display: inline-flex;
  flex: none;
  gap: 1px;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 52px;
  padding: 0 2px;
  font-size: 13px;
  color: var(--axon-text);
  cursor: pointer;
  user-select: none;
  border-radius: var(--axon-radius-sm, 8px);
  transition: background 0.2s;
}

.lang-trigger:hover {
  background: rgb(0 0 0 / 6%);
}

.lang-flag {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;

  svg {
    width: 20px;
    height: 20px;
  }
}

.lang-caret {
  font-size: 10px;
  opacity: 0.7;
}

.dark .lang-trigger {
  color: var(--axon-text);
}

.dark .lang-trigger:hover {
  background: rgb(255 255 255 / 10%);
}
</style>
