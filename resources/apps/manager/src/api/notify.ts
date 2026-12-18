import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹（success/code/message/data），与各域 Result 结构一致 */
export type NotifyResult = ApiEnvelope;

/** 通知级别：前端据此上色点/色标 */
export type NotifyLevel = "info" | "success" | "warning" | "error";

/** 单条通知 */
export interface NotifyItem {
  /** 通知 ID */
  id: string;
  title: string;
  content: string;
  level: NotifyLevel;
  /** 来源模块（如 cron），可空 */
  module: string;
  /** 站内 hash 路径（如 /cron/log/index），空 = 不可跳转 */
  link: string;
  /** Unix 秒 */
  created_at: number;
  is_read: boolean;
}

/** 通知分页响应体 */
export interface NotifyListBody {
  items: NotifyItem[];
  total: number;
  unread: number;
}

export interface NotifyListResult extends NotifyResult {
  data?: NotifyListBody;
}

export interface NotifyUnreadResult extends NotifyResult {
  data?: { count: number };
}

/** 管理端通知分页响应体(不含已读态) */
export interface NotifyPageBody {
  items: NotifyItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface NotifyPageResult extends NotifyResult {
  data?: NotifyPageBody;
}

/** 外发告警设置 */
export interface NotifyAlert {
  enabled: boolean;
  min_level: NotifyLevel;
  email_enabled: boolean;
  email_recipients: string[];
  webhook_enabled: boolean;
  webhook_url: string;
  /** 仅表示是否已设置;明文不回显 */
  webhook_secret_set: boolean;
}

export interface NotifyAlertResult extends NotifyResult {
  data?: NotifyAlert;
}

// ==================== 系统通知 ====================

/** 通知分页列表（首页默认 20 条 + 未读总数） */
export const notifyList = (params?: { page?: number; page_size?: number }) => {
  return get<NotifyListResult>("notify/list", params);
};

/** 未读数量（轮询用，轻量） */
export const notifyUnreadCount = () => {
  return get<NotifyUnreadResult>("notify/unread");
};

/** 标记已读：传 id 标记单条，传 all=true 全部标记 */
export const notifyMarkRead = (data: { id?: string; all?: boolean }) => {
  return post<NotifyResult>("notify/read", data);
};

/** 管理端通知历史分页（需要 notify:view） */
export const notifyPage = (params?: { page?: number; page_size?: number }) => {
  return get<NotifyPageResult>("notify/page", params);
};

/** 发布全员广播通知（需要 notify:create） */
export const notifyCreate = (
  data: {
    title: string;
    content?: string;
    level?: NotifyLevel;
    link?: string;
  },
  idempotencyKey?: string
) => {
  return post<NotifyResult>("notify/create", data, {
    headers: idempotencyKey ? { "Idempotency-Key": idempotencyKey } : undefined
  });
};

/** 告警设置回显（需要 notify:view） */
export const notifyAlertGet = () => {
  return get<NotifyAlertResult>("notify/alert");
};

/** 保存告警设置（需要 notify:alert:save） */
export const notifyAlertSave = (data: {
  enabled: boolean;
  min_level: NotifyLevel;
  email_enabled: boolean;
  email_recipients: string[];
  webhook_enabled: boolean;
  webhook_url: string;
  webhook_secret?: string;
  clear_webhook_secret?: boolean;
}) => {
  return post<NotifyResult>("notify/alert", data);
};
