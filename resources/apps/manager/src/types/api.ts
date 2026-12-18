/**
 * 后端统一响应信封(与 Go 端 internal/framework/response.Response 对齐)。
 *
 * 业务成功/失败均返回 HTTP 200,成败看 `success`/`code`;失败时 `data` 等于 `message`
 * (向后兼容旧约定,新代码用 code/message)。
 */

/** 全可选变体:兼容旧 `{success?,code?,message?,data?:unknown}` 声明。 */
export interface ApiEnvelope<T = unknown> {
  success?: boolean;
  code?: number;
  message?: string;
  data?: T;
  /** 后端链路 ID(响应头 X-Request-Id 同值;失败时用于查日志/工单) */
  request_id?: string;
}

/** 必填变体:`success`/`data` 固定存在(声明此类型时读取无需可选链)。 */
export interface ApiEnvelopeFull<T = unknown> {
  success: boolean;
  code?: number;
  message?: string;
  data: T;
  request_id?: string;
}
