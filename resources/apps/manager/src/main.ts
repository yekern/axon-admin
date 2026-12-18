import App from "./App.vue";
import router from "./router/index.js";
import { setupStore } from "@/store";
import { i18n } from "./locales";
import { useLocaleStoreHook } from "@/store/modules/locale";
import { getConfig, getPlatformConfig } from "./config/index.js";
import { loadBrand } from "./config/brand.js";
import { initTableHeaderTitle } from "./utils/tableHeaderTitle";
import { MotionPlugin } from "@vueuse/motion";
// import { useEcharts } from "@/plugins/echarts";
import { createApp, type Directive } from "vue";
import { useElementPlus } from "@/plugins/elementPlus";
import { injectResponsiveStorage } from "@/utils/responsive";
import { applyThemePack, readThemePack } from "@/layout/hooks/useThemePack";
import { migrateRadiusTouched } from "@/config/brand";

import Table from "@pureadmin/table";
// import PureDescriptions from "@pureadmin/descriptions";

// 引入重置样式
import "./style/reset.scss";
// 导入公共样式
import "./style/index.scss";
// 一定要在main.ts中导入tailwind.css，防止vite每次hmr都会请求src/style/index.scss整体css文件导致热更新慢的问题
import "./style/tailwind.css";
import "element-plus/dist/index.css";
// 导入字体图标
import "./assets/iconfont/iconfont.js";
import "./assets/iconfont/iconfont.css";

const app = createApp(App);

// 自定义指令
import * as directives from "@/directives";
Object.keys(directives).forEach(key => {
  app.directive(key, (directives as { [key: string]: Directive })[key]);
});

// 全局注册@iconify/vue图标库
import {
  IconifyIconOffline,
  IconifyIconOnline,
  FontIcon
} from "./components/ReIcon/index.js";
app.component("IconifyIconOffline", IconifyIconOffline);
app.component("IconifyIconOnline", IconifyIconOnline);
app.component("FontIcon", FontIcon);

// 全局注册页面布局组件
import PageLayout from "@/components/PageLayout/index.vue";
app.component("PageLayout", PageLayout);

// 全局注册表格工具栏组件
import TableBar from "@/components/TableBar/index.vue";
app.component("TableBar", TableBar);

// 全局注册统一表格外壳（Element Plus Table + 统一空态/loading）
import DataTable from "@/components/DataTable/index.vue";
app.component("DataTable", DataTable);

// 全局注册按钮级别权限组件
import { Auth } from "@/components/ReAuth";
import { Perms } from "@/components/RePerms";
app.component("Auth", Auth);
app.component("Perms", Perms);

// 全局注册vue-tippy
import "tippy.js/dist/tippy.css";
import "tippy.js/themes/light.css";
import VueTippy from "vue-tippy";
app.use(VueTippy);

getPlatformConfig(app).then(async config => {
  setupStore(app);
  app.use(i18n);
  useLocaleStoreHook().init();
  app.use(router);
  await router.isReady();
  // 老版本只有 radius 没有 radiusTouched：先迁移，再注入响应式 storage，
  // 避免品牌默认覆盖用户圆角，并让偏好面板读到迁移后的标志。
  migrateRadiusTouched(getConfig()?.Radius ?? 8);
  injectResponsiveStorage(app, config);
  // 主题包必须在挂载前写入根节点，避免首屏闪默认色
  applyThemePack(readThemePack());
  app.use(MotionPlugin).use(useElementPlus).use(Table, { i18n });
  // .use(PureDescriptions)
  // .use(useEcharts);
  app.mount("#app");
  // 后台站点品牌(站点名/登录页文案/favicon):fire-and-forget,失败静默回退内置默认
  loadBrand();
  // 表头省略(多语言长 label)悬停提示
  initTableHeaderTitle();
});
