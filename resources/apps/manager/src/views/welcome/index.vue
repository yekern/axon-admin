<script setup lang="ts">
import { computed, markRaw, onBeforeUnmount, onMounted, ref } from "vue";
import { Odometer, Paperclip, Timer, User } from "@element-plus/icons-vue";
import type { EChartsCoreOption } from "echarts/core";
import { useI18n } from "vue-i18n";
import echarts from "@/plugins/echarts";
import { ElMessage } from "element-plus";
import { errText, errorMessage, isOk } from "@/utils/result";
import { useUserStoreHook } from "@/store/modules/user";
import {
  dashboardOverview,
  type LatestLog,
  type OverviewVo,
  type TrendPoint
} from "@/api/dashboard";

defineOptions({ name: "Welcome" });

const { t } = useI18n();
const userStore = useUserStoreHook();

// ==================== 数据加载 ====================

const loading = ref(false);
const vo = ref<OverviewVo | null>(null);

const loadOverview = async () => {
  loading.value = true;
  try {
    const res: any = await dashboardOverview();
    if (isOk(res)) {
      vo.value = res.data as OverviewVo;
      renderCharts();
      return;
    }
    ElMessage.error(errText(res, t("framework.welcome.loadFail")));
  } catch (error) {
    ElMessage.error(errorMessage(error, t("framework.welcome.loadFail")));
  } finally {
    loading.value = false;
  }
};

// ==================== 问候与时钟 ====================

const now = ref(new Date());
let clockTimer: number | undefined;
const startClock = () => {
  clockTimer = window.setInterval(() => {
    now.value = new Date();
  }, 1000);
};

const WEEKDAY_KEYS = [
  "framework.welcome.weekday.sun",
  "framework.welcome.weekday.mon",
  "framework.welcome.weekday.tue",
  "framework.welcome.weekday.wed",
  "framework.welcome.weekday.thu",
  "framework.welcome.weekday.fri",
  "framework.welcome.weekday.sat"
];

const greeting = computed(() => {
  const h = now.value.getHours();
  if (h < 6) return t("framework.welcome.greet.lateNight");
  if (h < 9) return t("framework.welcome.greet.morning");
  if (h < 12) return t("framework.welcome.greet.forenoon");
  if (h < 14) return t("framework.welcome.greet.noon");
  if (h < 18) return t("framework.welcome.greet.afternoon");
  return t("framework.welcome.greet.evening");
});

const clockText = computed(() => {
  const d = now.value;
  const p = (n: number) => String(n).padStart(2, "0");
  return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
});

const dateText = computed(() => {
  const d = now.value;
  return t("framework.welcome.date", {
    year: d.getFullYear(),
    month: d.getMonth() + 1,
    day: d.getDate(),
    weekday: t(WEEKDAY_KEYS[d.getDay()])
  });
});

const showName = computed(
  () => userStore.nickname || userStore.username || t("framework.welcome.admin")
);

/** 问候行(问候词 + 姓名,标点随语言) */
const greetLine = computed(() =>
  t("framework.welcome.greetLine", {
    greeting: greeting.value,
    name: showName.value
  })
);

onMounted(() => {
  startClock();
  initCharts();
  loadOverview();
});

onBeforeUnmount(() => {
  if (clockTimer) window.clearInterval(clockTimer);
  resizeObserver?.disconnect();
  themeObserver?.disconnect();
  userChart?.dispose();
  opsChart?.dispose();
});

// ==================== 格式化工具 ====================

/** 千分位计数 */
const count = (n: number): string => n.toLocaleString("zh-CN");

/** 字节 → 人类可读容量 */
const fmtSize = (bytes: number): string => {
  if (!bytes) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let v = bytes;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i += 1;
  }
  return `${v >= 10 || i === 0 ? Math.round(v) : v.toFixed(1)} ${units[i]}`;
};

