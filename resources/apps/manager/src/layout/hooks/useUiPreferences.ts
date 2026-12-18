/**
 * 外观偏好 → CSS 设计令牌。
 *
 * Vben 的「丝滑」很大一部分来自统一 token：圆角、字号、动效都由根节点变量驱动，
 * 组件不各自写死。这里把同类的三个旋钮收敛成可持久化偏好，并实时写入
 * `--axon-*` 与 Element Plus 的 `--el-*` 变量。
 */
export type MotionPreset = "fast" | "standard" | "slow" | "off";

const DEFAULT_RADIUS = 8;
const DEFAULT_FONT_SIZE = 14;
const DEFAULT_MOTION: MotionPreset = "standard";

const clamp = (value: number, min: number, max: number, fallback: number) => {
  return Number.isFinite(value)
    ? Math.min(max, Math.max(min, Math.round(value)))
    : fallback;
};

/** 圆角：偏好值 = 控件基准（sm），其余档位等比推导；同时更新 Element Plus。 */
export function applyRadius(value?: number) {
  const radius = clamp(value, 0, 16, DEFAULT_RADIUS);
  const xs = radius === 0 ? 0 : Math.max(2, Math.round(radius * 0.75));
  const md = radius === 0 ? 0 : Math.min(16, radius + 4);
  const lg = radius === 0 ? 0 : Math.min(16, radius + 8);
  const root = document.documentElement;
  root.style.setProperty("--axon-radius-xs", `${xs}px`);
  root.style.setProperty("--axon-radius-sm", `${radius}px`);
  root.style.setProperty("--axon-radius-base", `${radius}px`);
  root.style.setProperty("--axon-radius-md", `${md}px`);
  root.style.setProperty("--axon-radius-lg", `${lg}px`);
  root.style.setProperty("--el-border-radius-base", `${radius}px`);
  root.style.setProperty("--el-border-radius-small", `${xs}px`);
  root.style.setProperty(
    "--el-border-radius-round",
    radius === 0 ? "0px" : "999px"
  );
  root.style.setProperty("--el-card-border-radius", `${md}px`);
}

/** 字号：组件/菜单/基础文本；Tailwind 显式 text-* 仍按自身语义。 */
export function applyFontSize(value?: number) {
  const size = clamp(value, 13, 16, DEFAULT_FONT_SIZE);
  const root = document.documentElement;
  root.style.setProperty("--axon-font-size", `${size}px`);
  // 菜单文字比正文大一档，侧栏/顶部/双列都更容易扫读
  root.style.setProperty("--menu-font-size", `${size + 1}px`);
  root.style.setProperty("--el-font-size-base", `${size}px`);
  root.style.setProperty("--el-font-size-small", `${Math.max(11, size - 1)}px`);
  root.style.setProperty(
    "--el-font-size-extra-small",
    `${Math.max(10, size - 2)}px`
  );
  root.style.setProperty("--el-font-size-medium", `${size + 2}px`);
  root.style.setProperty("--el-font-size-large", `${size + 4}px`);
  root.style.setProperty("--el-font-size-extra-large", `${size + 6}px`);
}

const MOTION_TOKENS: Record<
  MotionPreset,
  {
    fast: string;
    base: string;
    slow: string;
    pure: string;
    el: string;
  }
> = {
  fast: {
    fast: "90ms",
    base: "140ms",
    slow: "180ms",
    pure: "0.16s",
    el: "0.14s"
  },
  standard: {
    fast: "120ms",
    base: "180ms",
    slow: "240ms",
    pure: "0.3s",
    el: "0.18s"
  },
  slow: {
    fast: "160ms",
    base: "240ms",
    slow: "320ms",
    pure: "0.4s",
    el: "0.24s"
  },
  off: { fast: "1ms", base: "1ms", slow: "1ms", pure: "0.001s", el: "0.001s" }
};

/** 动效：统一 transition 时长；off 用于低动效偏好/排障。 */
export function applyMotion(value?: string) {
  const preset: MotionPreset =
    value === "fast" || value === "slow" || value === "off"
      ? value
      : value === "standard"
        ? "standard"
        : DEFAULT_MOTION;
  const token = MOTION_TOKENS[preset];
  const root = document.documentElement;
  root.style.setProperty("--axon-duration-fast", token.fast);
  root.style.setProperty("--axon-duration", token.base);
  root.style.setProperty("--axon-duration-slow", token.slow);
  root.style.setProperty("--pure-transition-duration", token.pure);
  root.style.setProperty("--el-transition-duration", token.el);
  root.style.setProperty("--el-transition-duration-fast", token.fast);
}
