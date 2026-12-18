import type { App } from "vue";

/**
 * 内置平台默认配置。
 * 动态站点品牌(Title/主题/主色/圆角等)由 /admin/api/brand 在启动后覆盖；
 * 账号布局/外观偏好仍由响应式 storage(storageLocal)保存。
 */
const DEFAULT_PLATFORM_CONFIG: PlatformConfigs = {
  Version: "6.2.0",
  ApiBaseUrl: "",
  Title: "Axon",
  FixedHeader: true,
  HiddenSideBar: false,
  MultiTagsCache: false,
  KeepAlive: true,
  Layout: "vertical",
  Theme: "light",
  DarkMode: false,
  OverallStyle: "light",
  Grey: false,
  Weak: false,
  HideTabs: false,
  HideFooter: false,
  Stretch: false,
  SidebarStatus: true,
  EpThemeColor: "#409EFF",
  ShowLogo: true,
  ShowModel: "chrome",
  Radius: 8,
  FontSize: 14,
  Motion: "standard",
  MenuArrowIconNoTransition: false,
  CachingAsyncRoutes: false,
  TooltipEffect: "light",
  ResponsiveStorageNameSpace: "responsive-",
  MenuSearchHistory: 6
};

let config: object = {};

const setConfig = (cfg?: unknown) => {
  config = Object.assign(config, cfg);
};

const getConfig = (key?: string): PlatformConfigs => {
  if (typeof key === "string") {
    const arr = key.split(".");
    if (arr && arr.length) {
      let data = config;
      arr.forEach(v => {
        if (data && typeof data[v] !== "undefined") {
          data = data[v];
        } else {
          data = null;
        }
      });
      return data;
    }
  }
  return config;
};

/** 注入项目全局配置(不再请求 public/platform-config.json) */
export const getPlatformConfig = async (app: App): Promise<PlatformConfigs> => {
  setConfig({ ...DEFAULT_PLATFORM_CONFIG });
  const cfg = getConfig();
  app.config.globalProperties.$config = cfg;
  return cfg;
};

/** 管理后台 API 根地址：可由 setConfig({ ApiBaseUrl }) 运行时覆盖 */
export const getApiBaseUrl = (): string => {
  const value = getConfig("ApiBaseUrl");
  return typeof value === "string" ? value : "";
};

/** 本地响应式存储的命名空间 */
const responsiveStorageNameSpace = () => getConfig().ResponsiveStorageNameSpace;

export { getConfig, setConfig, responsiveStorageNameSpace };
