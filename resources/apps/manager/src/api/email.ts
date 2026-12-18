import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

type Result<T = unknown> = ApiEnvelope<T>;

/** 邮件渠道列表项（password 已脱敏，编辑时留空表示不修改） */
export interface EmailChannelItem {
  id: string;
  name: string;
  provider: string;
  provider_name: string;
  host: string;
  port: number;
  username: string;
  password: string;
  encryption: string;
  from_name: string;
  from_email: string;
  is_default: string;
  status: string;
  remark: string;
  created_at: number;
  updated_at: number;
}

/** 邮件渠道新增/更新请求体 */
export interface EmailChannelPayload {
  id?: string;
  name: string;
  provider: string;
  host: string;
  port: number;
  username: string;
  password?: string;
  encryption: string;
  from_name: string;
  from_email: string;
  is_default: string;
  status: string;
  remark: string;
}

/** 邮件模版列表项 */
export interface EmailTemplateItem {
  id: string;
  scene: string;
  scene_name: string;
  subject: string;
  content: string;
  params_json: string;
  status: string;
  remark: string;
  created_at: number;
  updated_at: number;
}

/** 邮件模版新增/更新请求体（params_json 由服务端提取） */
export interface EmailTemplatePayload {
  id?: string;
  scene: string;
  scene_name: string;
  subject: string;
  content: string;
  status: string;
  remark: string;
}

/** 邮件发送日志项 */
export interface EmailLogItem {
  id: string;
  channel_id: string;
  channel_name: string;
  provider: string;
  provider_name: string;
  scene: string;
  to_email: string;
  from_email: string;
  subject: string;
  template_id: string;
  params_json: string;
  success: string;
  message_id: string;
  error_msg: string;
  created_at: number;
}

/** 模版渲染预览 */
export interface EmailPreview {
  subject: string;
  html: string;
}

export interface PageData<T> {
  items: T[];
  total: number;
}

// ==================== 邮件渠道 ====================

/** 获取邮件渠道列表 */
export const channelList = () => {
  return get<Result<EmailChannelItem[]>>(`email/channel/list`);
};

/** 新增邮件渠道 */
export const channelCreate = (data: EmailChannelPayload) => {
  return post<Result>(`email/channel/create`, data);
};

/** 更新邮件渠道（password 留空表示不修改） */
export const channelUpdate = (data: EmailChannelPayload) => {
  return post<Result>(`email/channel/update`, data);
};

/** 删除邮件渠道 */
export const channelDelete = (id: string) => {
  return post<Result>(`email/channel/delete?id=${id}`);
};

/** 设为默认渠道 */
export const channelSetDefault = (data: { id: string }) => {
  return post<Result>(`email/channel/set-default`, data);
};

// ==================== 邮件模版 ====================

/** 模版分页列表 */
export const templatePage = (params?: {
  page?: number;
  page_size?: number;
}) => {
  return get<Result<PageData<EmailTemplateItem>>>(
    `email/template/page`,
    params
  );
};

/** 新增模版 */
export const templateCreate = (data: EmailTemplatePayload) => {
  return post<Result>(`email/template/create`, data);
};

/** 更新模版 */
export const templateUpdate = (data: EmailTemplatePayload) => {
  return post<Result>(`email/template/update`, data);
};

/** 删除模版 */
export const templateDelete = (id: string) => {
  return post<Result>(`email/template/delete?id=${id}`);
};

/** 预览模版渲染结果（不发送） */
export const templatePreview = (data: {
  template_id: string;
  params?: Record<string, string>;
}) => {
  return post<Result<EmailPreview>>(`email/template/preview`, data);
};

/** 测试发送邮件 */
export const templateTestSend = (data: {
  template_id: string;
  channel_id?: string;
  to_email: string;
  params: Record<string, string>;
}) => {
  return post<Result>(`email/template/test-send`, data);
};

// ==================== 发送日志 ====================

/** 发送日志分页列表 */
export const logPage = (params?: {
  page?: number;
  page_size?: number;
  channel_id?: string;
  scene?: string;
  to_email?: string;
}) => {
  return get<Result<PageData<EmailLogItem>>>(`email/log/page`, params);
};
