import { defineStore } from "pinia";
import { store } from "../utils";

const LOCK_KEY = "axon-locked";

/**
 * 锁屏状态(仅 UI 层保护,不是服务端会话边界):
 * 写入 sessionStorage 让其跨刷新保留;关闭标签页/清理会话后自然解除。
 * 解锁走 POST /admin/api/auth/verify-password(校验当前账号密码,不签发新会话)。
 */
export const useLockStore = defineStore("pure-lock", {
  state: () => ({
    locked: sessionStorage.getItem(LOCK_KEY) === "1"
  }),
  actions: {
    lock() {
      this.locked = true;
      sessionStorage.setItem(LOCK_KEY, "1");
    },
    unlock() {
      this.locked = false;
      sessionStorage.removeItem(LOCK_KEY);
    }
  }
});

export function useLockStoreHook() {
  return useLockStore(store);
}