/** 时间戳(秒) → MM-DD HH:mm */
const fmtTime = (ts: number): string => {
  if (!ts) return "-";
  const d = new Date(ts * 1000);
  const p = (n: number) => String(n).padStart(2, "0");
  return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
};

// ==================== hero 副文案 ====================

const heroSub = computed(() => {
  const v = vo.value;
  if (!v) return t("framework.welcome.heroSub.loading");
  if (v.audit.today > 0)
    return t("framework.welcome.heroSub.ops", {
      count: v.audit.today,
      failed: v.audit.failed
    });
  return t("framework.welcome.heroSub.smooth");
});

// ==================== KPI 卡片 ====================

interface KpiCard {
  key: string;
  label: string;
  icon: unknown;
  tint: string; // 图标底色(10% 透明度由内联样式叠出)
}

const KPI_ICONS = {
  user: markRaw(User),
  timer: markRaw(Timer),
  clip: markRaw(Paperclip),
  gauge: markRaw(Odometer)
};

const kpiCards: KpiCard[] = [
  {
    key: "users",
    label: t("framework.welcome.kpi.users"),
    icon: KPI_ICONS.user,
    tint: "var(--c1)"
  },
  {
    key: "jobs",
    label: t("framework.welcome.kpi.jobs"),
    icon: KPI_ICONS.timer,
    tint: "var(--c5)"
  },
  {
    key: "attachments",
    label: t("framework.welcome.kpi.attachments"),
    icon: KPI_ICONS.clip,
    tint: "var(--c3)"
  },
  {
    key: "audit",
    label: t("framework.welcome.kpi.audit"),
    icon: KPI_ICONS.gauge,
    tint: "var(--c2)"
  }
];

/** 卡主数值(已格式化) */
const kpiValue = (key: string): string => {
  const v = vo.value;
  if (!v) return "-";
  switch (key) {
    case "users":
      return count(v.users.total);
    case "jobs":
      return count(v.jobs.enabled);
    case "attachments":
      return count(v.attachments.total);
    case "audit":
      return count(v.audit.today);
  }
  return "-";
};

/** 卡副文案 */
const kpiSub = (key: string): string => {
  const v = vo.value;
  if (!v) return "";
  switch (key) {
    case "users":
      return t("framework.welcome.kpi.usersSub", {
        today: v.users.today,
        yesterday: v.users.yesterday
      });
    case "jobs":
      return t("framework.welcome.kpi.jobsSub", { failed: v.jobs.failed });
    case "attachments":
      return t("framework.welcome.kpi.attachmentsSub", {
        size: fmtSize(v.attachments.total_size)
      });
    case "audit":
      return t("framework.welcome.kpi.auditSub", { failed: v.audit.failed });
  }
  return "";
};

/** 异常类卡(有失败时红色强调值,0 显示常色) */
const kpiValueClass = (key: string): string => {
  const v = vo.value;
  if (!v) return "";
  const hot =
    (key === "jobs" && v.jobs.failed > 0) ||
    (key === "audit" && v.audit.failed > 0);
  return hot ? "is-hot" : "";
};

// ==================== 图表 ====================

const userChartEl = ref<HTMLElement>();
const opsChartEl = ref<HTMLElement>();
let userChart: ReturnType<typeof echarts.init> | null = null;
let opsChart: ReturnType<typeof echarts.init> | null = null;
let resizeObserver: ResizeObserver | null = null;
let themeObserver: MutationObserver | null = null;

/** 读主题 CSS 变量(明/暗两态自动适配) */
const cssVar = (name: string, fallback: string): string =>
  getComputedStyle(document.documentElement).getPropertyValue(name).trim() ||
  fallback;

const axisText = () => cssVar("--el-text-color-secondary", "#909399");
const axisLine = () => cssVar("--el-border-color-lighter", "#ebeef5");

