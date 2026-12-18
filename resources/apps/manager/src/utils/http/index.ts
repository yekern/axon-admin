import Axios, {
  type AxiosInstance,
  type AxiosRequestConfig,
  type CustomParamsSerializer
} from "axios";
import type {
  PureHttpError,
  RequestMethods,
  PureHttpResponse,
  PureHttpRequestConfig
} from "./types";
import { stringify } from "qs";
import { ElMessage } from "element-plus";
import Cookies from "js-cookie";
import { getToken, formatToken, removeToken } from "@/utils/auth";
import { useUserStoreHook } from "@/store/modules/user";
import { i18n } from "@/locales";

/** Axon 统一响应信封（code/message/data/request_id），兼容旧 success 字段。 */
interface EnvelopeLike {
  success?: boolean;
  code?: number;
  message?: string;
  data?: unknown;
  pagination?: { total?: number; page?: number; page_size?: number };
  request_id?: string;
  [key: string]: unknown;
}

/**
 * 把 Axon 标准信封归一化为页面既有约定：
 * - code===0 视为成功（补 success=true）；业务失败（HTTP 4xx/5xx 信封）补 success=false；
 * - request_id 缺失时从 X-Request-Id 响应头补齐。
 * 非 JSON 信封（Blob/数组/无数字 code）返回 undefined，保持原样。
 */
function normalizeEnvelope(
  raw: unknown,
  headers?: Record<string, unknown>
): EnvelopeLike | undefined {
  if (
    !raw ||
    typeof raw !== "object" ||
    raw instanceof Blob ||
    Array.isArray(raw)
  ) {
    return undefined;
  }
  const body = raw as EnvelopeLike;
  if (typeof body.code !== "number") return undefined;
  if (typeof body.success !== "boolean") body.success = body.code === 0;
  // Axon 标准分页在信封顶层返回 pagination；页面既有代码读取 data.items/total。
  if (body.code === 0 && body.pagination && Array.isArray(body.data)) {
    body.data = {
      items: body.data,
      total: body.pagination.total ?? 0,
      page: body.pagination.page ?? 1,
      page_size: body.pagination.page_size ?? 20
    };
  }
  if (!body.request_id && headers) {
    const rid = headers["x-request-id"];
    if (typeof rid === "string" && rid) body.request_id = rid;
  }
  return body;
}

// 相关配置请参考：www.axios-js.com/zh-cn/docs/#axios-request-config-1
const defaultConfig: AxiosRequestConfig = {
  // 请求超时时间
  timeout: 10000,
  headers: {
    Accept: "application/json, text/plain, */*",
    "Content-Type": "application/json",
    "X-Requested-With": "XMLHttpRequest"
  },
  // 数组格式参数序列化（https://github.com/axios/axios/issues/5142）
  paramsSerializer: {
    serialize: stringify as unknown as CustomParamsSerializer
  }
};

class PureHttp {
  constructor() {
    this.httpInterceptorsRequest();
    this.httpInterceptorsResponse();
  }

  /** `token`过期后，暂存待执行的请求(刷新成功注入新 token 重放/失败放行交服务端判定) */
  private static retryRequests: Array<{
    config: PureHttpRequestConfig;
    resolve: (config: PureHttpRequestConfig) => void;
    reject: (reason?: unknown) => void;
  }> = [];

  /** 防止重复刷新`token` */
  private static isRefreshing = false;

  /** 会话失效/正在登出:阻止刷新失败后的请求风暴与重复跳转 */
  private static sessionExpired = false;
  private static kickedAt = 0;

  /** 初始化配置对象 */
  private static initConfig: PureHttpRequestConfig = {};

  /** 保存当前`Axios`实例对象 */
  private static axiosInstance: AxiosInstance = Axios.create(defaultConfig);

  /** 重连原始请求:注册为待重放请求 */
  private static retryOriginalRequest(config: PureHttpRequestConfig) {
    const { promise, resolve, reject } =
      Promise.withResolvers<PureHttpRequestConfig>();
    PureHttp.retryRequests.push({ config, resolve, reject });
    return promise;
  }

