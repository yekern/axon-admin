import { i18n } from "@/locales";
import type { Locale } from "@/locales";

/**
 * DB 动态文案(菜单/字典等 i18n JSON 列输出的 {zh,en,ko} map)按当前语言取值:
 * map[当前语言] ?? map.zh ?? 中文字段回退。响应式:在模板/计算属性中使用时
 * 语言切换会触发重渲染(依赖 i18n.global.locale)。
 */
export function i18nText(
  i18nMap: Record<string, string> | null | undefined,
  fallback = ""
): string {
  if (!i18nMap) return fallback;
  const locale = i18n.global.locale.value as Locale;
  return i18nMap[locale] || i18nMap.en || i18nMap.zh || fallback;
}
