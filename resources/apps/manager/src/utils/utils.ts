import { getApiBaseUrl } from "@/config";

export const BaseURLApi = (url: string) => {
  // 运行时可改：通过 setConfig({ ApiBaseUrl }) 指定独立后端；
  // 未配置时回退构建期 VITE_API_URL，再回退同源 /admin/api（nginx 代理）。
  // 前缀与 path 两端的多余斜杠在此归一：调用方带/不带前导斜杠都能得到单斜杠路径
  //（曾因 `BaseURLApi("/dashboard/overview")` 拼出 /admin/api//dashboard/overview 被后端 404）。
  const baseUrl = (
    getApiBaseUrl() ||
    import.meta.env.VITE_API_URL ||
    "/admin/api"
  ).replace(/\/+$/, "");
  return `${baseUrl}/${url.replace(/^\/+/, "")}`;
};
