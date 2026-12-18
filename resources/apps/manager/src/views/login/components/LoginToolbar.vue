<script setup lang="ts">
// 登录页右上操作区：语言切换(免登录选语言) + 明暗主题切换。
// 语言用分段控件(未登录访客最容易理解三选一)，主题用双图标交叉淡出；
// 两个控件走卡片同款材质（玻璃 + 描边 + 柔和投影），不再用下拉菜单。
// 主题与后台「整体风格」共用同一偏好源(html.dark)；页面级 initStorage 由
// index.vue 先行初始化(父组件 setup 先于子组件执行)。
import { computed } from "vue";
import { LOCALE_NAMES, SUPPORT_LOCALES, isLocale } from "@/locales";
import { useLocaleStoreHook } from "@/store/modules/locale";
import { useDataThemeChange } from "@/layout/hooks/useDataThemeChange";
import DayIcon from "@/assets/svg/day.svg?component";
import DarkIcon from "@/assets/svg/dark.svg?component";

defineOptions({ name: "LoginToolbar" });

const localeStore = useLocaleStoreHook();

const { overallStyle, dataTheme, dataThemeChange } = useDataThemeChange();
dataThemeChange(overallStyle.value);

/** 语言自称不翻译：永远显示该语言自己的写法 */
const LABELS: Record<string, string> = { zh: "中文", en: "EN", ko: "한국어" };
const locales = SUPPORT_LOCALES.map(code => ({
  code,
  label: LABELS[code] ?? code.toUpperCase(),
  title: LOCALE_NAMES[code] ?? code
}));

/** 滑动指示器的位置(等宽格子，按索引位移) */
const localeIndex = computed(() => {
  const index = locales.findIndex(item => item.code === localeStore.locale);
  return index < 0 ? 0 : index;
});

function pickLocale(code: string) {
  if (!isLocale(code) || code === localeStore.locale) return;
  localeStore.setLocale(code);
}

/** 明暗主题切换 */
function toggleLoginTheme() {
  const next = !dataTheme.value;
  dataTheme.value = next;
  dataThemeChange(next ? "dark" : "light");
}
</script>

<template>
  <div class="tools">
    <div class="tools__lang">
      <span
        class="tools__thumb"
        :style="{ transform: `translateX(${localeIndex * 100}%)` }"
        aria-hidden="true"
      />
      <button
        v-for="item in locales"
        :key="item.code"
        type="button"
        class="tools__lang-btn"
        :class="{ 'is-active': localeStore.locale === item.code }"
        :title="item.title"
        :aria-pressed="localeStore.locale === item.code"
        @click="pickLocale(item.code)"
      >
        {{ item.label }}
      </button>
    </div>

    <button
      type="button"
      class="tools__theme"
      :title="
        dataTheme
          ? $t('framework.login.themeToLight')
          : $t('framework.login.themeToDark')
      "
      :aria-label="
        dataTheme
          ? $t('framework.login.themeToLight')
          : $t('framework.login.themeToDark')
      "
      @click="toggleLoginTheme"
    >
      <span class="tools__icon" :class="{ 'is-on': !dataTheme }">
        <DayIcon />
      </span>
      <span class="tools__icon" :class="{ 'is-on': dataTheme }">
        <DarkIcon />
      </span>
    </button>
  </div>
</template>

<style scoped lang="scss">
.tools {
  position: fixed;
  top: clamp(1rem, 2.4vw, 1.75rem);
  right: clamp(1rem, 2.4vw, 1.75rem);
  z-index: 4;
  display: flex;
  gap: 8px;
  align-items: center;
  animation: ax-fade 0.5s ease 0.35s both;
}

/* ── 语言：等宽分段 + 滑动指示器 ───────────────────── */
.tools__lang {
  --cell: 3.4rem;

  position: relative;
  display: flex;
  overflow: hidden;
  background: var(--ax-card);
  border: 1px solid var(--ax-card-line);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--ax-shadow-xs);
  backdrop-filter: blur(12px);
}

.tools__thumb {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: var(--cell);
  background: var(--ax-accent-soft);
  transition: transform 0.34s cubic-bezier(0.2, 0.7, 0.2, 1);
}

.tools__lang-btn {
  position: relative;
  z-index: 1;
  width: var(--cell);
  height: 34px;
  padding: 0;
  font-size: 12px;
  font-weight: 600;
  color: var(--ax-ink-3);
  cursor: pointer;
  background: none;
  border: none;
  transition: color 0.24s ease;

  & + & {
    border-left: 1px solid var(--ax-card-line);
  }

  &:hover {
    color: var(--ax-ink);
  }

  &:focus-visible {
    outline: 2px solid var(--ax-accent);
    outline-offset: -2px;
  }

  &.is-active {
    color: var(--ax-accent);
  }
}

/* ── 主题：双图标交叉淡出 ─────────────────────────── */
.tools__theme {
  position: relative;
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  overflow: hidden;
  color: var(--ax-ink-2);
  cursor: pointer;
  background: var(--ax-card);
  border: 1px solid var(--ax-card-line);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--ax-shadow-xs);
  backdrop-filter: blur(12px);
  transition:
    color 0.22s ease,
    border-color 0.22s ease;

  &:hover {
    color: var(--ax-accent);
    border-color: var(--ax-accent-line);
  }

  &:focus-visible {
    outline: 2px solid var(--ax-accent);
    outline-offset: 2px;
  }
}

.tools__icon {
  position: absolute;
  display: grid;
  place-items: center;
  opacity: 0;
  transform: rotate(-40deg) scale(0.7);
  transition:
    opacity 0.25s ease,
    transform 0.35s cubic-bezier(0.2, 0.7, 0.2, 1);

  &.is-on {
    opacity: 1;
    transform: none;
  }

  :deep(svg) {
    width: 17px;
    height: 17px;
    fill: currentcolor;
  }
}
</style>
