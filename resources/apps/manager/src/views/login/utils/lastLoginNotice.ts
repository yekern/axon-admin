import { h, type CSSProperties, type VNode } from "vue";
import { ElNotification, type NotificationHandle } from "element-plus";
import { i18n } from "@/locales";
import { formatDateTime } from "@/utils/formatTime";
import type { LastLoginInfo } from "@/api/user";

/** 自动关闭时长(ms);也是进度条的倒计时时长,两处同源 */
const AUTO_CLOSE_MS = 8000;

/**
 * 登录提醒:登录成功后右下角通知,报告**上次**登录的时间 / IP / 归属地。
 *
 * 快照由后端在覆盖 `sys_user.login_at/login_ip` **之前**取好随登录响应下发
 * (见 docs/architecture/login-notice-design.md);首次登录无快照,不打扰。
 *
 * 样式内联(而不是写全局类):ElNotification 挂载到 body,页面 scoped 样式够不着;
 * 取 `--el-text-color-*` / `--el-border-color-*` 令牌,亮暗主题自动跟随。
 *
 * **计时自管**:ElNotification 自带倒计时在 `mouseenter` 时 `clearTimer()`、移出才重启
 * (`notification.vue` 源码),鼠标正好停在右下角通知上就永远不关——看着像"只能手动关"。
 * 所以 `duration: 0` 关掉它的计时,由这里统一驱动「到点关闭 + 底部进度条」,
 * 悬停不再冻结(要提前关就点右上角 ×)。
 */
export function notifyLastLogin(lastLogin?: LastLoginInfo | null): void {
  if (!lastLogin?.at) return;

  const unknown = i18n.global.t("framework.login.lastLoginUnknown");
  const region =
    [lastLogin.province, lastLogin.city].filter(Boolean).join(" ") || unknown;

  // 计时器 id:先置 0(手动关闭可能先于赋值,clearTimeout(0) 是安全空操作)
  let timer = 0;
  const notify: NotificationHandle = ElNotification({
    title: i18n.global.t("framework.login.lastLoginTitle"),
    message: h("div", null, [
      row(
        i18n.global.t("framework.login.lastLoginTime"),
        formatDateTime(lastLogin.at)
      ),
      row(
        i18n.global.t("framework.login.lastLoginIp"),
        lastLogin.ip || unknown
      ),
      row(i18n.global.t("framework.login.lastLoginRegion"), region),
      h("div", { style: HINT }, i18n.global.t("framework.login.lastLoginHint")),
      countdownBar()
    ]),
    type: "info",
    showClose: true,
    // 右下角:避开 48px 顶栏与页签栏,也让开顶栏那排图标(全屏/语言/用户)与
    // 顶部的「登录成功」提示——两个弹窗上下分开,不挤在一处
    position: "bottom-right",
    offset: 24,
    duration: 0,
    // 手动关闭(×)→ 撤掉待触发的自动关闭,避免对已销毁实例再 close
    onClose: () => window.clearTimeout(timer)
  });
  timer = window.setTimeout(() => notify.close(), AUTO_CLOSE_MS);
}

/** 底部倒计时进度条:进度走完即关闭(动画与 setTimeout 同时起步,肉眼无差) */
function countdownBar(): VNode {
  const track: CSSProperties = {
    marginTop: "8px",
    height: "2px",
    borderRadius: "1px",
    background: "var(--el-fill-color)"
  };
  const fill: CSSProperties = {
    width: "100%",
    height: "100%",
    borderRadius: "inherit",
    background: "var(--el-color-info)",
    transformOrigin: "left center"
  };
  return h("div", { style: track }, [
    h("div", {
      style: fill,
      onVnodeMounted: ({ el }) => startDrain(el as HTMLElement)
    })
  ]);
}

/** 进度条从满到空;`prefers-reduced-motion` 下不动画(静态即终态),但到点照关 */
function startDrain(el: HTMLElement): void {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  el.animate([{ transform: "scaleX(1)" }, { transform: "scaleX(0)" }], {
    duration: AUTO_CLOSE_MS,
    easing: "linear",
    fill: "forwards"
  });
}

/** 标签+值 一行 */
function row(label: string, value: string): VNode {
  return h("div", { style: ROW }, [
    h("span", { style: LABEL }, label),
    h("span", { style: VALUE }, value)
  ]);
}

const ROW: CSSProperties = {
  display: "flex",
  gap: "8px",
  alignItems: "baseline"
};

const LABEL: CSSProperties = {
  flex: "0 0 3.5em",
  fontSize: "12px",
  lineHeight: "20px",
  color: "var(--el-text-color-secondary)"
};

const VALUE: CSSProperties = {
  fontSize: "12px",
  lineHeight: "20px",
  color: "var(--el-text-color-primary)",
  // IP/时间等宽对齐,视线好扫
  fontVariantNumeric: "tabular-nums",
  wordBreak: "break-all"
};

const HINT: CSSProperties = {
  marginTop: "6px",
  paddingTop: "6px",
  fontSize: "12px",
  lineHeight: "18px",
  color: "var(--el-text-color-secondary)",
  borderTop: "1px solid var(--el-border-color-lighter)"
};