const initCharts = () => {
  userChart = userChartEl.value ? echarts.init(userChartEl.value) : null;
  opsChart = opsChartEl.value ? echarts.init(opsChartEl.value) : null;

  const targets = [userChartEl.value, opsChartEl.value].filter(
    Boolean
  ) as HTMLElement[];
  if (targets.length) {
    resizeObserver = new ResizeObserver(() => {
      userChart?.resize();
      opsChart?.resize();
    });
    targets.forEach(el => resizeObserver!.observe(el));
  }
  // 明暗主题切换后刷新文字/边框色
  themeObserver = new MutationObserver(() => renderCharts());
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ["class", "data-theme-pack", "style"]
  });
};

/** 单日计数折线(近 14 日;面积淡染,数据点直接标注) */
const buildTrendOption = (
  points: TrendPoint[],
  series: { name: string; data: number[]; color: string }[]
): EChartsCoreOption => ({
  grid: { left: 8, right: 16, top: 36, bottom: 4, containLabel: true },
  tooltip: { trigger: "axis" },
  legend: {
    show: true,
    right: 0,
    top: 0,
    icon: "roundRect",
    itemWidth: 10,
    itemHeight: 10,
    textStyle: { color: axisText(), fontSize: 11 }
  },
  xAxis: {
    type: "category",
    boundaryGap: false,
    data: points.map(p => p.date),
    axisLine: { lineStyle: { color: axisLine() } },
    axisTick: { show: false },
    axisLabel: { color: axisText(), fontSize: 11 }
  },
  yAxis: {
    type: "value",
    minInterval: 1,
    splitLine: { lineStyle: { color: axisLine(), type: "dashed" } },
    axisLabel: { color: axisText(), fontSize: 11 }
  },
  series: series.map(s => ({
    name: s.name,
    type: "line",
    smooth: true,
    symbol: "circle",
    symbolSize: 5,
    showSymbol: false,
    lineStyle: { width: 2, color: s.color },
    itemStyle: { color: s.color },
    areaStyle: {
      color: {
        type: "linear",
        x: 0,
        y: 0,
        x2: 0,
        y2: 1,
        colorStops: [
          { offset: 0, color: `${s.color}33` },
          { offset: 1, color: `${s.color}00` }
        ]
      }
    },
    data: s.data
  }))
});

const renderCharts = () => {
  const v = vo.value;
  if (!v) return;
  userChart?.setOption(
    buildTrendOption(v.trend, [
      {
        name: t("framework.welcome.panel.userTrend"),
        data: v.trend.map(p => p.cnt),
        color: cssVar("--c1", "#4091f7")
      }
    ]),
    true
  );
  opsChart?.setOption(
    buildTrendOption(v.log_trend, [
      {
        name: t("framework.welcome.legend.ops"),
        data: v.log_trend.map(p => p.cnt),
        color: cssVar("--c5", "#10b981")
      },
      {
        name: t("framework.welcome.legend.failed"),
        data: v.fail_trend.map(p => p.cnt),
        color: cssVar("--axon-danger", "#f43f5e")
      }
    ]),
    true
  );
};

// ==================== 最近操作动态 ====================

const logs = computed<LatestLog[]>(() => vo.value?.latest_logs ?? []);
</script>

