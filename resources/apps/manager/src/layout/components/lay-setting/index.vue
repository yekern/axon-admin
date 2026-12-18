<script setup lang="ts">
import {
  ref,
  unref,
  watch,
  reactive,
  computed,
  nextTick,
  onUnmounted,
  onBeforeMount
} from "vue";
import { useI18n } from "vue-i18n";
import { emitter } from "@/utils/mitt";
import LayPanel from "../lay-panel/index.vue";
import { useNav } from "@/layout/hooks/useNav";
import { useAppStoreHook } from "@/store/modules/app";
import { useSettingStoreHook } from "@/store/modules/settings";
import { useMultiTagsStoreHook } from "@/store/modules/multiTags";
import Segmented, { type OptionsType } from "@/components/ReSegmented";
import { useDataThemeChange } from "@/layout/hooks/useDataThemeChange";
import {
  applyFontSize,
  applyMotion,
  applyRadius
} from "@/layout/hooks/useUiPreferences";
import {
  applyThemePack,
  isThemePack,
  THEME_PACKS,
  type ThemePackId
} from "@/layout/hooks/useThemePack";
import { brandState, readRadiusTouched } from "@/config/brand";
import { useDark, useGlobal, debounce, isNumber } from "@pureadmin/utils";

import LeftArrow from "~icons/ri/arrow-left-s-line?width=20&height=20";
import RightArrow from "~icons/ri/arrow-right-s-line?width=20&height=20";
import DayIcon from "@/assets/svg/day.svg?component";
import DarkIcon from "@/assets/svg/dark.svg?component";
import SystemIcon from "@/assets/svg/system.svg?component";

const { device } = useNav();
const { isDark } = useDark();
const pureSetting = useSettingStoreHook();
const { $storage } = useGlobal<GlobalPropertiesApi>();
const { t } = useI18n();

const mixRef = ref();
const verticalRef = ref();
const horizontalRef = ref();
const doubleRef = ref();

const { dataTheme, overallStyle, layoutTheme, toggleClass, dataThemeChange } =
  useDataThemeChange();

/* body添加layout属性，作用于src/style/sidebar.scss */
if (unref(layoutTheme)) {
  const layout = unref(layoutTheme).layout;
  const theme = unref(layoutTheme).theme;
  document.documentElement.setAttribute("data-theme", theme);
  setLayoutModel(layout);
}

/** 默认灵动模式 */
const markValue = ref($storage.configure?.showModel ?? "smart");

/** 顶部菜单布局（水平/混合）固定隐藏标签页，隐藏全局开关并展示说明。 */
const topMenuTagsHidden = computed(
  () =>
    ["mix", "horizontal"].includes(layoutTheme.value.layout) &&
    !pureSetting.hiddenSideBar
);

const activeTab = ref("appearance");

const logoVal = ref($storage.configure?.showLogo ?? true);

const settings = reactive({
  greyVal: $storage.configure.grey,
  weakVal: $storage.configure.weak,
  tabsVal: $storage.configure.hideTabs,
  showLogo: $storage.configure.showLogo,
  showModel: $storage.configure.showModel,
  hideFooter: $storage.configure.hideFooter,
  watermarkVal: $storage.configure.watermark ?? false,
  multiTagsCache: $storage.configure.multiTagsCache,
  stretch: $storage.configure.stretch,
  radius: $storage.configure.radius ?? 8,
  fontSize: $storage.configure.fontSize ?? 14,
  motion: $storage.configure.motion ?? "standard",
  radiusTouched: readRadiusTouched(),
  themePack: $storage.configure.themePack ?? brandState.theme_pack ?? "graphite"
});

// 品牌默认圆角/主题包：只在用户没显式选过时跟随后台配置。
watch(
  () => brandState.radius,
  radius => {
    if (settings.radiusTouched) return;
    settings.radius = radius;
    applyRadius(radius);
  }
);
watch(
  () => brandState.theme_pack,
  pack => {
    if ($storage.configure.themePack || !isThemePack(pack)) return;
    settings.themePack = pack;
    applyThemePack(pack);
  }
);

function storageConfigureChange<T>(key: string, val: T): void {
  const storageConfigure = $storage.configure;
  storageConfigure[key] = val;
  $storage.configure = storageConfigure;
}

