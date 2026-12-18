import type { ApiEnvelope } from "@/types/api";
import { invalidateUploadConfig } from "@/api/upload";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { success, code, message, data }，兼容旧约定 success 字段 */
export type ClientConfigResult = ApiEnvelope;

/** 系统配置行(C 端配置中心管理端;C 端接口按 client_visible='Y' 类型化下发) */
export interface ClientConfigItem {
  /** 主键 ID */
  id: string;
  /** 配置键(点分层级,如 client.service_phone / client.contact_phone) */
  config_key: string;
  /** 配置值(bool 存 Y/N、int 十进制、json 紧凑 JSON、image/file 存素材库附件 ID) */
  config_value: string;
  /** 值类型:string/bool/int/json/image/file */
  value_type: string;
  /** 下发标记:Y=出现在 GET /api/configs */
  client_visible: string;
  /** 配置名称 */
  name: string;
  /** 说明 */
  remark: string;
  /** 创建时间(秒) */
  created_at: number;
  /** 更新时间(秒) */
  updated_at: number;
  /** 附件完整访问地址(image/file 类型;非附件类型/未设置为空) */
  url?: string;
  /** 未下发候选行=true:后端不回传 config_value(后台内部配置/密钥保护) */
  value_hidden?: boolean;
}

/** 保存请求体(新增/编辑/打标/取消打标共用;config_key 新增必填,编辑不可改) */
export interface ClientConfigPayload {
  config_key: string;
  config_value: string;
  value_type: string;
  /** Y=下发到 C 端(敏感键会被后端拒绝) */
  client_visible: string;
  name: string;
  remark?: string;
}

/** 值类型下拉(与后端 sysconfig 域白名单一致) */
export const VALUE_TYPES: { value: string; label: string }[] = [
  { value: "string", label: "文本" },
  { value: "bool", label: "开关" },
  { value: "int", label: "整数" },
  { value: "json", label: "JSON" },
  { value: "image", label: "图片" },
  { value: "file", label: "文件" }
];

/** 已下发配置全量(list Tab) */
export const clientConfigList = () => {
  return get<ClientConfigResult>(`clientconfig/list`);
};

/** 未下发配置全量(「从系统配置添加」候选:只返回元数据,敏感键已排除、值不回传) */
export const clientConfigCandidates = () => {
  return get<ClientConfigResult>(`clientconfig/candidates`);
};

/** 下发未下发系统键(仅切换下发标记,值由后端保留,不传 config_value) */
export const clientConfigPublish = (configKey: string) => {
  return post<ClientConfigResult>(`clientconfig/publish`, {
    config_key: configKey
  });
};

/** 保存配置(写操作落操作审计「保存客户端配置」) */
export const clientConfigSave = (data: ClientConfigPayload) => {
  return post<ClientConfigResult>(`clientconfig/save`, data).then(res => {
    // 客户端配置页也能直接改 storage.* 键,保存后同步失效上传策略缓存
    if (res?.success && data.config_key.startsWith("storage.")) {
      invalidateUploadConfig();
    }
    return res;
  });
};

/** 移除下发(写操作落操作审计「移除客户端配置」;仅取消下发标记,键/值保留在系统配置,候选可再次打标) */
export const clientConfigRemove = (configKey: string) => {
  return post<ClientConfigResult>(`clientconfig/delete`, {
    config_key: configKey
  });
};