<template>
  <div v-loading="loading" class="welcome">
    <!-- 问候横幅 -->
    <section class="hero">
      <svg
        class="hero-scene"
        viewBox="0 0 1440 240"
        preserveAspectRatio="none"
        aria-hidden="true"
        focusable="false"
      >
        <defs>
          <linearGradient
            id="hero-wave-gradient"
            x1="0"
            y1="0"
            x2="1440"
            y2="0"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0" stop-color="#fff" stop-opacity="0" />
            <stop offset="0.32" stop-color="#fff" stop-opacity="0.28" />
            <stop offset="0.7" stop-color="#fff" stop-opacity="0.12" />
            <stop offset="1" stop-color="#fff" stop-opacity="0" />
          </linearGradient>
          <radialGradient id="hero-orb-gradient">
            <stop offset="0" stop-color="#e0f2fe" stop-opacity="0.26" />
            <stop offset="1" stop-color="#e0f2fe" stop-opacity="0" />
          </radialGradient>
        </defs>

        <g class="hero-orb hero-orb--a">
          <circle cx="1090" cy="34" r="180" fill="url(#hero-orb-gradient)" />
        </g>
        <g class="hero-orb hero-orb--b">
          <circle cx="770" cy="232" r="140" fill="url(#hero-orb-gradient)" />
        </g>

        <g fill="none" stroke="url(#hero-wave-gradient)" stroke-linecap="round">
          <path
            class="hero-wave hero-wave--base"
            d="M-80 188 C 260 120, 500 248, 820 166 S 1280 72, 1520 142"
          />
          <path
            class="hero-wave hero-wave--base"
            d="M-80 220 C 220 150, 480 285, 860 196 S 1300 100, 1520 176"
          />
          <path
            class="hero-wave hero-wave--base"
            d="M-80 154 C 300 82, 560 214, 900 128 S 1320 46, 1520 104"
          />

          <path
            class="hero-wave hero-wave--flow hero-wave--a"
            d="M-80 188 C 260 120, 500 248, 820 166 S 1280 72, 1520 142"
          />
          <path
            class="hero-wave hero-wave--flow hero-wave--b"
            d="M-80 220 C 220 150, 480 285, 860 196 S 1300 100, 1520 176"
          />
          <path
            class="hero-wave hero-wave--flow hero-wave--c"
            d="M-80 154 C 300 82, 560 214, 900 128 S 1320 46, 1520 104"
          />
        </g>
      </svg>

      <div class="hero-main">
        <p class="hero-greet">{{ greetLine }}</p>
        <h2 class="hero-title">{{ t("framework.welcome.heroTitle") }}</h2>
        <p class="hero-sub">{{ heroSub }}</p>
      </div>
      <div class="hero-clock">
        <p class="clock-time">{{ clockText }}</p>
        <p class="clock-date">{{ dateText }}</p>
      </div>
    </section>

    <!-- KPI 指标卡 -->
    <section class="kpis">
      <article
        v-for="card in kpiCards"
        :key="card.key"
        class="kpi"
        :style="{ '--tint': card.tint }"
      >
        <span class="kpi-icon">
          <el-icon :size="22"><component :is="card.icon" /></el-icon>
        </span>
        <div class="kpi-body">
          <p class="kpi-label">{{ card.label }}</p>
          <p class="kpi-value" :class="kpiValueClass(card.key)">
            {{ kpiValue(card.key) }}
          </p>
          <p class="kpi-sub">{{ kpiSub(card.key) }}</p>
        </div>
      </article>
    </section>

    <!-- 趋势图 -->
    <section class="grid">
      <div class="panel">
        <div class="panel-head">
          <h3>{{ t("framework.welcome.panel.userTrend") }}</h3>
          <span class="panel-tip">{{
            t("framework.welcome.panelTip.userTrend")
          }}</span>
        </div>
        <div ref="userChartEl" class="chart" />
      </div>
      <div class="panel">
        <div class="panel-head">
          <h3>{{ t("framework.welcome.panel.opsTrend") }}</h3>
          <span class="panel-tip">{{
            t("framework.welcome.panelTip.opsTrend")
          }}</span>
        </div>
        <div ref="opsChartEl" class="chart" />
      </div>
    </section>

    <!-- 最近操作动态 -->
    <section class="panel log-panel">
      <div class="panel-head">
        <h3>{{ t("framework.welcome.panel.latestLogs") }}</h3>
        <span class="panel-tip">{{
          t("framework.welcome.panelTip.latestLogs")
        }}</span>
      </div>
      <el-empty
        v-if="!logs.length"
        :description="t('framework.welcome.log.empty')"
        :image-size="60"
      />
      <ul v-else class="log-feed">
        <li v-for="(log, i) in logs" :key="i" class="log-row">
          <span class="log-dot" :class="log.success === 'N' ? 'fail' : 'ok'" />
          <span class="log-module">{{ log.module }}</span>
          <span class="log-action">{{ log.action }}</span>
          <span class="log-user">{{ log.username || "-" }}</span>
          <span class="log-time">{{ fmtTime(log.created_at) }}</span>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped lang="scss">