  /**
   * 刷新完成:成功时给排队请求注入新 token 重放;失败时**拒绝**队列。
   * 旧实现失败也放行,导致同一批请求再打一轮 10002、刷新失败后仍不断请求后端。
   */
  private static settleRetryRequests(token?: string) {
    PureHttp.retryRequests.forEach(({ config, resolve, reject }) => {
      if (token) {
        config.headers["Authorization"] = formatToken(token);
        resolve(config);
      } else {
        reject(new Error("登录已过期"));
      }
    });
    PureHttp.retryRequests = [];
  }

  /**
   * 登录态失效处理:后端鉴权失败恒 HTTP 200,凭业务码 10002 判定。
   * 清除本地凭证并跳转登录页;2 秒冷却防止并发请求重复跳转。
   */
  private static handleUnauthorized(forceReload = false): void {
    // 已进入登出流程且不是「必须强制刷新」时直接返回,避免并发 10002 反复弹窗/跳转
    if (PureHttp.sessionExpired && !forceReload) return;
    const first = !PureHttp.sessionExpired;
    PureHttp.sessionExpired = true;
    PureHttp.kickedAt = Date.now();
    if (first) {
      // 文案走词表(三语),避免硬编码中文
      ElMessage.error(i18n.global.t("framework.login.expired"));
    }
    // logOut 内部会清 store/路由;任何一步异常都不能阻断后续兜底清理与跳转
    try {
      useUserStoreHook().logOut();
    } catch (error) {
      console.error("[auth] logOut failed", error);
    }
    try {
      removeToken();
    } catch (error) {
      console.error("[auth] removeToken failed", error);
    }
    // 直接清一次原始存储:即便 store/storage 封装异常,也不能留下旧会话
    try {
      Cookies.remove("authorized-token");
      Cookies.remove("multiple-tabs");
      localStorage.removeItem("user-info");
    } catch {
      // 浏览器隐私模式等场景忽略
    }
    // refresh 也失效时 forceReload=true:hash 回登录后整页重载,
    // 绕开可能残留的内存态/失效路由,确保一定回到登录页。
    window.setTimeout(() => {
      if (!window.location.hash.startsWith("#/login")) {
        window.location.hash = "#/login";
      }
      if (forceReload) window.location.reload();
    }, 0);
    // 兜底:500ms 后仍不在登录页(路由守卫/动态路由异常),强制整页刷新
    window.setTimeout(() => {
      if (!window.location.hash.startsWith("#/login")) {
        window.location.reload();
      }
    }, 500);
  }

  /** 请求拦截 */
  private httpInterceptorsRequest(): void {
    PureHttp.axiosInstance.interceptors.request.use(
      async (config: PureHttpRequestConfig): Promise<any> => {
        // 把当前界面语言传给后端（动态菜单标题/消息按同一语言返回）
        if (config.headers && i18n.global.locale.value) {
          config.headers["Accept-Language"] = String(
            i18n.global.locale.value
          );
        }
        // 优先判断post/get等方法是否传入回调，否则执行初始化设置等回调
        if (typeof config.beforeRequestCallback === "function") {
          config.beforeRequestCallback(config);
          return config;
        }
        if (PureHttp.initConfig.beforeRequestCallback) {
          PureHttp.initConfig.beforeRequestCallback(config);
          return config;
        }
        /** 请求白名单，放置一些不需要`token`的接口（通过设置请求白名单，防止`token`过期后再请求造成的死循环问题） */
        const whiteList = [
          "/refresh",
          "/login",
          "/captcha",
          "/auth/2fa/bind/setup",
          "/auth/2fa/bind/activate",
          "/brand"
        ];
        return whiteList.some(url => config.url.endsWith(url))
          ? config
          : new Promise((resolve, reject) => {
              const data = getToken();
              // 重新登录后(拿到了新的、未过期的 accessToken)允许请求继续
              if (
                PureHttp.sessionExpired &&
                data?.accessToken &&
                parseInt(data.expires) - Date.now() > 0
              ) {
                PureHttp.sessionExpired = false;
              }
              // 会话已判定失效:不再发请求/不再刷新,直接拒绝(等待整页回登录)
              if (PureHttp.sessionExpired) {
                reject(new Error("登录已过期"));
                return;
              }
              if (data) {
                const now = new Date().getTime();
                // 没有 accessToken(cookie 已过期、只剩 localStorage 的 refresh 信息)
                // 同样视为已过期,不能带 "Bearer undefined" 去撞 10002。
                const expired =
                  !data.accessToken || parseInt(data.expires) - now <= 0;
                if (expired) {
                  if (!data.refreshToken) {
                    PureHttp.settleRetryRequests();
                    PureHttp.handleUnauthorized(true);
                    reject(new Error("登录已过期"));
                    return;
                  }
                  if (!PureHttp.isRefreshing) {
                    PureHttp.isRefreshing = true;
                    // token过期:刷新成功后排队请求统一注入新 token 重放;
                    // 刷新失败(refreshToken 也失效)放行排队请求,由服务端 10002 统一登出
                    useUserStoreHook()
                      .handRefreshToken({ refreshToken: data.refreshToken })
                      .then(res => {
                        PureHttp.settleRetryRequests(res.data.accessToken);
                      })
                      .catch(() => {
                        // 刷新失败(refresh 也过期/被吊销):拒绝队列 + 强制整页回登录
                        PureHttp.settleRetryRequests();
                        PureHttp.handleUnauthorized(true);
                      })
                      .finally(() => {
                        PureHttp.isRefreshing = false;
                      });
                  }
                  resolve(PureHttp.retryOriginalRequest(config));
                } else {
                  config.headers["Authorization"] = formatToken(
                    data.accessToken
                  );
                  resolve(config);
                }
              } else {
                resolve(config);
              }
            });
      },
      error => {
        return Promise.reject(error);
      }
    );
  }

