import { http } from "@/utils/http";
import { BaseURLApi } from "@/utils/utils";
import { ElMessage } from "element-plus";
import { errorMessage } from "@/utils/result";
import { i18n } from "@/locales";

/**
 * 导出文件下载(配套后端 GET 导出接口:响应为 xlsx 附件流)。
 *
 * 后端约定(见 docs/specs/platform.md §10):
 * - 成功:HTTP 200 + Content-Type: application/vnd.openxmlformats... 附件流,
 *   Content-Disposition 带 RFC 5987 编码的文件名(优先采用,失败回退入参文件名);
 * - 失败:HTTP 200 + application/json 业务错误体(如 10008 超上限),
 *   本函数解析后弹出 message 并返回 false。
 */
export async function downloadExport(
  url: string,
  params?: Record<string, unknown>,
  fallbackName = "export.xlsx"
): Promise<boolean> {
  let filename = fallbackName;
  try {
    const res = (await http.request<any>(
      "get",
      BaseURLApi(url),
      params ? { params } : undefined,
      {
        responseType: "blob",
        // 导出全量数据耗时高于常规接口,单独放宽超时
        timeout: 60000,
        beforeResponseCallback: resp => {
          const cd: string = resp?.headers?.["content-disposition"] ?? "";
          // filename*=UTF-8''%E9... 优先;ASCII 兜底 filename="..."
          const match =
            /filename\*=UTF-8''([^;]+)/i.exec(cd) ||
            /filename="?([^";]+)"?/i.exec(cd);
          const raw = match?.[1];
          if (raw) {
            try {
              filename = decodeURIComponent(raw);
            } catch {
              // 保留默认名
            }
          }
        }
      }
    )) as Blob;

    // 业务失败(HTTP 200 + JSON 包裹):转文本取 message 提示
    if (res instanceof Blob && res.type.indexOf("application/json") === 0) {
      // 错误体可能是非法 JSON(如网关截断),解析失败回退通用文案
      let body: { message?: string; data?: unknown } = {};
      try {
        body = JSON.parse(await res.text()) as {
          message?: string;
          data?: unknown;
        };
      } catch {
        body = {};
      }
      ElMessage.error(
        typeof body.data === "string" && body.data
          ? body.data
          : body.message || i18n.global.t("common.exportFail")
      );
      return false;
    }
    if (!(res instanceof Blob) || res.size === 0) {
      ElMessage.error(i18n.global.t("common.exportEmpty"));
      return false;
    }

    saveBlob(res, filename);
    return true;
  } catch (error) {
    ElMessage.error(errorMessage(error, i18n.global.t("common.exportFail")));
    return false;
  }
}

/**
 * 触发浏览器下载一个 Blob(创建对象 URL → 临时链接点击 → 释放)。
 * 导出下载 / 导入模板下载 / 错误明细 CSV 等场景复用。
 */
export function saveBlob(blob: Blob, filename: string): void {
  const objectUrl = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = objectUrl;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(objectUrl);
}
