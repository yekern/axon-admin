import { createI18n } from "vue-i18n";
import zhCommon from "./zh/common";
import zhFramework from "./zh/framework";
import zhError from "./zh/error";
import zhCn from "element-plus/es/locale/lang/zh-cn";
import en from "element-plus/es/locale/lang/en";
import ko from "element-plus/es/locale/lang/ko";

/** 语言枚举(唯一声明点;新增语言=此处 + core/local 补文件 + 懒加载 glob 模式) */
export const SUPPORT_LOCALES = ["zh", "en", "ko"] as const;
export type Locale = (typeof SUPPORT_LOCALES)[number];

// 语言自称(用于语言切换按钮 title/下拉全名展示;zh 明确为简体,
// 未来若加繁体 zh-TW 在此补条目并新增对应词表与 EL_LOCALES 映射)
export const LOCALE_NAMES: Record<Locale, string> = {
  zh: "简体中文",
  en: "English",
  ko: "한국어"
};

const STORAGE_KEY = "axon-locale";

/** element-plus 组件语言跟随(日期选择器等) */
const EL_LOCALES: Record<Locale, typeof zhCn> = { zh: zhCn, en, ko };

/** zh 词表(默认语言 + 全量回退兜底):同步 eager,首屏必需 */
const zhCore = { common: zhCommon, framework: zhFramework };
const zhErrorFlat = zhError;

/**
 * 模块 local 文件 -> 命名空间:
 * ../views/system/local/zh.ts -> system;../components/RePagination/local/en.ts -> rePagination。
 * 路径唯一 => 命名空间唯一,模块间 key 冲突结构上不可能。
 */
function namespaceOf(path: string): string {
  const m = path.match(/\/(?:views|components)\/([^/]+)\/local\/[^.]+\.ts$/);
  if (!m) return "";
  const dir = m[1];
  return dir.charAt(0).toLowerCase() + dir.slice(1);
}

/** zh 模块词表(与 core 同包,首屏同步) */
const zhModules = import.meta.glob(
  ["../views/**/local/zh.ts", "../components/**/local/zh.ts"],
  { eager: true, import: "default" }
) as Record<string, Record<string, string>>;

/** en/ko 词表懒加载:首屏不携带非当前语言,切换语言时才按需 import(各 local 文件独立 chunk) */
const lazyCore = import.meta.glob("./{en,ko}/*.ts") as Record<
  string,
  () => Promise<{ default: object }>
>;
const lazyModules = import.meta.glob([
  "../views/**/local/{en,ko}.ts",
  "../components/**/local/{en,ko}.ts"
]) as Record<string, () => Promise<{ default: Record<string, string> }>>;

/** 同步组装 zh 消息:core + 模块词表 + 错误码表扁平(err.<code>),首屏即用 */
function collectZhSync(): Record<string, unknown> {
  const messages: Record<string, unknown> = {
    common: zhCore.common,
    framework: zhCore.framework,
    el: EL_LOCALES.zh.el
  };
  Object.entries(zhModules).forEach(([path, words]) => {
    const ns = namespaceOf(path);
    if (ns) messages[ns] = words;
  });
  Object.assign(messages, zhErrorFlat);
  return messages;
}

/** 异步加载并注册一种语言(en/ko;zh 已同步注册,只作缓存查询) */
const messagesCache = new Map<Locale, Record<string, unknown>>();
messagesCache.set("zh", collectZhSync());

async function loadLanguage(lang: Locale): Promise<Record<string, unknown>> {
  const cached = messagesCache.get(lang);
  if (cached) return cached;
  const messages: Record<string, unknown> = {};
  const prefix = `./${lang}/`;
  for (const [path, loader] of Object.entries(lazyCore)) {
    if (!path.startsWith(prefix)) continue;
    const mod = await loader();
    const file = path.slice(prefix.length, -3); // common|framework|error
    if (file === "error") {
      Object.assign(messages, mod.default); // err.* 扁平
    } else if (file === "common" || file === "framework") {
      messages[file] = mod.default;
    }
  }
  await Promise.all(
    Object.entries(lazyModules)
      .filter(([path]) => path.endsWith(`/local/${lang}.ts`))
      .map(async ([path, loader]) => {
        const ns = namespaceOf(path);
        if (!ns) return;
        const mod = await loader();
        messages[ns] = mod.default;
      })
  );
  messages.el = EL_LOCALES[lang].el;
  messagesCache.set(lang, messages);
  return messages;
}

/**
 * 确保某语言(及回退链上游)消息已注册:目标语言 + en(非 zh) + zh。
 * 调用时机:启动语言非 zh、用户切换语言——先注册消息再切 i18n.global.locale。
 */
export async function ensureLocaleMessages(lang: Locale): Promise<void> {
  const need = [lang];
  if (lang !== "en") need.push("en");
  if (lang !== "zh") need.push("zh");
  for (const l of need) {
    const msgs = await loadLanguage(l);
    // 覆盖初始空壳(zh 为同内容幂等重设)
    i18n.global.setLocaleMessage(l, msgs);
  }
}

export function isLocale(v: unknown): v is Locale {
  return SUPPORT_LOCALES.includes(v as Locale);
}

export function loadStoredLocale(): Locale {
  const v = localStorage.getItem(STORAGE_KEY);
  return isLocale(v) ? v : "zh";
}

export function persistLocale(locale: Locale): void {
  localStorage.setItem(STORAGE_KEY, locale);
}

export function elLocaleOf(locale: Locale): typeof zhCn {
  return EL_LOCALES[locale];
}

/** i18n 实例:zh 全量同步注册(默认+兜底);en/ko 先注册空壳占位(类型/回退链可用),
 *  词表内容由 ensureLocaleMessages 按需加载后 setLocaleMessage 覆盖 */
export const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: loadStoredLocale(),
  fallbackLocale: { en: ["zh"], ko: ["en", "zh"] },
  messages: {
    zh: collectZhSync(),
    en: {},
    ko: {}
  }
});

export default i18n;
