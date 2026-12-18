import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data }，兼容旧约定 success 字段 */
export type PayResult = ApiEnvelope;

/** 支付渠道列表项（后端返回；密钥/私钥已脱敏，编辑时留空表示不修改） */
export interface PayChannelItem {
  /** 渠道ID */
  id: string;
  /** 渠道名称 */
  name: string;
  /** 支付类型：wechat 微信支付 / alipay 支付宝 */
  driver: string;
  /** 支付类型显示名 */
  driver_name: string;
  /** 启用状态：Y/N（各类型独立，可同时开启） */
  status: string;
  /** 应用ID（微信：公众号/小程序 AppID；支付宝：应用 AppID） */
  app_id: string;
  /** 微信商户号（仅微信） */
  mch_id: string;
  /** 微信 APIv3 密钥（脱敏） */
  api_v3_key: string;
  /** 微信商户 API 证书序列号（仅微信） */
  merchant_serial_no: string;
  /** 微信商户 API 私钥（已配置标记） */
  merchant_private_key: string;
  /** 支付宝应用私钥（已配置标记） */
  app_private_key: string;
  /** 支付宝公钥（已配置标记） */
  alipay_public_key: string;
  /** 支付宝网关（留空=生产环境，仅支付宝） */
  gateway: string;
  /** 支付结果异步通知地址 */
  notify_url: string;
  /** 备注 */
  remark: string;
  /** 创建时间（秒） */
  created_at: number;
  /** 更新时间（秒） */
  updated_at: number;
}

/** 支付渠道新增/更新请求体（新增需带 driver；密钥留空表示不修改） */
export interface PayChannelPayload {
  id?: string;
  name: string;
  /** 仅新增时必填：wechat / alipay */
  driver?: string;
  status: string;
  app_id: string;
  mch_id: string;
  api_v3_key?: string;
  merchant_serial_no: string;
  merchant_private_key?: string;
  app_private_key?: string;
  alipay_public_key?: string;
  gateway: string;
  notify_url: string;
  remark: string;
}

// ==================== 支付渠道 ====================

/** 获取支付渠道列表（微信/支付宝两条，各自独立启停） */
export const payChannelList = () => {
  return get<PayResult>(`pay/channel/list`);
};

/** 新增支付渠道 */
export const payChannelCreate = (data: PayChannelPayload) => {
  return post<PayResult>(`pay/channel/create`, data);
};

/** 更新支付渠道（密钥/私钥留空表示不修改，支付类型不可变更） */
export const payChannelUpdate = (data: PayChannelPayload) => {
  return post<PayResult>(`pay/channel/update`, data);
};

/** 删除支付渠道 */
export const payChannelDelete = (id: string) => {
  return post<PayResult>(`pay/channel/delete?id=${id}`);
};

/** 支付渠道配置自检(不发起真实支付) */
export const payChannelTest = (data: { id: string }) => {
  return post<PayResult>(`pay/channel/test`, data);
};
