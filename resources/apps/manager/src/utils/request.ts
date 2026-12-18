import type { AxiosRequestConfig } from "axios";
import { http } from "@/utils/http";
import { BaseURLApi } from "@/utils/utils";

/**
 * API 层薄封装：统一拼接 BaseURLApi，并把 method 与 params/data 的位置固定下来。
 *
 * 只负责「路径 + 参数位置」，不改变 `@/utils/http` 的行为（token 注入、刷新、
 * 10002 统一登出、业务信封解析都在拦截器里）。api/*.ts 不再直接写 `http.request`。
 */

/** 普通请求配置：method/url/params/data 由下面的函数负责，其余原样透传。 */
export type RequestConfig = Omit<
  AxiosRequestConfig,
  "method" | "url" | "params" | "data"
>;

/** 上传配置：保留 params（module/visibility/upload_id 等控制字段走 query）。 */
export type UploadConfig = Omit<AxiosRequestConfig, "method" | "url" | "data">;

/**
 * GET：params 走 query。
 * @example get<ApiEnvelope<Page>>("user/page", { page: 1, page_size: 20 })
 */
export function get<T>(
  path: string,
  params?: AxiosRequestConfig["params"],
  config?: RequestConfig
): Promise<T> {
  return http.request<T>("get", BaseURLApi(path), { ...config, params });
}

/** POST：data 走 JSON body。 */
export function post<T>(
  path: string,
  data?: unknown,
  config?: RequestConfig
): Promise<T> {
  return http.request<T>("post", BaseURLApi(path), { ...config, data });
}

/** PUT：data 走 JSON body。 */
export function put<T>(
  path: string,
  data?: unknown,
  config?: RequestConfig
): Promise<T> {
  return http.request<T>("put", BaseURLApi(path), { ...config, data });
}

/** DELETE：params 走 query。用 `del` 避开 JS 保留字。 */
export function del<T>(
  path: string,
  params?: AxiosRequestConfig["params"],
  config?: RequestConfig
): Promise<T> {
  return http.request<T>("delete", BaseURLApi(path), { ...config, params });
}

/**
 * 文件上传：FormData 走 multipart body。
 *
 * 不要手写 `Content-Type: multipart/form-data`——boundary 必须由浏览器生成；
 * 控制字段（module/visibility/upload_id…）走第二个参数传给 `params`。
 */
export function upload<T>(
  path: string,
  formData: FormData,
  config?: UploadConfig
): Promise<T> {
  return http.request<T>("post", BaseURLApi(path), {
    ...config,
    data: formData,
    // http 默认 Content-Type 是 application/json，必须覆盖为 multipart；
    // axios 在浏览器里会把该值交给浏览器补 boundary（不要自己拼 boundary）。
    headers: { "Content-Type": "multipart/form-data", ...config?.headers }
  });
}
