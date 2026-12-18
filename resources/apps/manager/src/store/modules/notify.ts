import { defineStore } from "pinia";
import { store } from "../utils";
import { isOk } from "@/utils/result";
import {
  notifyList,
  notifyUnreadCount,
  notifyMarkRead,
  type NotifyItem,
  type NotifyLevel
} from "@/api/notify";

/** 本地即时通知入参（systemNotify / pushLocal 用） */
export interface NotifyPushInput {
  title: string;
  content?: string;
  level?: NotifyLevel;
  module?: string;
  link?: string;
}

interface NotifyState {
  items: NotifyItem[];
  unread: number;
  loading: boolean;
  /** window.setInterval 句柄（浏览器环境为 number） */
  pollTimer: number | null;
}

let localSeq = 0;

export const useNotifyStore = defineStore("pure-notify", {
  state: (): NotifyState => ({
    items: [],
    unread: 0,
    loading: false,
    pollTimer: null
  }),
  actions: {
    /** 拉取通知首页（20 条）并同步未读总数 */
    async refresh() {
      this.loading = true;
      try {
        const res = await notifyList({ page: 1, page_size: 20 });
        if (!isOk(res)) return;
        if (res.data) {
          this.items = res.data.items ?? [];
          this.unread = res.data.unread ?? 0;
        }
      } catch {
        // 轮询型数据，静默失败即可，不打断页面
      } finally {
        this.loading = false;
      }
    },
    /** 启动未读数轮询（已在跑则不重复起） */
    startPolling(intervalMs = 30000) {
      if (this.pollTimer) return;
      this.pollTimer = window.setInterval(async () => {
        try {
          const res = await notifyUnreadCount();
          if (!isOk(res)) return;
          const count = res.data?.count;
          if (typeof count === "number") this.unread = count;
        } catch {
          // 轮询失败静默，等待下个周期
        }
      }, intervalMs);
    },
    /** 停止轮询 */
    stopPolling() {
      if (this.pollTimer) {
        window.clearInterval(this.pollTimer);
        this.pollTimer = null;
      }
    },
    /** 标记单条已读（本地乐观更新 + 落库） */
    async markRead(id: string) {
      const item = this.items.find(it => it.id === id);
      if (item && !item.is_read) {
        item.is_read = true;
        if (this.unread > 0) this.unread -= 1;
      }
      try {
        await notifyMarkRead({ id });
      } catch {
        // 忽略：下次 refresh 会纠正状态
      }
    },
    /** 全部已读 */
    async markAllRead() {
      this.items.forEach(it => (it.is_read = true));
      this.unread = 0;
      try {
        await notifyMarkRead({ all: true });
      } catch {
        // 忽略：下次 refresh 会纠正状态
      }
    },
    /**
     * 本地即时插入一条通知到列表头部（不落库，刷新后消失）。
     * 仅用于前端当前会话内的即时提示；需持久化/跨用户的请走后端 notify.Service.Push。
     */
    pushLocal(input: NotifyPushInput) {
      localSeq += 1;
      const item: NotifyItem = {
        id: `local-${Date.now()}-${localSeq}`,
        title: input.title,
        content: input.content ?? "",
        level: input.level ?? "info",
        module: input.module ?? "",
        link: input.link ?? "",
        created_at: Math.floor(Date.now() / 1000),
        is_read: false
      };
      this.items.unshift(item);
      this.unread += 1;
    },
    /** 清空本地状态（登出等场景） */
    reset() {
      this.items = [];
      this.unread = 0;
      this.loading = false;
    }
  }
});

export function useNotifyStoreHook() {
  return useNotifyStore(store);
}

/**
 * 公用系统通知入口 —— 供各处需要「推一条通知」的业务调用。
 *
 * 用法（任意组件/模块内）：
 * ```ts
 * import { systemNotify } from "@/store/modules/notify";
 * systemNotify({ title: "导出完成", content: "共 120 条", level: "success", link: "/audit/log/index" });
 * ```
 *
 * 边界：
 * - 这是**前端即时通知**：只进当前页面的通知中心，刷新/切页后不落库、会消失；
 * - 需要**服务端通知**（跨用户、需持久化、离线也能看到）时，由后端 `notify.Service.Push`
 *   落库，前端靠轮询展示——请走接口，不要在前端伪造。
 */
export function systemNotify(input: NotifyPushInput) {
  useNotifyStoreHook().pushLocal(input);
}
