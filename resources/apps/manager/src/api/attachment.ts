import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

export type AttachmentResult = ApiEnvelope;

/** 附件管理列表项 */
export interface AttachmentItem {
  id: string;
  name: string;
  module: string;
  url: string;
  size: number;
  mime_type: string;
  storage: string;
  /** 可见性：public=直链 / private=仅 30 分钟临时签名地址 */
  visibility?: "public" | "private";
  /** 上传来源：admin 后台 / member C端 */
  source: string;
  created_at: number;
  /** 图片原始宽/高(px);0 或缺失=非图片/未知 */
  width?: number;
  height?: number;
  /** 缩略图变体 URL(图片才有);空串或缺失=回退 url */
  thumb_url?: string;
  /** 预览图变体 URL(图片才有);空串或缺失=回退 url */
  preview_url?: string;
}

/** 存储渠道常量(与后端驱动类型一致,用于筛选下拉) */
export const STORAGE_TYPES = [
  { label: "本地", value: "local" },
  { label: "七牛云", value: "qiniu" },
  { label: "阿里云 OSS", value: "oss" },
  { label: "腾讯云 COS", value: "cos" },
  { label: "MinIO", value: "minio" }
] as const;

// ==================== 附件管理 ====================

/** 素材类型:image 图片 / video 视频 / archive 压缩包 / file 其他文件 / '' 全部 */
export type MediaType = "" | "image" | "video" | "archive" | "file";

/** 附件分页列表(keyword 名称模糊;时间范围为 Unix 秒;source 空串=全部) */
export const attachmentPage = (params?: {
  page?: number;
  page_size?: number;
  keyword?: string;
  module?: string;
  storage?: string;
  /** 上传来源筛选:admin 后台 / member C端 / '' 全部 */
  source?: string;
  media_type?: MediaType;
  /** true=回收站(软删列表) */
  trashed?: boolean;
  start_at?: number;
  end_at?: number;
}) => {
  return get<AttachmentResult>(`attachment/page`, params);
};

/** 附件来源筛选项(后台默认 / 全部 / C端) */
export const SOURCE_TYPES = [
  { label: "后台", value: "admin" },
  { label: "全部", value: "" }
] as const;

/** 出现过附件的业务模块列表(筛选下拉) */
export const attachmentModules = () => {
  return get<AttachmentResult>(`attachment/modules`);
};

/** 批量删除附件(移入回收站,可恢复) */
export const attachmentDelete = (ids: string[]) => {
  return post<AttachmentResult>(`attachment/delete`, { ids });
};

/** 从回收站恢复附件 */
export const attachmentRestore = (ids: string[]) => {
  return post<AttachmentResult>(`attachment/restore`, { ids });
};

/** 彻底删除回收站附件(对象与记录一并删除,不可恢复) */
export const attachmentPurge = (ids: string[]) => {
  return post<AttachmentResult>(`attachment/purge`, { ids });
};
