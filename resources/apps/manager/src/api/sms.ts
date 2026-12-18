import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

type Result = ApiEnvelope<any>;

// ==================== 短信渠道 ====================

/** 获取短信渠道列表 */
export const channelList = () => {
  return get<Result>(`sms/channel/list`);
};

/** 新增短信渠道 */
export const channelCreate = (data: any) => {
  return post<Result>(`sms/channel/create`, data);
};

/** 更新短信渠道（secret_key 留空表示不修改） */
export const channelUpdate = (data: any) => {
  return post<Result>(`sms/channel/update`, data);
};

/** 删除短信渠道 */
export const channelDelete = (id: string) => {
  return post<Result>(`sms/channel/delete?id=${id}`);
};

/** 设为默认渠道 */
export const channelSetDefault = (data: { id: string }) => {
  return post<Result>(`sms/channel/set-default`, data);
};

// ==================== 短信模版 ====================

/** 模版分页列表 */
export const templatePage = (params?: {
  page?: number;
  page_size?: number;
}) => {
  return get<Result>(`sms/template/page`, params);
};

/** 新增模版 */
export const templateCreate = (data: any) => {
  return post<Result>(`sms/template/create`, data);
};

/** 更新模版 */
export const templateUpdate = (data: any) => {
  return post<Result>(`sms/template/update`, data);
};

/** 删除模版 */
export const templateDelete = (id: string) => {
  return post<Result>(`sms/template/delete?id=${id}`);
};

/** 测试发送短信 */
export const templateTestSend = (data: any) => {
  return post<Result>(`sms/template/test-send`, data);
};

// ==================== 发送日志 ====================

/** 发送日志分页列表 */
export const logPage = (params?: {
  page?: number;
  page_size?: number;
  channel_id?: string;
  scene?: string;
  phone?: string;
}) => {
  return get<Result>(`sms/log/page`, params);
};
