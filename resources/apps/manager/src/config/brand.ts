import { reactive } from "vue";
import { storageLocal } from "@pureadmin/utils";
import { responsiveStorageNameSpace, setConfig } from "@/config";
import { brandInfo, type BrandVO } from "@/api/brand";
import { applyRadius } from "@/layout/hooks/useUiPreferences";
import {
  applyThemePack,
  forceRepaint,
  readStoredThemePack
} from "@/layout/hooks/useThemePack";

/**
 * 站点品牌运行时配置(后台「系统配置 → 客户端配置」的 brand.* 键)。
 * 启动后异步拉取一次:成功则覆盖全局标题后缀(router 导航自动使用)与
 * favicon/登录页文案;失败/未配置/接口不可用静默保留内置默认,绝不阻断首屏。
 */

/** 内置默认(与内置默认平台配置 Title / 登录页写死文案同源) */
const DEFAULTS: BrandVO = {
  name: "Axon",
  login_subtitle: "登录 Axon 控制台,继续你的工作",
  footer: "© 2026 Axon Framework. All rights reserved.",
  logo_url: "",
  logo_id: "",
  primary_color: "",
  radius: 8,
  theme_pack: "graphite",
  demo_enabled: false,
  demo_username: "",
  demo_password: ""
};

const BRAND_HEX = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/;

/** 按品牌主色相对亮度选可读前景：亮色用深墨，暗色用白。 */
function readableInk(hex: string): string {
  const raw =
    hex.length === 4
      ? hex
          .slice(1)
          .split("")
          .map(c => c + c)
          .join("")
      : hex.slice(1);
  const r = parseInt(raw.slice(0, 2), 16) / 255;
  const g = parseInt(raw.slice(2, 4), 16) / 255;
  const b = parseInt(raw.slice(4, 6), 16) / 255;
  const lin = (c: number) =>
    c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
  const l = 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
  const white = 1.05 / (l + 0.05);
  const dark = (l + 0.05) / 0.05;
  return white >= dark ? "#fff" : "#0b0f16";
}

/** 读取本地偏好（用于判断用户是否显式改过圆角/主题包）。 */
function readConfigure(): StorageConfigs | undefined {
  return storageLocal().getItem<StorageConfigs>(
    `${responsiveStorageNameSpace()}configure`
  );
}

/** 品牌主色：写入 `--pack-primary` 覆盖主题包主色；空=恢复主题包主色。 */
export function applyBrandPrimary(value?: string): void {
  const color = (value ?? "").trim();
  const root = document.documentElement;
  if (BRAND_HEX.test(color)) {
    root.style.setProperty("--pack-primary", color);
    root.style.setProperty("--axon-on-primary", readableInk(color));
  } else {
    root.style.removeProperty("--pack-primary");
    root.style.removeProperty("--axon-on-primary");
  }
  requestAnimationFrame(forceRepaint);
}

/** 读迁移后的用户圆角偏好标志（直接读持久化，避免注入对象早于迁移）。 */
export function readRadiusTouched(): boolean {
  return readConfigure()?.radiusTouched === true;
}

/** 升级迁移：老版本只存了 radius，没有 radiusTouched；非默认值视为用户已选择。 */
export function migrateRadiusTouched(defaultRadius = 8): void {
  const configure = readConfigure();
  if (!configure || typeof configure.radiusTouched === "boolean") return;
  configure.radiusTouched =
    typeof configure.radius === "number" && configure.radius !== defaultRadius;
  storageLocal().setItem(`${responsiveStorageNameSpace()}configure`, configure);
}

/** 品牌默认圆角：仅用户没动过圆角时生效，用户偏好优先。 */
function applyBrandRadius(value?: number): void {
  const radius = Number.isFinite(value) ? Number(value) : DEFAULTS.radius;
  if (readConfigure()?.radiusTouched) return;
  applyRadius(radius);
  // 品牌默认值落回偏好存储，保证下次启动/偏好面板读到的是实际生效值；
  // 不写 radiusTouched：品牌以后改默认值时仍能继续跟随。
  const configure = readConfigure();
  if (
    configure &&
    (configure.radius !== radius ||
      typeof configure.radiusTouched !== "boolean")
  ) {
    configure.radius = radius;
    // 品牌默认值仍保持“可跟随”，不能写成用户已选择。
    configure.radiusTouched = false;
    storageLocal().setItem(
      `${responsiveStorageNameSpace()}configure`,
      configure
    );
  }
}

