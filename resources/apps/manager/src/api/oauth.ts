import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data }，兼容旧约定 success 字段 */
export type OauthResult = ApiEnvelope;

/** 三方登录渠道列表项（后端返回；密钥/私钥/extra_json 已脱敏，编辑时留空表示不修改） */
export interface OauthChannelItem {
  /** 渠道ID */
  id: string;
  /** 渠道名称 */
  name: string;
  /** 平台标识：wechat 微信 / alipay 支付宝（其他平台由驱动实现决定） */
  driver: string;
  /** 平台显示名（后端映射，未知平台为空串） */
  driver_name: string;
  /** 启用状态：Y/N（各平台独立，可同时开启） */
  status: string;
  /** 应用ID（微信 AppID / 支付宝应用 AppID） */
  app_id: string;
  /** 应用密钥（微信 AppSecret；已脱敏） */
  app_secret: string;
  /** PEM 私钥（支付宝应用私钥；已配置标记） */
  private_key: string;
  /** 平台特有条目 JSON（支付宝 alipay_public_key/gateway；敏感键已脱敏） */
  extra_json: string;
  /** 备注 */
  remark: string;
  /** 创建时间（秒） */
  created_at: number;
  /** 更新时间（秒） */
  updated_at: number;
}

/** 三方登录渠道新增/更新请求体（新增需带 driver；密钥留空表示不修改，extra_json 留空即清空） */
export interface OauthChannelPayload {
  id?: string;
  name: string;
  /** 仅新增时必填：wechat / alipay（driver 全局唯一，创建后不可变更） */
  driver?: string;
  status?: string;
  app_id?: string;
  /** 微信 AppSecret；编辑留空表示保持原值 */
  app_secret?: string;
  /** 支付宝应用私钥 PEM；编辑留空表示保持原值 */
  private_key?: string;
  /** 支付宝平台特有条目 JSON：{"alipay_public_key":"","gateway":""} */
  extra_json?: string;
  remark?: string;
}

// ==================== 三方登录渠道 ====================

/** 获取三方登录渠道列表（每平台一行，各自独立启停） */
export const oauthChannelList = () => {
  return get<OauthResult>(`oauth/channel/list`);
};

/** 新增三方登录渠道（driver 全局唯一，重复返回冲突） */
export const oauthChannelCreate = (data: OauthChannelPayload) => {
  return post<OauthResult>(`oauth/channel/create`, data);
};

/** 更新三方登录渠道（密钥留空保持原值，extra_json 留空即清空，driver 不可变更） */
export const oauthChannelUpdate = (data: OauthChannelPayload) => {
  return post<OauthResult>(`oauth/channel/update`, data);
};

/** 删除三方登录渠道 */
export const oauthChannelDelete = (id: string) => {
  return post<OauthResult>(`oauth/channel/delete?id=${id}`);
};

/** 三方登录渠道配置自检(不发起真实授权) */
export const oauthChannelTest = (data: { id: string }) => {
  return post<OauthResult>(`oauth/channel/test`, data);
};
