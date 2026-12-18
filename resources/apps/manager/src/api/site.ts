import type { ApiEnvelope } from "@/types/api";
import { invalidateUploadConfig } from "@/api/upload";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data } */
export type SiteResult = ApiEnvelope;

/** 登录安全设置(站点设置 → 安全设置;存 sys_config,保存即生效) */
export interface SecuritySettings {
  /** 图形验证码总开关 */
  captcha_enabled: boolean;
  /** 两步验证(2FA)总开关 */
  totp_enabled: boolean;
  /** 未绑定 2FA 的账号登录时是否强制先绑定 */
  require_2fa: boolean;
  /** 登录风控总开关 */
  risk_enabled: boolean;
  /** 要求验证码的分数阈值(1~1000) */
  risk_captcha_score: number;
  /** 异地/来源未知是否计入风控 */
  risk_geo_enabled: boolean;
  /** IP 维度计数窗口(分钟,1~1440) */
  risk_ip_window_minutes: number;
  /** 单点登录(登录即吊销历史会话) */
  single_session: boolean;
  /** 密码最小长度(6~128) */
  password_min_length: number;
  /** 是否要求大小写字母+数字+特殊字符 */
  password_require_complexity: boolean;
}

/** 读取登录安全设置(GET /admin/api/site/security;登录即可读) */
export const securitySettingsInfo = () => {
  return get<SiteResult>("site/security");
};

/** 保存登录安全设置(POST;需 site:security:save 权限,写操作落审计) */
export const securitySettingsSave = (data: SecuritySettings) => {
  return post<SiteResult>("site/security", data);
};

/** 全局存储/上传策略(站点设置 → 存储设置;字节单位) */
export interface StorageSettings {
  /** 扩展名白名单(逗号分隔由前端转换;空=不限制) */
  allowed_types: string[];
  /** 单文件上限(字节;0=默认 512MiB) */
  max_upload_size: number;
  /** 分片阈值/单片上限(字节;0=默认 8MiB) */
  chunk_size: number;
  /** 每账号每分钟上传请求数(0=不限制) */
  rate_per_minute: number;
  /** 每账号每日上传字节上限(0=不限制) */
  daily_quota: number;
  /** 是否生成缩略图(直传云存储时由 native/imgproxy 按需生成 URL) */
  image_enabled: boolean;
  /** 缩略图长边(像素) */
  image_thumb_max_side: number;
  /** 质量档:high/medium/low(映射 JPEG 90/80/70) */
  image_quality_level: "high" | "medium" | "low";
  /** 处理方式:auto=云存储自带优先→imgproxy;native=仅存储自带;imgproxy=仅外部服务;local=仅本机生成 */
  image_processor: "auto" | "native" | "imgproxy" | "local";
  /** imgproxy 基础地址(空=未配置) */
  image_service_url: string;
  /** imgproxy 签名 key(hex;与 salt 同时留空= /unsafe) */
  image_service_key: string;
  /** imgproxy 签名 salt(hex) */
  image_service_salt: string;
}

/** 读取全局存储策略(GET /admin/api/site/storage;登录即可读) */
export const storageSettingsInfo = () => {
  return get<SiteResult>("site/storage");
};

/** 保存全局存储策略(POST;需 site:storage:save 权限,写操作落审计) */
export const storageSettingsSave = (data: StorageSettings) => {
  return post<SiteResult>("site/storage", data).then(res => {
    // 白名单/限额属于上传策略:保存成功后立即让模块级缓存失效
    if (res?.success) invalidateUploadConfig();
    return res;
  });
};