/** 灰色模式设置 */
const greyChange = (value): void => {
  const htmlEl = document.querySelector("html");
  toggleClass(settings.greyVal, "html-grey", htmlEl);
  storageConfigureChange("grey", value);
};

/** 色弱模式设置 */
const weekChange = (value): void => {
  const htmlEl = document.querySelector("html");
  toggleClass(settings.weakVal, "html-weakness", htmlEl);
  storageConfigureChange("weak", value);
};

/** 隐藏标签页设置 */
const tagsChange = () => {
  const showVal = settings.tabsVal;
  storageConfigureChange("hideTabs", showVal);
  emitter.emit("tagViewsChange", showVal as unknown as string);
};

/** 隐藏页脚设置 */
const hideFooterChange = () => {
  const hideFooter = settings.hideFooter;
  storageConfigureChange("hideFooter", hideFooter);
};

/** 页面水印设置 */
const watermarkChange = () => {
  storageConfigureChange("watermark", settings.watermarkVal);
};

/** 标签页持久化设置 */
const multiTagsCacheChange = () => {
  const multiTagsCache = settings.multiTagsCache;
  storageConfigureChange("multiTagsCache", multiTagsCache);
  useMultiTagsStoreHook().multiTagsCacheChange(multiTagsCache);
};

function onChange({ option }) {
  const { value } = option;
  markValue.value = value;
  storageConfigureChange("showModel", value);
  emitter.emit("tagViewsShowModel", value);
}

/** 侧边栏Logo */
function logoChange() {
  unref(logoVal)
    ? storageConfigureChange("showLogo", true)
    : storageConfigureChange("showLogo", false);
  emitter.emit("logoChange", unref(logoVal));
}

function setFalse(Doms): any {
  Doms.forEach(v => {
    toggleClass(false, "is-select", unref(v));
  });
}

/** 页宽 */
const stretchTypeOptions = computed<Array<OptionsType>>(() => {
  return [
    {
      label: t("framework.setting.width.fixed"),
      tip: t("framework.setting.width.fixedTip"),
      value: "fixed"
    },
    {
      label: t("framework.setting.width.custom"),
      tip: t("framework.setting.width.customTip"),
      value: "custom"
    }
  ];
});

const setStretch = value => {
  settings.stretch = value;
  storageConfigureChange("stretch", value);
};

const stretchTypeChange = ({ option }) => {
  const { value } = option;
  value === "custom" ? setStretch(1440) : setStretch(false);
};

const pClass = computed(() => {
  return ["mb-[12px]!", "font-medium", "text-sm", "dark:text-white"];
});

const themePackOptions = computed(() =>
  THEME_PACKS.map(pack => ({
    ...pack,
    label: t(pack.labelKey),
    desc: t(pack.descKey)
  }))
);

function themePackChange(id: ThemePackId) {
  settings.themePack = id;
  storageConfigureChange("themePack", id);
  applyThemePack(id);
}

const radiusOptions = computed<Array<OptionsType>>(() => {
  return Array.from(new Set([0, 4, 8, 12, 16, settings.radius]))
    .sort((a, b) => a - b)
    .map(value => ({ label: String(value), value }));
});

const radiusIndex = computed(() => {
  return Math.max(
    0,
    radiusOptions.value.findIndex(option => option.value === settings.radius)
  );
});

function radiusChange({ option }) {
  settings.radius = Number(option.value);
  settings.radiusTouched = true;
  storageConfigureChange("radius", settings.radius);
  storageConfigureChange("radiusTouched", true);
  applyRadius(settings.radius);
}

function fontSizeChange(value?: number) {
  const size = isNumber(value) ? value : 14;
  settings.fontSize = size;
  storageConfigureChange("fontSize", size);
  applyFontSize(size);
}

const motionOptions = computed<Array<OptionsType>>(() => {
  return [
    { label: t("framework.setting.motionFast"), value: "fast" },
    { label: t("framework.setting.motionStandard"), value: "standard" },
    { label: t("framework.setting.motionSlow"), value: "slow" },
    { label: t("framework.setting.motionOff"), value: "off" }
  ];
});

const motionIndex = computed(() => {
  return Math.max(
    0,
    motionOptions.value.findIndex(option => option.value === settings.motion)
  );
});

function motionChange({ option }) {
  settings.motion = String(option.value);
  storageConfigureChange("motion", settings.motion);
  applyMotion(settings.motion);
}

