import type { ApiEnvelope } from "@/types/api";
import { get } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data }，兼容旧约定 success 字段 */
export type AuditResult = ApiEnvelope;

/** 分页响应体 */
export interface PageBody<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

/** 操作日志项 */
export interface AuditLogItem {
  id: string;
  module: string;
  action: string;
  method: string;
  path: string;
  user_id: string;
  username: string;
  guard: string;
  ip: string;
  /** IP 归属地（省+市；空=未知，「局域网」=内网）——后端读取时解析 */
  ip_region: string;
  user_agent: string;
  /** 浏览器/客户端（含主版本，如 Chrome 152；空=未识别）——后端读取时解析 */
  browser: string;
  /** 操作系统（如 macOS；空=未识别）——后端读取时解析 */
  os: string;
  req_body: string;
  /** 响应体快照（脱敏后；认证接口/历史记录为空） */
  resp_body: string;
  resp_code: number;
  success: string;
  cost_ms: number;
  created_at: number;
}

// ==================== 操作日志 ====================

/** 操作日志分页列表(时间范围为 Unix 秒) */
export const auditLogPage = (params?: {
  page?: number;
  page_size?: number;
  module?: string;
  username?: string;
  action?: string;
  success?: string;
  path?: string;
  login_only?: boolean;
  start_at?: number;
  end_at?: number;
}) => {
  return get<AuditResult>(`audit/log/page`, params);
};

/** 出现过日志记录的模块列表(筛选下拉) */
export const auditLogModules = () => {
  return get<AuditResult>(`audit/log/modules`);
};