  /** 登录态失效统一处理（Axon 信封 code=10002，/login 自身失败除外）。 */
  private static handleEnvelope(body: EnvelopeLike, url?: string): void {
    if (
      body.success === false &&
      body.code === 10002 &&
      !url?.endsWith("/login")
    ) {
      // refresh 接口自身 10002 表示会话彻底失效:强制整页回登录
      PureHttp.handleUnauthorized(!!url?.endsWith("/refresh"));
    }
  }

  /** 响应拦截 */
  private httpInterceptorsResponse(): void {
    const instance = PureHttp.axiosInstance;
    instance.interceptors.response.use(
      (response: PureHttpResponse) => {
        const $config = response.config;
        // Axon 标准信封：code===0 成功；归一化 success 供既有调用点使用。
        const body = normalizeEnvelope(
          response.data,
          response.headers as unknown as Record<string, unknown>
        );
        if (body) PureHttp.handleEnvelope(body, $config.url);
        // 优先判断post/get等方法是否传入回调，否则执行初始化设置等回调
        if (typeof $config.beforeResponseCallback === "function") {
          $config.beforeResponseCallback(response);
          return response.data;
        }
        if (PureHttp.initConfig.beforeResponseCallback) {
          PureHttp.initConfig.beforeResponseCallback(response);
          return response.data;
        }
        return response.data;
      },
      (error: PureHttpError) => {
        const $error = error;
        $error.isCancelRequest = Axios.isCancel($error);
        // 非 200 / 网络错误拿不到统一响应体,从响应头补 request_id 便于排查。
        const requestId = $error.response?.headers?.["x-request-id"];
        if (requestId && $error.message) {
          $error.message = `${$error.message} [request_id: ${requestId}]`;
        }
        // Axon 契约：业务失败是带统一信封的 HTTP 4xx/5xx。归一化后 resolve，
        // 页面继续走 isOk/errText 与业务码分支（网络错误/非信封错误仍 reject）。
        const body = normalizeEnvelope(
          $error.response?.data,
          $error.response?.headers as unknown as Record<string, unknown>
        );
        if (body) {
          PureHttp.handleEnvelope(body, $error.config?.url);
          return body;
        }
        return Promise.reject($error);
      }
    );
  }

  /** 通用请求工具函数 */
  public request<T>(
    method: RequestMethods,
    url: string,
    param?: AxiosRequestConfig,
    axiosConfig?: PureHttpRequestConfig
  ): Promise<T> {
    const config = {
      method,
      url,
      ...param,
      ...axiosConfig
    } as PureHttpRequestConfig;

    // 单独处理自定义请求/响应回调
    return new Promise((resolve, reject) => {
      PureHttp.axiosInstance
        .request(config)
        .then((response: undefined) => {
          resolve(response);
        })
        .catch(error => {
          reject(error);
        });
    });
  }
}

export const http = new PureHttp();