const themeOptions = computed<Array<OptionsType>>(() => {
  return [
    {
      label: t("framework.setting.theme.light"),
      icon: DayIcon,
      theme: "light",
      tip: t("framework.setting.theme.lightTip"),
      iconAttrs: { fill: isDark.value ? "#fff" : "#000" }
    },
    {
      label: t("framework.setting.theme.dark"),
      icon: DarkIcon,
      theme: "dark",
      tip: t("framework.setting.theme.darkTip"),
      iconAttrs: { fill: isDark.value ? "#fff" : "#000" }
    },
    {
      label: t("framework.setting.theme.auto"),
      icon: SystemIcon,
      theme: "system",
      tip: t("framework.setting.theme.autoTip"),
      iconAttrs: { fill: isDark.value ? "#fff" : "#000" }
    }
  ];
});

const markOptions = computed<Array<OptionsType>>(() => {
  return [
    {
      label: t("framework.setting.tabs.smart"),
      tip: t("framework.setting.tabs.smartTip"),
      value: "smart"
    },
    {
      label: t("framework.setting.tabs.card"),
      tip: t("framework.setting.tabs.cardTip"),
      value: "card"
    },
    {
      label: t("framework.setting.tabs.chrome"),
      tip: t("framework.setting.tabs.chromeTip"),
      value: "chrome"
    },
    {
      label: t("framework.setting.tabs.pill"),
      tip: t("framework.setting.tabs.pillTip"),
      value: "pill"
    }
  ];
});

const markIndex = computed(() => {
  const index = markOptions.value.findIndex(
    item => item.value === markValue.value
  );
  return index < 0 ? 0 : index;
});

/** 设置导航模式 */
function setLayoutModel(layout: string) {
  layoutTheme.value.layout = layout;
  window.document.body.setAttribute("layout", layout);
  $storage.layout = {
    layout,
    theme: layoutTheme.value.theme,
    darkMode: $storage.layout?.darkMode,
    sidebarStatus: $storage.layout?.sidebarStatus,
    epThemeColor: $storage.layout?.epThemeColor,
    themeColor: $storage.layout?.themeColor,
    overallStyle: $storage.layout?.overallStyle
  };
  useAppStoreHook().setLayout(layout);
}

watch($storage, ({ layout }) => {
  switch (layout["layout"]) {
    case "vertical":
      toggleClass(true, "is-select", unref(verticalRef));
      debounce(setFalse([horizontalRef]), 50);
      debounce(setFalse([mixRef]), 50);
      debounce(setFalse([doubleRef]), 50);
      break;
    case "horizontal":
      toggleClass(true, "is-select", unref(horizontalRef));
      debounce(setFalse([verticalRef]), 50);
      debounce(setFalse([mixRef]), 50);
      debounce(setFalse([doubleRef]), 50);
      break;
    case "mix":
      toggleClass(true, "is-select", unref(mixRef));
      debounce(setFalse([verticalRef]), 50);
      debounce(setFalse([horizontalRef]), 50);
      debounce(setFalse([doubleRef]), 50);
      break;
    case "double":
      toggleClass(true, "is-select", unref(doubleRef));
      debounce(setFalse([verticalRef]), 50);
      debounce(setFalse([horizontalRef]), 50);
      debounce(setFalse([mixRef]), 50);
      break;
  }
});

const mediaQueryList = window.matchMedia("(prefers-color-scheme: dark)");

/** 根据操作系统主题设置平台整体风格 */
function updateTheme() {
  if (overallStyle.value !== "system") return;
  if (mediaQueryList.matches) {
    dataTheme.value = true;
  } else {
    dataTheme.value = false;
  }
  dataThemeChange(overallStyle.value);
}

function removeMatchMedia() {
  mediaQueryList.removeEventListener("change", updateTheme);
}

/** 监听操作系统主题改变 */
function watchSystemThemeChange() {
  updateTheme();
  removeMatchMedia();
  mediaQueryList.addEventListener("change", updateTheme);
}

onBeforeMount(() => {
  /* 初始化系统配置 */
  nextTick(() => {
    watchSystemThemeChange();
    settings.greyVal &&
      document.querySelector("html")?.classList.add("html-grey");
    settings.weakVal &&
      document.querySelector("html")?.classList.add("html-weakness");
    settings.tabsVal && tagsChange();
    settings.hideFooter && hideFooterChange();
    applyRadius(settings.radiusTouched ? settings.radius : brandState.radius);
    applyFontSize(settings.fontSize);
    applyMotion(settings.motion);
    applyThemePack(settings.themePack);
  });
});

