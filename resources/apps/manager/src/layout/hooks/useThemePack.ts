/**
 * 主题包：三套完整品牌主题（主色 + 表面/文本/边框 + 图表色板 + 侧栏）。
 *
 * 颜色本体在 `style/theme-packs.scss`，这里只负责：
 * ① 把 `html[data-theme-pack]` 写到根节点；② 从本地偏好读取/回退；
 * ③ 给偏好设置面板提供可渲染的元数据。切换主题包不需要重建 Element Plus 色阶，
 *    主色派生由 CSS `!important` 覆盖 pure-admin 的 inline 变量完成。
 */
import { storageLocal } from "@pureadmin/utils";
import { responsiveStorageNameSpace } from "@/config";

export type ThemePackId = "graphite" | "porcelain" | "midnight";

export const DEFAULT_THEME_PACK: ThemePackId = "graphite";

export const THEME_PACK_IDS: readonly ThemePackId[] = [
  "graphite",
  "porcelain",
  "midnight"
];

export interface ThemePackMeta {
  id: ThemePackId;
  labelKey: string;
  descKey: string;
  /** 偏好设置卡片主色 */
  primary: string;
  /** 预览色块：主色 / 画布 / 文本 */
  preview: [string, string, string];
}

export const THEME_PACKS: readonly ThemePackMeta[] = [
  {
    id: "graphite",
    labelKey: "framework.setting.themePackGraphite",
    descKey: "framework.setting.themePackGraphiteTip",
    primary: "#2563eb",
    preview: ["#2563eb", "#f6f7f9", "#101828"]
  },
  {
    id: "porcelain",
    labelKey: "framework.setting.themePackPorcelain",
    descKey: "framework.setting.themePackPorcelainTip",
    primary: "#0f766e",
    preview: ["#0f766e", "#f7f6f3", "#1f2933"]
  },
  {
    id: "midnight",
    labelKey: "framework.setting.themePackMidnight",
    descKey: "framework.setting.themePackMidnightTip",
    primary: "#c2410c",
    preview: ["#c2410c", "#0b1220", "#fff"]
  }
];

export function isThemePack(value: unknown): value is ThemePackId {
  return (
    typeof value === "string" && THEME_PACK_IDS.includes(value as ThemePackId)
  );
}

/** 写入根节点；非法/未配置回退 graphite */
export function applyThemePack(value?: string): ThemePackId {
  const id = isThemePack(value) ? value : DEFAULT_THEME_PACK;
  document.documentElement.setAttribute("data-theme-pack", id);
  requestAnimationFrame(forceRepaint);
  return id;
}

/** 主题包/明暗切换后强制一次合成层重绘：
    画布底与 NeuroBackground canvas 同层，仅改 CSS 变量时部分边距会残留旧像素。 */
export function forceRepaint(): void {
  const el = document.body;
  el.style.transform = "translateZ(0)";
  window.setTimeout(() => {
    el.style.transform = "";
  }, 120);
}

/** 用户显式选过的主题包；没选过返回 null（品牌默认主题包生效）。 */
export function readStoredThemePack(): ThemePackId | null {
  const configure = storageLocal().getItem<StorageConfigs>(
    `${responsiveStorageNameSpace()}configure`
  );
  return isThemePack(configure?.themePack) ? configure.themePack : null;
}

/** 从本地偏好读取（首次启动未初始化时回退默认） */
export function readThemePack(): ThemePackId {
  return readStoredThemePack() ?? DEFAULT_THEME_PACK;
}
