/**
 * 后端统一响应契约的工具函数。
 *
 * 契约:业务成败均 HTTP 200;成功 success=true(旧约定,无 code);
 * 失败 success=false + code/message(新契约),失败时 data 等于 message(向后兼容)。
 * 页面不再各自声明 isOk/errText/errorMessage,统一 import 本模块。
 */
import { i18n } from "@/locales";
import type { ApiEnvelope } from "@/types/api";

/** 业务是否成功:success 布尔(旧约定)或 code === 0(新契约)均视为成功 */
export function isOk(res?: ApiEnvelope | null): boolean {
  return res?.success === true || res?.code === 0;
}

/** 从业务失败响应提取文案:message → data(旧约定字符串) → fallback */
export function errText(
  res: ApiEnvelope | null | undefined,
  fallback: string
): string {
  // en/ko 界面:细业务错误码命中错误表(err.<code>)则用本地化文案;
  // 未命中(通用粗码 10001 等或未译)回退后端 message(见 i18n-design.md §5.2)。
  // zh 界面多一条:后端 message 为空时(如前端按服务端策略本地拦下的 20401/20405)
  // 也回退词表——否则只剩「上传失败,请重试」这类无信息量的兜底文案。
  const locale = i18n.global.locale.value as string;
  const hasMessage = typeof res?.message === "string" && res.message !== "";
  let text = "";
  if (typeof res?.code === "number" && (locale !== "zh" || !hasMessage)) {
    const key = `err.${res.code}`;
    if (i18n.global.te(key)) text = String(i18n.global.t(key));
  }
  if (!text && hasMessage) text = res.message;
  if (!text && typeof res?.data === "string" && res.data) text = res.data;
  if (!text) text = fallback;
  // 业务失败恒 HTTP 200:错误提示附带 request_id,用户截图即可定位后端日志。
  return res?.request_id ? `${text} [request_id: ${res.request_id}]` : text;
}

/** 从接口/网络异常对象提取可读信息(axios error.message 等) */
export function errorMessage(error: unknown, fallback: string): string {
  if (typeof error === "object" && error !== null && "message" in error) {
    const message = (error as { message: unknown }).message;
    if (typeof message === "string" && message) return message;
  }
  return fallback;
}