/** 响应式品牌信息:模板直接绑定,后台改值后刷新即换新 */
export const brandState = reactive<BrandVO>({ ...DEFAULTS });

/**
 * 打包内置默认 logo(public/logo.webp),后台未配置 brand.logo 时的兜底。
 * 必须经 import.meta.url 交给 Vite 解析:SPA 部署在子路径(/manager/)下,
 * 写死 "/logo.webp" 会指向站点根 → 404(登录页曾因此裂图,侧栏/顶栏因走 Vite 重写而正常)。
 * 登录页 / 侧边栏 / 顶栏共用本常量,勿再写死绝对路径。
 */
export const DEFAULT_LOGO_URL = new URL("/logo.webp", import.meta.url).href;

let loaded = false;
let loadingPromise: Promise<void> | null = null;

/** 应用品牌到文档:标题后缀(经 $config.Title,router afterEach 消费)与 favicon */
function applyDocBrand(): void {
  setConfig({ Title: brandState.name });
  // 当前页标题立即换后缀(不必等下次路由导航):已带 "| 旧名" 形态则替换后缀;
  // 无后缀形态(登录页等)且标题仍是旧站名时直接覆盖
  if (document.title.includes(" | ")) {
    const prefix = document.title.split(" | ")[0];
    document.title = `${prefix} | ${brandState.name}`;
  } else if (document.title && document.title !== brandState.name) {
    document.title = brandState.name;
  }
  // favicon 换站点 logo(加时间戳破缓存;未配置保持内置)。
  // signed URL 自带 query,必须用 URL API 追加参数——直接拼 "?v=" 会把签名拼坏。
  if (brandState.logo_url) {
    let href = brandState.logo_url;
    try {
      const u = new URL(href, window.location.href);
      u.searchParams.set("v", String(Date.now()));
      href = u.toString();
    } catch {
      // 非法 URL 原样使用(保持旧行为)
    }
    document
      .querySelectorAll<HTMLLinkElement>('link[rel="icon"]')
      .forEach(link => {
        link.href = href;
      });
  }
}

/** 拉取后台品牌配置(幂等:仅首拉生效;失败静默,后续调用不重试风暴) */
export function loadBrand(): Promise<void> {
  if (loaded) return Promise.resolve();
  if (loadingPromise) return loadingPromise;
  loadingPromise = brandInfo()
    .then((res: any) => {
      if (!res?.success || !res.data) return;
      const b = res.data as BrandVO;
      brandState.name = b.name || DEFAULTS.name;
      brandState.login_subtitle = b.login_subtitle || DEFAULTS.login_subtitle;
      brandState.footer = b.footer || DEFAULTS.footer;
      brandState.logo_url = b.logo_url || "";
      brandState.primary_color = b.primary_color || "";
      brandState.radius = Number.isFinite(b.radius)
        ? Number(b.radius)
        : DEFAULTS.radius;
      brandState.theme_pack = b.theme_pack || DEFAULTS.theme_pack;
      brandState.demo_enabled = Boolean(b.demo_enabled);
      brandState.demo_username = b.demo_username || "";
      brandState.demo_password = b.demo_password || "";
      loaded = true;
      applyDocBrand();
      // 品牌默认主题包只在用户没显式选过时生效；主色始终可覆盖主题包主色。
      if (!readStoredThemePack()) applyThemePack(brandState.theme_pack);
      applyBrandPrimary(brandState.primary_color);
      applyBrandRadius(brandState.radius);
    })
    .catch(() => {
      // 后端不可达/接口异常:保持内置默认,不阻塞页面
    });
  return loadingPromise;
}