.welcome {
  @keyframes hero-orb-float {
    from {
      transform: translate3d(-18px, 8px, 0);
    }

    to {
      transform: translate3d(24px, -14px, 0);
    }
  }

  @keyframes hero-wave-flow {
    to {
      stroke-dashoffset: -680;
    }
  }

  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 16px 0;

  // ===== 问候横幅 =====
  .hero {
    position: relative;
    display: flex;
    gap: 24px;
    align-items: center;
    justify-content: space-between;
    padding: 28px 36px;
    overflow: hidden;
    color: white;
    background:
      radial-gradient(
        90% 150% at 88% 0%,
        color-mix(in srgb, var(--el-color-primary) 24%, transparent) 0%,
        transparent 58%
      ),
      linear-gradient(
        120deg,
        color-mix(in srgb, var(--el-color-primary) 42%, black) 0%,
        color-mix(in srgb, var(--el-color-primary) 30%, black) 55%,
        color-mix(in srgb, var(--el-color-primary) 36%, black) 130%
      );
    border-radius: var(--axon-radius-lg, 16px);
    box-shadow: 0 10px 30px
      color-mix(in srgb, var(--el-color-primary) 22%, transparent);
    isolation: isolate;

    .hero-scene {
      position: absolute;
      inset: 0;
      z-index: 0;
      width: 100%;
      height: 100%;
      pointer-events: none;
    }

    .hero-orb {
      transform-origin: center;
      transform-box: fill-box;
      animation: hero-orb-float 16s var(--axon-ease-out, ease-in-out) infinite
        alternate;

      &--b {
        animation-duration: 22s;
        animation-delay: -9s;
      }
    }

    .hero-wave {
      vector-effect: non-scaling-stroke;
    }

    .hero-wave--base {
      stroke-opacity: 0.16;
      stroke-width: 1;
    }

    .hero-wave--flow {
      stroke-width: 1.8;
      stroke-dasharray: 150 530;
      animation: hero-wave-flow 20s linear infinite;
    }

    .hero-wave--b {
      animation-duration: 25s;
      animation-delay: -8s;
    }

    .hero-wave--c {
      animation-duration: 22s;
      animation-delay: -14s;
    }

    .hero-main {
      position: relative;
      z-index: 1;
    }

    .hero-greet {
      margin: 0 0 6px;
      font-size: 16px;
      color: color-mix(in srgb, white 88%, transparent);
      letter-spacing: 0.6px;
    }

    .hero-title {
      margin: 0 0 10px;
      font-size: 30px;
      font-weight: 700;
      letter-spacing: 0.5px;
    }

    .hero-sub {
      margin: 0;
      font-size: 13px;
      color: color-mix(in srgb, white 76%, transparent);
    }

    .hero-clock {
      position: relative;
      z-index: 1;
      flex-shrink: 0;
      text-align: right;

      .clock-time {
        margin: 0;
        font-size: 42px;
        font-weight: 200;
        font-variant-numeric: tabular-nums;
        line-height: 1.15;
        letter-spacing: 3px;
        text-shadow: 0 2px 12px rgb(0 0 0 / 12%);
      }

      .clock-date {
        margin: 4px 0 0;
        font-size: 13px;
        color: color-mix(in srgb, white 84%, transparent);
        letter-spacing: 1px;
      }
    }
  }

  // ===== KPI 卡片 =====
  .kpis {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
  }

  .kpi {
    display: flex;
    gap: 12px;
    align-items: center;
    padding: 18px 16px;
    background: var(--axon-surface);
    border: 1px solid var(--axon-border);
    border-radius: var(--axon-radius-md, 12px);
    box-shadow: var(--axon-elevation-1);

    .kpi-icon {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      justify-content: center;
      width: 46px;
      height: 46px;
      color: var(--tint);
      background: color-mix(in srgb, var(--tint) 12%, transparent);
      border-radius: var(--axon-radius-md, 12px);
    }

    .kpi-body {
      min-width: 0;
    }

    .kpi-label {
      margin: 0 0 3px;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }

    .kpi-value {
      margin: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      font-size: 21px;
      font-weight: 700;
      font-variant-numeric: tabular-nums;
      line-height: 1.25;
      color: var(--el-text-color-primary);
      white-space: nowrap;

      &.is-hot {
        color: var(--el-color-danger);
      }
    }

    .kpi-sub {
      margin: 2px 0 0;
      overflow: hidden;
      text-overflow: ellipsis;
      font-size: 11px;
      color: var(--el-text-color-secondary);
      white-space: nowrap;
    }
  }

  // ===== 通用面板与栅格 =====
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 14px;
  }

  .panel {
    min-width: 0;
    padding: 16px 18px 18px;
    background: var(--axon-surface);
    border: 1px solid var(--axon-border);
    border-radius: var(--axon-radius-md, 12px);
    box-shadow: var(--axon-elevation-1);
  }

  .panel-head {
    display: flex;
    gap: 12px;
    align-items: baseline;
    justify-content: space-between;
    margin-bottom: 12px;

    h3 {
      margin: 0;
      font-size: 15px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    .panel-tip {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }

  .chart {
    width: 100%;
    height: 300px;
  }

  // ===== 操作动态 =====
  .log-panel {
    .log-feed {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      column-gap: 40px;
      padding: 0;
      margin: 0;
      list-style: none;
    }

    .log-row {
      display: flex;
      gap: 8px;
      align-items: center;
      min-width: 0;
      padding: 7px 2px;
      font-size: 12px;
      border-bottom: 1px dashed var(--el-border-color-extra-light);

      .log-dot {
        flex-shrink: 0;
        width: 7px;
        height: 7px;
        border-radius: 50%;

        &.ok {
          background: var(--axon-success);
          box-shadow: 0 0 0 3px rgb(16 185 129 / 15%);
        }

        &.fail {
          background: var(--axon-danger);
          box-shadow: 0 0 0 3px rgb(244 63 94 / 15%);
        }
      }

      .log-module {
        flex-shrink: 0;
        padding: 1px 6px;
        font-size: 11px;
        color: var(--el-color-primary);
        background: color-mix(
          in srgb,
          var(--el-color-primary) 10%,
          transparent
        );
        border-radius: var(--axon-radius-xs, 6px);
      }

      .log-action {
        overflow: hidden;
        text-overflow: ellipsis;
        color: var(--el-text-color-regular);
        white-space: nowrap;
      }

      .log-user {
        flex-shrink: 0;
        color: var(--el-text-color-secondary);
      }

      .log-time {
        flex-shrink: 0;
        margin-left: auto;
        font-size: 11px;
        font-variant-numeric: tabular-nums;
        color: var(--el-text-color-placeholder);
      }
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero-orb,
  .hero-wave--flow {
    animation: none;
  }
}

// ===== 响应式 =====
@media screen and (width <= 1280px) {
  .welcome {
    .grid {
      grid-template-columns: 1fr;
    }
  }
}

@media screen and (width <= 900px) {
  .welcome {
    .kpis {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .hero {
      flex-direction: column;
      align-items: flex-start;

      .hero-clock {
        text-align: left;

        .clock-time {
          font-size: 32px;
        }
      }
    }

    .log-panel .log-feed {
      grid-template-columns: 1fr;
    }
  }
}

@media screen and (width <= 560px) {
  .welcome {
    .kpis {
      grid-template-columns: 1fr;
    }
  }
}
</style>
