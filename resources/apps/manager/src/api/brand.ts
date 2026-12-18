import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data }，兼容旧约定 success 字段 */
export type BrandResult = ApiEnvelope;

/** 站点品牌信息(公开接口 GET /admin/api/brand;空字段=未配置,前端回退内置默认) */
export interface BrandVO {
  /** 站点名称(浏览器标题后缀 / 登录页标题) */
  name: string;
  /** 登录页副标题 */
  login_subtitle: string;
  /** 登录页页脚 */
  footer: string;
  /** 站点 Logo 完整 URL(空=未配置,用打包内置 logo) */
  logo_url: string;
  /** 站点 Logo 素材附件 ID(表单回显用;空=未配置) */
  logo_id: string;
  /** 品牌主色(#RGB/#RRGGBB;空=跟随主题包主色) */
  primary_color: string;
  /** 品牌默认圆角(0-16;用户偏好优先) */
  radius: number;
  /** 品牌默认主题包(graphite/porcelain/midnight;用户偏好优先) */
  theme_pack: string;
  /** 是否开启公开演示环境 */
  demo_enabled?: boolean;
  /** 登录页展示的演示账号 */
  demo_username?: string;
  /** 登录页展示的演示密码（仅在 demo_enabled=true 时下发） */
  demo_password?: string;
}

/** 站点品牌保存请求(空字段=清空该展示位,服务端回退默认) */
export interface BrandSavePayload {
  name: string;
  login_subtitle: string;
  footer: string;
  /** 站点 Logo 素材附件 ID(空=用内置默认) */
  logo: string;
  /** 品牌主色(空=跟随主题包主色) */
  primary_color: string;
  /** 品牌默认圆角(0-16) */
  radius: number;
  /** 品牌默认主题包(graphite/porcelain/midnight) */
  theme_pack: string;
}

/** 站点品牌公开只读(登录页无 token 场景;失败由应用层静默回退默认) */
export const brandInfo = () => {
  return get<BrandResult>(`brand`, undefined, { timeout: 5000 });
};

/** 保存站点品牌(写操作自动落审计「保存站点设置」) */
export const brandSave = (data: BrandSavePayload) => {
  return post<BrandResult>(`brand`, data);
};
