import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data }，兼容旧约定 success 字段 */
export type StorageResult = ApiEnvelope;

/** 存储渠道列表项（后端返回；secret_key 已脱敏） */
export interface StorageChannelItem {
  /** 渠道ID */
  id: string;
  /** 渠道名称 */
  name: string;
  /** 驱动类型：local 本地磁盘 / qiniu 七牛云 / oss 阿里云OSS */
  driver: string;
  /** 驱动显示名 */
  driver_name: string;
  /** 是否默认渠道：Y/N */
  is_default: string;
  /** 渠道状态：Y/N */
  status: string;
  /** 访问域名 */
  base_url: string;
  /** 上传端点（qiniu/oss） */
  endpoint: string;
  /** 地域（oss） */
  region: string;
  /** AccessKey（qiniu/oss） */
  access_key: string;
  /** 密钥（已脱敏） */
  secret_key: string;
  /** Bucket（qiniu/oss） */
  bucket: string;
  /** 私有读写 ACL：公有对象地址也签名 */
  private_bucket: boolean;
  /** 备注 */
  remark: string;
  /** 创建时间（秒） */
  created_at: number;
  /** 更新时间（秒） */
  updated_at: number;
}

/** 存储渠道新增/更新请求体 */
export interface StorageChannelPayload {
  /** 更新时必传 */
  id?: string;
  name: string;
  driver: string;
  base_url: string;
  endpoint: string;
  region: string;
  access_key: string;
  secret_key: string;
  bucket: string;
  /** 私有读写 ACL：公有对象地址也签名（仅云存储） */
  private_bucket: boolean;
  is_default: string;
  status: string;
  remark: string;
}

// ==================== 存储渠道 ====================

/** 获取存储渠道列表 */
export const storageChannelList = () => {
  return get<StorageResult>(`storage/channel/list`);
};

/** 新增存储渠道 */
export const storageChannelCreate = (data: StorageChannelPayload) => {
  return post<StorageResult>(`storage/channel/create`, data);
};

/** 更新存储渠道（secret_key 留空表示不修改） */
export const storageChannelUpdate = (data: StorageChannelPayload) => {
  return post<StorageResult>(`storage/channel/update`, data);
};

/** 删除存储渠道 */
export const storageChannelDelete = (id: string) => {
  return post<StorageResult>(`storage/channel/delete?id=${id}`);
};

/** 设为默认存储渠道 */
export const storageChannelSetDefault = (data: { id: string }) => {
  return post<StorageResult>(`storage/channel/set-default`, data);
};

/** 存储渠道连通性测试(写/删一个小测试对象) */
export const storageChannelTest = (data: { id: string }) => {
  return post<StorageResult>(`storage/channel/test`, data);
};
