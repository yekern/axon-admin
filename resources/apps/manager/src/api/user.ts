import type { ApiEnvelope, ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

export type UserResult = {
  success: boolean;
  code?: number;
  message?: string;
  data: {
    /** 头像 */
    avatar: string;
    /** 用户名 */
    username: string;
    /** 昵称 */
    nickname: string;
    /** 当前登录用户的角色 */
    roles: Array<string>;
    /** 按钮级别权限 */
    permissions: Array<string>;
    /** `token` */
    accessToken: string;
    /** 用于调用刷新`accessToken`的接口时所需的`token` */
    refreshToken: string;
    /** `accessToken`的过期时间（RFC3339，如 2026-09-03T09:57:00+08:00） */
    expires: Date;
    /** 两步验证中间态:true 时本次未下发 token,登录页切换验证码步骤(见 admin-totp-2fa-design.md) */
    require_2fa?: boolean;
    /** 两步验证挑战令牌(require_2fa 时返回,一次性,5 分钟有效) */
    challenge_token?: string;
    /** 强制二次认证但未绑定:进入登录内绑定步骤(require_2fa_bind) */
    require_2fa_bind?: boolean;
    /** 绑定激活后一次性返回的恢复码 */
    recovery_codes?: string[];
    /** 挑战有效期(秒) */
    expires_in?: number;
    /** 上次登录快照(首次登录不返回;登录提醒用,见 login-notice-design.md) */
    last_login?: LastLoginInfo;
    /** 初始/重置密码后必须改密:前端直接进个人中心,服务端只放行自助接口 */
    must_change_password?: boolean;
  };
};

/** 上次登录信息(时间/IP/归属地;归属地由后端按 IP 实时解析) */
export type LastLoginInfo = {
  /** 上次登录时间(Unix 秒) */
  at: number;
  ip: string;
  /** 归属省(内网为「局域网」;未解析为空) */
  province: string;
  /** 归属市(直辖市/未知为空) */
  city: string;
};

/** 锁屏解锁:校验当前账号密码(不签发新会话) */
export const verifyPassword = (password: string) => {
  return post<ApiEnvelope>("auth/verify-password", { password });
};

export type RefreshTokenResult = {
  success: boolean;
  data: {
    /** `token` */
    accessToken: string;
    /** 用于调用刷新`accessToken`的接口时所需的`token` */
    refreshToken: string;
    /** `accessToken`的过期时间（RFC3339，如 2026-09-03T09:57:00+08:00） */
    expires: Date;
  };
};

/** 登录 */
export const getLogin = (data?: object) => {
  return post<UserResult>("auth/login", data);
};

export type CaptchaResult = {
  /** 验证码 id(挑战态登录需随请求回传) */
  captcha_id: string;
  /** base64 PNG(data:image/png;base64,...) */
  captcha_image: string;
  /** 总开关(security.captcha_enabled);false=前端不展示验证码区 */
  captcha_enabled: boolean;
};

/**
 * 获取登录图形验证码(渐进式:失败满 3 次/锁定的账号进入挑战态,
 * 此后登录须携带验证码直到成功一次;契约见 docs/architecture/login-captcha-design.md)
 */
export const getCaptcha = () => {
  return get("auth/captcha");
};

/** 退出登录:服务端吊销该账号全部会话(access+refresh),随后前端本地清理 */
export const logoutApi = () => {
  return post("auth/logout");
};

export interface TrustedDeviceItem {
  id: string;
  label: string;
  last_ip: string;
  last_seen_at: number;
  expires_at: number;
  created_at: number;
  current: boolean;
}

/** 本人受信设备(「记住此设备」;不返回令牌) */
export const getTrustedDevices = () => {
  return get<ApiEnvelopeFull<TrustedDeviceItem[]>>("auth/trusted-devices");
};

/** 移除受信设备:id 指定单台;all=true 移除全部 */
export const revokeTrustedDevice = (data: { id?: string; all?: boolean }) => {
  return post("auth/trusted-devices/revoke", data);
};

/** 刷新`token` */
export const refreshTokenApi = (data?: object) => {
  return post<RefreshTokenResult>("auth/refresh", data);
};

type Result = ApiEnvelopeFull<{
  items: any[];
  total: number;
  page: number;
  page_size: number;
}>;

/** 获取用户列表 */
export const getUserList = (params?: {
  page?: number;
  page_size?: number;
  keyword?: string;
  dept_id?: string;
  include_children?: boolean;
}) => {
  return get<Result>(`user/list`, params);
};

/** 新增用户 */
export const createUser = (data: any) => {
  return post<Result>(`user/create`, data);
};

/** 编辑用户 */
export const updateUser = (data: any) => {
  return post<Result>(`user/update`, data);
};

/** 删除用户 */
export const deleteUser = (id: string) => {
  return post<Result>(`user/delete?id=${id}`);
};

/** 强制下线:吊销用户全部会话(账号保持启用,需重新登录) */
export const kickUser = (id: string) => {
  return post<Result>(`user/kick?id=${id}`);
};

/** 获取用户信息 */
export const getUserInfo = () => {
  return get<Result>(`auth/userinfo`);
};

/** 获取用户信息 */
export const getUserProfile = () => {
  return get<Result>(`auth/profile`);
};

/** 更新用户信息 */
export const updateProfile = (data: any) => {
  return post<Result>(`auth/profile`, data);
};

/** 修改用户密码 */
export const updatePassword = (data: any) => {
  return post<Result>("auth/change-password", data);
};

// ===== 两步验证(2FA/TOTP,见 docs/architecture/admin-totp-2fa-design.md §5/§8) =====

/** 登录第二步:挑战令牌 + 动态码(6 位)或恢复码;成功后与密码步同构返回会话 */
export const login2FAApi = (data: {
  challenge_token: string;
  code: string;
  remember_device?: boolean;
}) => {
  return post<UserResult>("auth/2fa/login", data);
};

export type TwoFASetupResult = {
  success: boolean;
  code?: number;
  message?: string;
  data: {
    /** Base32 密钥(手动录入) */
    secret: string;
    /** otpauth URL(前端渲染二维码) */
    otpauth_url: string;
  };
};

/** 登录内绑定第一步(security.require_2fa):绑定挑战 → 密钥/otpauth URL */
export const login2FABindSetupApi = (challenge_token: string) => {
  return post<TwoFASetupResult>("auth/2fa/bind/setup", { challenge_token });
};

/** 登录内绑定第二步:动态码激活 → 会话 + 一次性恢复码 */
export const login2FABindActivateApi = (data: {
  challenge_token: string;
  code: string;
  remember_device?: boolean;
}) => {
  return post<UserResult>("auth/2fa/bind/activate", data);
};

export type TwoFAStatusResult = {
  success: boolean;
  data: {
    /** 已启用(登录需第二步验证) */
    enabled: boolean;
    /** 绑定中(已生成密钥,未输码激活) */
    pending: boolean;
    /** 激活时间(unix 秒,未启用=0) */
    bound_at: number;
    /** 剩余恢复码数量 */
    recovery_codes_left: number;
  };
};

/** 两步验证状态(个人中心) */
export const get2FAStatus = () => {
  return get<TwoFAStatusResult>("auth/2fa/status");
};

/** 绑定第一步:密码确认 → 返回密钥与 otpauth URL(前端渲染二维码) */
export const setup2FA = (password: string) => {
  return post("auth/2fa/setup", { password });
};

/** 绑定第二步:密码 + 动态码 → 激活,返回一次性恢复码明文 */
export const activate2FA = (password: string, code: string) => {
  return post("auth/2fa/activate", { password, code });
};

/** 关闭两步验证(密码 + 动态码/恢复码;已启用关闭后全部会话吊销) */
export const disable2FA = (password: string, code: string) => {
  return post("auth/2fa/disable", { password, code });
};

/** 重新生成恢复码(旧码整体作废) */
export const regenerate2FARecoveryCodes = (password: string, code: string) => {
  return post("auth/2fa/recovery-codes", { password, code });
};

/** 管理员重置用户两步验证(删除绑定 + 强制下线) */
export const resetUser2FA = (id: string) => {
  return post<Result>(`user/reset-2fa?id=${id}`);
};

/** 用户临时权限条目 */
export type ExtraPermissionItem = {
  menu_id: string;
  title: string;
  permission: string;
  page_title: string;
  /** 0=永久，否则 Unix 秒 */
  expires_at: number;
  reason: string;
  created_by: string;
  created_by_name: string;
};

export type ExtraPermissionView = {
  role_menu_ids: string[];
  extra: ExtraPermissionItem[];
};

/** 用户权限视图（角色菜单 ID + 当前有效临时授权） */
export const getUserExtraPermissions = (id: string) => {
  return get<ApiEnvelopeFull<ExtraPermissionView>>(
    `user/extra-permissions?id=${encodeURIComponent(id)}`
  );
};

/** 追加/续期临时权限（expires_at=0 表示永久） */
export const grantUserExtraPermission = (data: {
  user_id: string;
  menu_ids: string[];
  expires_at: number;
  reason: string;
}) => {
  return post<ApiEnvelopeFull<null>>("user/extra-permissions/grant", data);
};

/** 收回临时权限（后端会强制目标用户重新登录） */
export const revokeUserExtraPermission = (data: {
  user_id: string;
  menu_ids: string[];
}) => {
  return post<ApiEnvelopeFull<null>>("user/extra-permissions/revoke", data);
};
