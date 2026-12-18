import { defineStore } from "pinia";
import {
  type userType,
  store,
  router,
  resetRouter,
  routerArrays,
  storageLocal
} from "../utils";
import {
  type UserResult,
  type RefreshTokenResult,
  getLogin,
  login2FAApi,
  login2FABindSetupApi,
  login2FABindActivateApi,
  refreshTokenApi,
  getUserInfo
} from "@/api/user";
import { useMultiTagsStoreHook } from "./multiTags";
import {
  type DataInfo,
  setToken,
  removeToken,
  userKey,
  updateUserKey
} from "@/utils/auth";

export const useUserStore = defineStore("pure-user", {
  state: (): userType => ({
    // 头像
    avatar: storageLocal().getItem<DataInfo<number>>(userKey)?.avatar ?? "",
    // 用户名
    username: storageLocal().getItem<DataInfo<number>>(userKey)?.username ?? "",
    // 昵称
    nickname: storageLocal().getItem<DataInfo<number>>(userKey)?.nickname ?? "",
    // 页面级别权限
    roles: storageLocal().getItem<DataInfo<number>>(userKey)?.roles ?? [],
    // 按钮级别权限
    permissions:
      storageLocal().getItem<DataInfo<number>>(userKey)?.permissions ?? [],
    // 是否勾选了登录页的免登录
    isRemembered: false,
    // 登录页的免登录存储几天，默认7天
    loginDay: 7
  }),
  actions: {
    /** 存储头像 */
    SET_AVATAR(avatar: string) {
      this.avatar = avatar;
    },
    /** 存储用户名 */
    SET_USERNAME(username: string) {
      this.username = username;
    },
    /** 存储昵称 */
    SET_NICKNAME(nickname: string) {
      this.nickname = nickname;
    },
    /** 存储角色 */
    SET_ROLES(roles: Array<string>) {
      this.roles = roles;
    },
    /** 存储按钮级别权限 */
    SET_PERMS(permissions: Array<string>) {
      this.permissions = permissions;
    },
    /** 存储是否勾选了登录页的免登录 */
    SET_ISREMEMBERED(bool: boolean) {
      this.isRemembered = bool;
    },
    /** 设置登录页的免登录存储几天 */
    SET_LOGINDAY(value: number) {
      this.loginDay = Number(value);
    },
    /** 登入(密码步)。两步验证账号返回中间态(require_2fa,无 token),
     *  由登录页续走第二步 POST auth/2fa/login(见 docs/architecture/admin-totp-2fa-design.md §8) */
    async loginByUsername(data) {
      return new Promise<UserResult>((resolve, reject) => {
        getLogin(data)
          .then(data => {
            // 中间态不带 token,不能写本地会话(false 时保持旧行为)
            if (data?.success && data?.data?.accessToken) setToken(data.data);
            resolve(data);
          })
          .catch(error => {
            reject(error);
          });
      });
    },
    /** 两步验证第二步:挑战令牌 + 动态码/恢复码,成功后写入本地会话 */
    async loginBy2FA(data: {
      challenge_token: string;
      code: string;
      remember_device?: boolean;
    }) {
      return new Promise<UserResult>((resolve, reject) => {
        login2FAApi(data)
          .then(data => {
            if (data?.success && data?.data?.accessToken) setToken(data.data);
            resolve(data);
          })
          .catch(error => {
            reject(error);
          });
      });
    },
    /** 登录内绑定第一步(security.require_2fa 且账号未绑定) */
    async loginBy2FABindSetup(challengeToken: string) {
      return login2FABindSetupApi(challengeToken);
    },
    /** 登录内绑定第二步:激活并写入本地会话(恢复码由页面展示) */
    async loginBy2FABindActivate(data: {
      challenge_token: string;
      code: string;
      remember_device?: boolean;
    }) {
      const res = await login2FABindActivateApi(data);
      if (res?.success && res?.data?.accessToken) setToken(res.data);
      return res;
    },
    /** 本地登出（清 store/路由/凭证；服务端吊销由调用方先调 logoutApi） */
    logOut() {
      this.username = "";
      this.roles = [];
      this.permissions = [];
      removeToken();
      useMultiTagsStoreHook().handleTags("equal", [...routerArrays]);
      resetRouter();
      router.push("/login");
    },
    /** 拉取服务端最新用户资料并同步 store + localStorage(头像/昵称/角色) */
    async refreshUserInfo() {
      const res: any = await getUserInfo();
      if (!res?.success || !res.data) return;
      const info = res.data;
      const avatar = info.avatar ?? "";
      const nickname = info.nickname ?? "";
      const username = info.username ?? this.username;
      const roles = Array.isArray(info.roles) ? info.roles : this.roles;
      this.SET_AVATAR(avatar);
      this.SET_NICKNAME(nickname);
      this.SET_USERNAME(username);
      this.SET_ROLES(roles);
      updateUserKey({ avatar, nickname, username, roles });
    },
    /** 刷新`token` */
    async handRefreshToken(data) {
      return new Promise<RefreshTokenResult>((resolve, reject) => {
        refreshTokenApi(data)
          .then(data => {
            // 仅业务成功且携带新 token 才续期;失败(如 refreshToken 失效)必须 reject,
            // 否则会把失败响应体当 token 写入本地,造成脏会话无法登出
            if (data?.success && data?.data?.accessToken) {
              setToken(data.data);
              resolve(data);
            } else {
              reject(data ?? new Error("刷新登录态失败"));
            }
          })
          .catch(error => {
            reject(error);
          });
      });
    }
  }
});

export function useUserStoreHook() {
  return useUserStore(store);
}