onUnmounted(() => removeMatchMedia);
</script>

<template>
  <LayPanel>
    <div class="setting-shell">
      <el-tabs v-model="activeTab" class="setting-tabs">
        <el-tab-pane
          :label="$t('framework.setting.appearance')"
          name="appearance"
        >
          <div class="setting-pane">
            <p :class="pClass">{{ $t("framework.setting.overallStyle") }}</p>
            <Segmented
              resize
              class="select-none"
              :modelValue="overallStyle === 'system' ? 2 : dataTheme ? 1 : 0"
              :options="themeOptions"
              @change="
                theme => {
                  theme.index === 1 && theme.index !== 2
                    ? (dataTheme = true)
                    : (dataTheme = false);
                  overallStyle = theme.option.theme;
                  dataThemeChange(theme.option.theme);
                  theme.index === 2 && watchSystemThemeChange();
                }
              "
            />

            <p :class="['mt-5!', pClass]">
              {{ $t("framework.setting.themePack") }}
            </p>
            <div class="theme-packs">
              <button
                v-for="pack in themePackOptions"
                :key="pack.id"
                type="button"
                class="theme-pack"
                :class="{ 'is-active': settings.themePack === pack.id }"
                @click="themePackChange(pack.id)"
              >
                <span class="theme-pack-preview">
                  <span
                    v-for="color in pack.preview"
                    :key="color"
                    :style="{ background: color }"
                  />
                </span>
                <span class="theme-pack-body">
                  <span class="theme-pack-name">{{ pack.label }}</span>
                  <span class="theme-pack-desc">{{ pack.desc }}</span>
                </span>
              </button>
            </div>

            <p :class="['mt-5!', pClass]">
              {{ $t("framework.setting.radius") }}
            </p>
            <Segmented
              resize
              class="select-none"
              :modelValue="radiusIndex"
              :options="radiusOptions"
              @change="radiusChange"
            />
            <p class="setting-hint">
              {{ $t("framework.setting.radiusTip") }}
            </p>

            <p :class="['mt-5!', pClass]">
              {{ $t("framework.setting.fontSize") }}
            </p>
            <div class="setting-number-row">
              <el-input-number
                v-model="settings.fontSize"
                :min="13"
                :max="16"
                :step="1"
                controls-position="right"
                @change="fontSizeChange"
              />
              <span>px</span>
            </div>
            <p class="setting-hint">
              {{ $t("framework.setting.fontSizeTip") }}
            </p>

            <p :class="['mt-5!', pClass]">
              {{ $t("framework.setting.motion") }}
            </p>
            <Segmented
              resize
              class="select-none"
              :modelValue="motionIndex"
              :options="motionOptions"
              @change="motionChange"
            />
            <p class="setting-hint">
              {{ $t("framework.setting.motionTip") }}
            </p>
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('framework.setting.layoutTab')" name="layout">
          <div class="setting-pane">
            <p :class="pClass">{{ $t("framework.setting.navMode") }}</p>
            <ul class="pure-theme">
              <li
                ref="verticalRef"
                v-tippy="{
                  content: $t('framework.setting.nav.vertical'),
                  zIndex: 41000
                }"
                :class="layoutTheme.layout === 'vertical' ? 'is-select' : ''"
                @click="setLayoutModel('vertical')"
              >
                <div />
                <div />
              </li>
              <li
                v-if="device !== 'mobile'"
                ref="horizontalRef"
                v-tippy="{
                  content: $t('framework.setting.nav.horizontal'),
                  zIndex: 41000
                }"
                :class="layoutTheme.layout === 'horizontal' ? 'is-select' : ''"
                @click="setLayoutModel('horizontal')"
              >
                <div />
                <div />
              </li>
              <li
                v-if="device !== 'mobile'"
                ref="mixRef"
                v-tippy="{
                  content: $t('framework.setting.nav.mix'),
                  zIndex: 41000
                }"
                :class="layoutTheme.layout === 'mix' ? 'is-select' : ''"
                @click="setLayoutModel('mix')"
              >
                <div />
                <div />
              </li>
              <li
                v-if="device !== 'mobile'"
                ref="doubleRef"
                v-tippy="{
                  content: $t('framework.setting.nav.double'),
                  zIndex: 41000
                }"
                :class="layoutTheme.layout === 'double' ? 'is-select' : ''"
                @click="setLayoutModel('double')"
              >
                <div />
                <div />
              </li>
            </ul>
            <p v-if="topMenuTagsHidden" class="setting-hint mt-3!">
              {{ $t("framework.setting.topMenuTabsHidden") }}
            </p>

            <span v-if="useAppStoreHook().getViewportWidth > 1280">
              <p :class="['mt-5!', pClass]">
                {{ $t("framework.setting.pageWidth") }}
              </p>
              <Segmented
                resize
                class="mb-2 select-none"
                :modelValue="isNumber(settings.stretch) ? 1 : 0"
                :options="stretchTypeOptions"
                @change="stretchTypeChange"
              />
              <el-input-number
                v-if="isNumber(settings.stretch)"
                v-model="settings.stretch as number"
                :min="1280"
                :max="1600"
                controls-position="right"
                @change="value => setStretch(value)"
              />
              <button
                v-else
                v-ripple="{ class: 'text-gray-300' }"
                class="bg-transparent flex-c w-full h-20 rounded-md border border-[var(--pure-border-color)]"
                @click="setStretch(!settings.stretch)"
              >
                <div
                  class="flex-bc transition-all duration-300"
                  :class="[settings.stretch ? 'w-[24%]' : 'w-[50%]']"
                  style="color: var(--el-color-primary)"
                >
                  <IconifyIconOffline
                    :icon="settings.stretch ? RightArrow : LeftArrow"
                  />
                  <div
                    class="grow border-0 border-b border-dashed"
                    style="border-color: var(--el-color-primary)"
                  />
                  <IconifyIconOffline
                    :icon="settings.stretch ? LeftArrow : RightArrow"
                  />
                </div>
              </button>
            </span>

            <p :class="['mt-4!', pClass]">
              {{ $t("framework.setting.tabsStyle") }}
            </p>
            <Segmented
              resize
              class="select-none"
              :modelValue="markIndex"
              :options="markOptions"
              @change="onChange"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('framework.setting.general')" name="general">
          <div class="setting-pane">
            <p :class="pClass">{{ $t("framework.setting.display") }}</p>
            <ul class="setting">
              <li>
                <span class="dark:text-white">{{
                  $t("framework.setting.greyMode")
                }}</span>
                <el-switch
                  v-model="settings.greyVal"
                  inline-prompt
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="greyChange"
                />
              </li>
              <li>
                <span class="dark:text-white">{{
                  $t("framework.setting.weakMode")
                }}</span>
                <el-switch
                  v-model="settings.weakVal"
                  inline-prompt
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="weekChange"
                />
              </li>
              <li>
                <span class="dark:text-white">{{
                  $t("framework.setting.watermark")
                }}</span>
                <el-switch
                  v-model="settings.watermarkVal"
                  inline-prompt
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="watermarkChange"
                />
              </li>
              <li v-if="!topMenuTagsHidden">
                <span class="dark:text-white">{{
                  $t("framework.setting.hideTabs")
                }}</span>
                <el-switch
                  v-model="settings.tabsVal"
                  inline-prompt
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="tagsChange"
                />
              </li>
              <li>
                <span class="dark:text-white">{{
                  $t("framework.setting.hideFooter")
                }}</span>
                <el-switch
                  v-model="settings.hideFooter"
                  inline-prompt
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="hideFooterChange"
                />
              </li>
              <li>
                <span class="dark:text-white">Logo</span>
                <el-switch
                  v-model="logoVal"
                  inline-prompt
                  :active-value="true"
                  :inactive-value="false"
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="logoChange"
                />
              </li>
              <li>
                <span class="dark:text-white">{{
                  $t("framework.setting.tabsCache")
                }}</span>
                <el-switch
                  v-model="settings.multiTagsCache"
                  inline-prompt
                  :active-text="$t('framework.setting.on')"
                  :inactive-text="$t('framework.setting.off')"
                  @change="multiTagsCacheChange"
                />
              </li>
            </ul>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
  </LayPanel>
