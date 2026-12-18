import { defineStore } from "pinia";
import { store } from "@/store";
import {
  i18n,
  ensureLocaleMessages,
  isLocale,
  loadStoredLocale,
  persistLocale,
  type Locale
} from "@/locales";
import { router } from "@/router";
import { getConfig } from "@/config";
import { usePermissionStoreHook } from "./permission";
import { useMultiTagsStoreHook } from "./multiTags";

type MetaLike = Record<string, any>;
type RouteLike = { meta?: MetaLike; children?: RouteLike[] };

/**
 * 按当前语言重写单个 meta.title。
 * - titleKey:代码静态路由(常显菜单/框架页)指向 framework/common 词表键
 * - titleI18n:后端下发菜单 {zh,en,ko} 原文映射(全程保留,切换时取当前语言)
 * 渲染点(侧栏/面包屑/标签页/搜索/浏览器标题)只读 meta.title,重写即全量生效。
 */
function rewriteMetaTitle(meta: MetaLike | undefined, locale: Locale): void {
  if (!meta || typeof meta.title !== "string") return;
  if (typeof meta.titleKey === "string" && meta.titleKey) {
    const text = i18n.global.te(meta.titleKey)
      ? String(i18n.global.t(meta.titleKey))
      : meta.title;
    if (text !== meta.title) meta.title = text;
    return;
  }
  const map = meta.titleI18n as Record<string, unknown> | undefined;
  if (map && typeof map === "object") {
    const next = map[locale] ?? map.zh ?? map.en;
    if (typeof next === "string" && next !== meta.title) meta.title = next;
  }
}

function walkTitles(records: RouteLike[] | undefined, locale: Locale): void {
  records?.forEach(r => {
    rewriteMetaTitle(r.meta, locale);
    walkTitles(r.children, locale);
  });
}

function applyLocale(locale: Locale): void {
  i18n.global.locale.value = locale;
  document.documentElement.lang =
    locale === "zh" ? "zh-CN" : locale === "en" ? "en-US" : "ko-KR";
  // 已注册路由(含动态菜单;meta 与 wholeMenus 同引用,重复遍历幂等)
  walkTitles(router.getRoutes() as unknown as RouteLike[], locale);
  walkTitles(usePermissionStoreHook().wholeMenus as RouteLike[], locale);
  // 已开标签页(fixed tag 等独立对象,含 titleKey 时同步重写)
  walkTitles(useMultiTagsStoreHook().multiTags as RouteLike[], locale);
  // 浏览器标签页标题即时跟随(与路由守卫同规则,无需等下次跳转)。
  // 注意:currentRoute.meta 是导航时的合并快照,读 matched 末级 record.meta
  // (与 walkTitles 重写的是同一对象)才能拿到新语言标题。
  const matched = router.currentRoute.value.matched;
  const metaTitle = matched.length
    ? matched[matched.length - 1].meta?.title
    : undefined;
  if (typeof metaTitle === "string" && metaTitle) {
    const siteTitle = getConfig().Title;
    document.title = siteTitle ? `${metaTitle} | ${siteTitle}` : metaTitle;
  }
}

export const useLocaleStore = defineStore("pure-locale", {
  state: () => ({
    locale: loadStoredLocale() as Locale
  }),
  actions: {
    /** 应用持久化语言(启动时调用;非 zh 需先按需加载词表;登录后动态菜单由 reapply 覆盖) */
    init() {
      void ensureLocaleMessages(this.locale).then(() =>
        applyLocale(this.locale)
      );
    },
    /** 按当前语言重译全部标题(登录/动态菜单构建完成后调用) */
    reapply() {
      applyLocale(this.locale);
    },
    /**
     * 切换语言:按需加载目标语言(含回退链上游)词表后应用。
     * 快速连切竞态:apply 前校验仍为当前语言,过期结果不落地。
     */
    setLocale(locale: Locale) {
      if (!isLocale(locale)) return;
      this.locale = locale;
      persistLocale(locale);
      void ensureLocaleMessages(locale).then(() => {
        if (this.locale === locale) applyLocale(locale);
      });
    }
  }
});

export function useLocaleStoreHook() {
  return useLocaleStore(store);
}
