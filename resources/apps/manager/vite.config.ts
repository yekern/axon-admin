import { getPluginsList } from "./build/plugins";
import { include, exclude } from "./build/optimize";
import { type UserConfigExport, type ConfigEnv, loadEnv } from "vite";
import {
  root,
  alias,
  wrapperEnv,
  pathResolve,
  __APP_INFO__
} from "./build/utils";

export default ({ mode }: ConfigEnv): UserConfigExport => {
  const { VITE_CDN, VITE_PORT, VITE_COMPRESSION, VITE_PUBLIC_PATH } =
    wrapperEnv(loadEnv(mode, root));
  return {
    base: VITE_PUBLIC_PATH,
    root,
    resolve: {
      alias
    },
    // 服务端渲染
    server: {
      // 端口号
      port: VITE_PORT,
      host: "0.0.0.0",
      // 本地跨域代理 https://cn.vitejs.dev/config/server-options.html#server-proxy
      // 后端地址默认本机 28080(根目录 config.toml [server] port)。
      // 需要临时换端口时:VITE_PROXY_TARGET=http://127.0.0.1:28090 pnpm dev
      proxy: {
        "/admin": process.env.VITE_PROXY_TARGET || "http://localhost:28080"
      },
      // 预热文件以提前转换和缓存结果，降低启动期间的初始页面加载时长并防止转换瀑布
      warmup: {
        clientFiles: ["./index.html", "./src/{views,components}/*"]
      }
    },
    plugins: getPluginsList(VITE_CDN, VITE_COMPRESSION),
    // https://cn.vitejs.dev/config/dep-optimization-options.html#dep-optimization-options
    optimizeDeps: {
      include,
      exclude
    },
    build: {
      // 输出到 Axon 静态目录 ([vite] public_dir=./public)，serve 时由 StaticHandler 提供 /manager/
      outDir: "../../../public/manager",
      emptyOutDir: true,
      // https://cn.vitejs.dev/guide/build.html#browser-compatibility
      target: "es2015",
      sourcemap: false,
      // 消除打包大小超过500kb警告
      chunkSizeWarningLimit: 4000,
      rollupOptions: {
        input: {
          index: pathResolve("./index.html", import.meta.url)
        },
        // 第三方产物(node_modules,@vueuse/core 等)里位置 Rollup 无法关联的
        // /*#__PURE__*/ 注释(如 dist 行首游离注释):纯 tree-shaking 提示丢失、
        // 无行为影响且产物不可改,静默该噪音警告(仅精确匹配,其它警告照常输出)
        onwarn(warning, warn) {
          if (
            warning.code === "INVALID_ANNOTATION" ||
            (warning.message &&
              warning.message.includes(
                "annotation that Rollup cannot interpret"
              ))
          ) {
            return;
          }
          warn(warning);
        },
        // 静态资源分类打包
        output: {
          chunkFileNames: "static/js/[name]-[hash].js",
          entryFileNames: "static/js/[name]-[hash].js",
          assetFileNames: "static/[ext]/[name]-[hash].[ext]",
          // 词表按语言合并:en/ko 各一个大 chunk(语言切换一次请求加载完,
          // 避免几十个小文件在 HTTP/1.1 下多次往返;zh 为入口同步依赖不受此管理)
          manualChunks(id) {
            // 预览器按文档类型独立成 chunk:只在真正打开对应类型预览时由
            // AttachmentPreview 的 import() 拉取,避免 6MB 的 pdf/xlsx/pptx 解析器
            // 混进入口或彼此合并(一个 2.8MB 的 PDF chunk 不应拖累 Excel/PPTX)。
            const office = id.match(
              /[\\/]@vue-office[\\/](pdf|docx|excel|pptx)[\\/]/
            );
            if (office) return `office-${office[1]}`;

            const m =
              id.match(
                /[\\/](?:views|components)[\\/].*[\\/]local[\\/](en|ko)\.ts$/
              ) || id.match(/[\\/]src[\\/]locales[\\/](en|ko)[\\/]/);
            if (m) return `i18n-${m[1]}`;
          }
        }
      }
    },
    define: {
      __INTLIFY_PROD_DEVTOOLS__: false,
      __APP_INFO__: JSON.stringify(__APP_INFO__)
    }
  };
};