</template>

<style lang="scss" scoped>
.setting-shell {
  padding: 0 16px 8px;
}

.setting-tabs {
  :deep(.el-tabs__header) {
    position: sticky;
    top: 0;
    z-index: 2;
    padding-top: 4px;
    margin: 0 -2px 12px;
    background: var(--el-bg-color);
  }

  :deep(.el-tabs__nav-wrap::after) {
    height: 1px;
    background: var(--pure-border-color);
  }

  :deep(.el-tabs__item) {
    height: 36px;
    font-size: 13px;
    font-weight: 500;
  }

  :deep(.el-tabs__content) {
    overflow: visible;
  }
}

.setting-pane {
  padding-bottom: 12px;
}

.setting-hint {
  margin: 6px 2px 0;
  font-size: 11.5px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.setting-number-row {
  display: flex;
  gap: 8px;
  align-items: center;

  :deep(.el-input-number) {
    width: 150px;
  }

  span {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

:deep(.el-divider__text) {
  font-size: 16px;
  font-weight: 700;
}

:deep(.el-switch__core) {
  --el-switch-off-color: var(--pure-switch-off-color);

  min-width: 36px;
  height: 18px;
}

:deep(.el-switch__core .el-switch__action) {
  height: 14px;
}

.theme-packs {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.theme-pack {
  display: flex;
  gap: 10px;
  align-items: center;
  width: 100%;
  padding: 8px 10px;
  font: inherit;
  color: inherit;
  text-align: left;
  cursor: pointer;
  background: var(--axon-surface-muted);
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-sm, 8px);
  transition:
    background-color var(--axon-duration-fast) var(--axon-ease-out),
    border-color var(--axon-duration-fast) var(--axon-ease-out);

  &:hover {
    border-color: var(--axon-border-strong);
  }

  &.is-active {
    background: color-mix(in srgb, var(--el-color-primary) 6%, transparent);
    border-color: var(--el-color-primary);
    box-shadow: 0 0 0 1px var(--el-color-primary) inset;
  }
}

.theme-pack-preview {
  display: flex;
  flex: none;
  width: 46px;
  height: 28px;
  overflow: hidden;
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-xs, 6px);

  span {
    flex: 1;
  }
}

.theme-pack-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.theme-pack-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--axon-text);
}

.theme-pack-desc {
  font-size: 11px;
  line-height: 1.4;
  color: var(--axon-text-secondary);
}

.pure-theme {
  display: flex;
  gap: 12px;

  li {
    position: relative;
    width: 46px;
    height: 36px;
    overflow: hidden;
    cursor: pointer;
    background: #f0f2f5;
    border-radius: var(--axon-radius-xs, 6px);
    box-shadow: 0 1px 2.5px 0 rgb(0 0 0 / 18%);

    &:nth-child(1) {
      div {
        &:nth-child(1) {
          width: 30%;
          height: 100%;
          background: #1b2a47;
        }

        &:nth-child(2) {
          position: absolute;
          top: 0;
          right: 0;
          width: 70%;
          height: 30%;
          background: #fff;
          box-shadow: 0 0 1px #888;
        }
      }
    }

    &:nth-child(2) {
      div {
        &:nth-child(1) {
          width: 100%;
          height: 30%;
          background: #1b2a47;
          box-shadow: 0 0 1px #888;
        }
      }
    }

    &:nth-child(3) {
      div {
        &:nth-child(1) {
          width: 100%;
          height: 30%;
          background: #1b2a47;
          box-shadow: 0 0 1px #888;
        }

        &:nth-child(2) {
          position: absolute;
          bottom: 0;
          left: 0;
          width: 30%;
          height: 70%;
          background: #fff;
          box-shadow: 0 0 1px #888;
        }
      }
    }

    /* 双列：深色主栏 + 浅色二级栏 */
    &:nth-child(4) {
      div {
        &:nth-child(1) {
          width: 22%;
          height: 100%;
          background: #f2f4f7;
          box-shadow: inset -1px 0 0 #e5e7eb;
        }

        &:nth-child(2) {
          position: absolute;
          top: 0;
          left: 22%;
          width: 30%;
          height: 100%;
          background: #fff;
          box-shadow: inset -1px 0 0 #e5e7eb;
        }
      }
    }
  }
}

.is-select {
  border: 2px solid var(--el-color-primary);
}

.setting {
  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 3px 0;
    font-size: 14px;
  }
}
</style>
