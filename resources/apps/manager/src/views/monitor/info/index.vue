<script setup lang="ts">
/**
 * 运行信息 —— 运维仪表台
 * 设计:顶部健康横幅 + KPI + 服务端趋势/流量 + 主机/运行时/依赖/运营/部署分组。
 * 数据一次来自 /admin/api/monitor/info(嵌套分组);重探测项在服务端缓存,10s 自动刷新。
 */
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { Refresh } from "@element-plus/icons-vue";
import {
  monitorInfo,
  monitorSlowQueries,
  type HealthCheck,
  type MonitorInfo,
  type SlowQuery
} from "@/api/monitor";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({ name: "MonitorInfoPage" });

const { t } = useI18n();

const info = ref<MonitorInfo | null>(null);
const loading = ref(false);
const lastRefresh = ref("--");
const mysqlSlowRows = ref<SlowQuery[]>([]);
const slowLoading = ref(false);

const load = async (silent = false) => {
  if (!silent) loading.value = true;
  try {
    const res: any = await monitorInfo();
    if (isOk(res)) {
      info.value = res.data;
      lastRefresh.value = new Date().toLocaleTimeString("zh-CN", {
        hour12: false
      });
    } else if (!silent) {
      ElMessage.error(errText(res, t("monitor.infoLoadFail")));
    }
  } catch (error) {
    if (!silent) {
      ElMessage.error(errorMessage(error, t("monitor.infoLoadFail")));
    }
  } finally {
    loading.value = false;
  }
};

// ============ 健康状态 ============
const healthStatus = computed(() => info.value?.health?.status ?? "ok");
const healthClass = computed(() =>
  healthStatus.value === "error"
    ? "is-down"
    : healthStatus.value === "warn"
      ? "is-warn"
      : "is-ok"
);
const bannerTitle = computed(() =>
  healthStatus.value === "error"
    ? "SYSTEM DEGRADED"
    : healthStatus.value === "warn"
      ? "SYSTEM WARNING"
      : "SYSTEM NOMINAL"
);
const healthChecks = computed<HealthCheck[]>(
  () => info.value?.health?.checks ?? []
);

const CHECK_LABELS: Record<string, string> = {
  db: "monitor.infoCheckDb",
  redis: "monitor.infoCheckRedis",
  memory: "monitor.infoCheckMemory",
  disk: "monitor.infoCheckDisk",
  heap: "monitor.infoCheckHeap",
  pool: "monitor.infoCheckPool",
  http5xx: "monitor.infoCheckHttp5xx"
};
const checkLabel = (key: string) =>
  CHECK_LABELS[key] ? t(CHECK_LABELS[key]) : key;
const checkValue = (check: HealthCheck) => {
  if (check.key === "db" || check.key === "redis") return "";
  const digits = check.key === "http5xx" ? 2 : 1;
  return `${Number(check.value).toFixed(digits)}%`;
};
const statusText = (status: string) =>
  status === "ok"
    ? t("monitor.infoStatusOk")
    : status === "warn"
      ? t("monitor.infoStatusWarn")
      : t("monitor.infoStatusBad");

// ============ 格式化 ============
const fmtPercent = (v: number | null | undefined, digits = 1) =>
  v == null || Number.isNaN(Number(v)) ? "—" : `${Number(v).toFixed(digits)}%`;
const fmtMB = (v: number | null | undefined) => {
  if (v == null || Number.isNaN(Number(v))) return "—";
  const n = Number(v);
  return n >= 1024 ? `${(n / 1024).toFixed(2)} GB` : `${n.toFixed(1)} MB`;
};
const fmtMs = (v: number | null | undefined) => {
  if (v == null || Number.isNaN(Number(v))) return "—";
  return Number(v) >= 1000
    ? `${(Number(v) / 1000).toFixed(2)} s`
    : `${Number(v).toFixed(0)} ms`;
};
const fmtNum = (v: number | null | undefined, digits = 0) => {
  if (v == null || Number.isNaN(Number(v))) return "—";
  return Number(v).toLocaleString("zh-CN", {
    maximumFractionDigits: digits,
    minimumFractionDigits: digits
  });
};
const fmtCount = (v: number | null | undefined) => fmtNum(v, 0);
const fmtCommitTime = (v?: string) => {
  if (!v) return "—";
  const date = new Date(v);
  return Number.isNaN(date.getTime())
    ? v
    : date.toLocaleString("zh-CN", { hour12: false });
};
const sampleTime = (ts: number) =>
  new Date(Number(ts) * 1000).toLocaleTimeString("zh-CN", { hour12: false });

const fmtUptime = (seconds: number) => {
  const sec = Math.max(0, Math.floor(seconds || 0));
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0)
    return {
      main: `${d}`,
      unit: t("monitor.infoUnitDay"),
      sub: t("monitor.infoSubDayHours", { h, m })
    };
  if (h > 0)
    return {
      main: `${h}`,
      unit: t("monitor.infoUnitHour"),
      sub: t("monitor.infoSubHourMin", { m, s: sec % 60 })
    };
  return {
    main: `${m}`,
    unit: t("monitor.infoUnitMinute"),
    sub: t("monitor.infoSubMinSec", { s: sec % 60 })
  };
};
const fmtUptimeText = (seconds: number) => {
  const v = fmtUptime(seconds);
  return `${v.main} ${v.unit}${v.sub ? ` (${v.sub})` : ""}`;
};
const uptime = computed(() => fmtUptime(info.value?.uptime_seconds ?? 0));

const meterClass = (pct: number | null | undefined) => {
  const v = Number(pct ?? 0);
  return v >= 90 ? "danger" : v >= 80 ? "warn" : "";
};
const pctWidth = (pct: number | null | undefined) => {
  if (pct == null || Number.isNaN(Number(pct))) return "0%";
  return `${Math.min(100, Math.max(0, Number(pct)))}%`;
};
// ============ KPI ============
const primaryDisk = computed(() => {
  const disks = info.value?.system?.disks ?? [];
  if (!disks.length) return null;
  return disks.reduce((max, disk) =>
    Number(disk.used_percent) > Number(max.used_percent) ? disk : max
  );
});
// 磁盘卷只下发业务标签(storage/log),本地路径不下发也不展示。
const diskLabel = (label: string) =>
  String(label ?? "")
    .split("/")
    .map(part =>
      part === "storage"
        ? t("monitor.infoDiskStorage")
        : part === "log"
          ? t("monitor.infoDiskLog")
          : part
    )
    .join(" / ");
const osText = computed(() => {
  const s = info.value?.system;
  if (!s) return "—";
  const platform = [s.platform, s.platform_version].filter(Boolean).join(" ");
  return [platform, s.kernel_arch].filter(Boolean).join(" / ") || "—";
});
const loadText = computed(() => {
  const s = info.value?.system;
  return s
    ? `${s.load1.toFixed(2)} / ${s.load5.toFixed(2)} / ${s.load15.toFixed(2)}`
    : "—";
});

// ============ 趋势(SVG 自绘,服务端 10s 采样) ============
const W = 600;
const H = 170;

const trend = computed(() => info.value?.trend ?? []);
const heapValues = computed(() => trend.value.map(p => Number(p.heap_mb)));
const goroutineValues = computed(() =>
  trend.value.map(p => Number(p.goroutines))
);

// 两条曲线量纲不同(堆 MB / goroutines 个),各用一条从 0 起的纵轴,
// 并在图两侧标注刻度。不能按各自 min~max 归一化:那会把 4~9MB 的 GC 锯齿拉满整块面板,
// 谷底(GC 后的存活堆)看起来像「堆内存掉到 0」,goroutines 1 个的波动也会被放大成巨浪。
const niceMax = (values: number[]) => {
  const max = Math.max(0, ...values);
  if (!(max > 0)) return 1;
  const raw = max * 1.05;
  const mag = 10 ** Math.floor(Math.log10(raw));
  const steps = [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10];
  return (steps.find(s => s * mag >= raw) ?? 10) * mag;
};
const heapAxisMax = computed(() => niceMax(heapValues.value));
const goroutineAxisMax = computed(() => niceMax(goroutineValues.value));

const linePath = (values: number[], axisMax: number) => {
  if (!values.length) return "";
  const step = values.length > 1 ? W / (values.length - 1) : W;
  return values
    .map((v, i) => {
      const y = H - (Math.max(0, v) / axisMax) * H;
      return `${i === 0 ? "M" : "L"}${(i * step).toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
};

const areaPath = (values: number[], axisMax: number) => {
  if (!values.length) return "";
  const top = linePath(values, axisMax);
  if (values.length === 1) return `${top} L0,${H} L${W},${H} Z`;
  return `${top} L${W},${H} L0,${H} Z`;
};

// 左:堆(MB);右:goroutines(个)。各三条刻度对齐网格线的 0/50%/100%。
const heapTicks = computed(() =>
  [heapAxisMax.value, heapAxisMax.value / 2, 0].map(v => fmtMB(v))
);
const goroutineTicks = computed(() =>
  [goroutineAxisMax.value, Math.round(goroutineAxisMax.value / 2), 0].map(v =>
    fmtCount(v)
  )
);

const trendRange = computed(() => {
  const points = trend.value;
  if (points.length < 2) return t("monitor.infoTrendSampling");
  return t("monitor.infoTrendRange", {
    start: sampleTime(points[0].at),
    end: sampleTime(points[points.length - 1].at),
    n: points.length
  });
});
const gridLines = Array.from({ length: 5 }, (_, i) => (H / 4) * i);

// ============ 流量 ============
const qpsPoints = computed(() => info.value?.traffic?.qps_points ?? []);
const qpsMax = computed(() =>
  Math.max(1, ...qpsPoints.value.map(p => Number(p.count)))
);
const barHeight = (count: number) =>
  Number(count) > 0
    ? `${Math.max(4, (Number(count) / qpsMax.value) * 100)}%`
    : "2%";
const slowRows = computed(() => info.value?.traffic?.slow ?? []);
const errorRows = computed(() => info.value?.traffic?.errors ?? []);
const statusType = (status: number) =>
  status >= 500
    ? "danger"
    : status >= 400
      ? "warning"
      : status >= 300
        ? "info"
        : "success";

// ============ 运营指标 ============
const redisVal = (v: number | null | undefined) =>
  info.value?.ops?.redis_counts_ok ? fmtCount(v) : "—";
const sqlVal = (v: number | null | undefined) =>
  info.value?.ops?.sql_ok ? fmtCount(v) : "—";
const redisOwnKeysText = computed(() => {
  const r = info.value?.redis;
  if (!r) return "—";
  const own = r.own_keys_capped ? `${r.own_keys}+` : fmtCount(r.own_keys);
  return `${own} / ${fmtCount(r.keys)}`;
});

// ============ 轮询 ============
let timer: ReturnType<typeof setInterval> | null = null;
const loadSlow = async () => {
  slowLoading.value = true;
  try {
    const res: any = await monitorSlowQueries(50);
    if (isOk(res)) {
      mysqlSlowRows.value = res.data || [];
    } else {
      ElMessage.error(errText(res, t("monitor.infoSlowReqLoadFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("monitor.infoSlowReqLoadFail")));
  } finally {
    slowLoading.value = false;
  }
};

onMounted(() => {
  load();
  loadSlow();
  timer = setInterval(() => load(true), 10000);
});
onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
});
</script>

<template>
  <PageLayout
    :title="t('monitor.infoPageTitle')"
    :desc="t('monitor.infoPageDesc')"
  >
    <!-- ======== 顶部状态横幅 ======== -->
    <div class="telemetry" :class="healthClass">
      <div class="status-main">
        <div class="status-lamp-wrap">
          <span class="status-lamp" />
          <div>
            <div class="status-title">{{ bannerTitle }}</div>
            <div class="status-sub">
              {{ t("monitor.infoRunning") }}
              <b class="mono">{{ uptime.main }}</b>
              {{ uptime.unit }}{{ uptime.sub ? ` (${uptime.sub})` : "" }} ·
              {{ t("monitor.infoUpdatedAt", { time: lastRefresh }) }}
            </div>
          </div>
        </div>
      </div>
      <div class="status-side">
        <div
          v-for="check in healthChecks"
          :key="check.key"
          class="dep-chip"
          :class="check.status"
        >
          <span class="dot" />
          {{ checkLabel(check.key) }}
          <b v-if="checkValue(check)" class="mono">{{ checkValue(check) }}</b>
        </div>
        <div class="refresh-box">
          <el-button :icon="Refresh" text :loading="loading" @click="load()">
            {{ t("monitor.infoRefresh") }}
          </el-button>
        </div>
      </div>
    </div>

    <!-- ======== KPI 主指标 ======== -->
    <div v-loading="loading" class="kpi-grid">
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiProcCpu") }}</div>
        <div class="kpi-value mono">
          {{ fmtPercent(info?.runtime?.process_cpu_percent) }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootProcCpu", {
              n: info?.runtime?.gomaxprocs ?? "—"
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiHostCpu") }}</div>
        <div class="kpi-value mono">
          {{ fmtPercent(info?.system?.cpu_percent) }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootHostCpu", {
              n: info?.system?.cpu_cores ?? "—",
              load: info?.system?.load1?.toFixed(2) ?? "—"
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiHostMem") }}</div>
        <div class="kpi-value mono">
          {{ fmtPercent(info?.system?.mem_used_percent) }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootHostMem", {
              used: fmtMB(info?.system?.mem_used_mb),
              total: fmtMB(info?.system?.mem_total_mb)
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiDisk") }}</div>
        <div class="kpi-value mono">
          {{ fmtPercent(primaryDisk?.used_percent) }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootDisk", {
              free: fmtMB(primaryDisk?.free_mb),
              label: primaryDisk ? diskLabel(primaryDisk.label) : "—"
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiQps") }}</div>
        <div class="kpi-value mono">
          {{ info?.traffic?.qps?.toFixed(2) ?? "—" }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootQps", {
              total: fmtCount(info?.traffic?.total_requests),
              inflight: fmtCount(info?.traffic?.in_flight)
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiErrorRate") }}</div>
        <div class="kpi-value mono">
          {{ fmtPercent(info?.traffic?.status?.error_rate_percent, 2) }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootErrorRate", {
              s2: fmtCount(info?.traffic?.status?.s2xx),
              s4: fmtCount(info?.traffic?.status?.s4xx)
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">{{ t("monitor.infoKpiDbPool") }}</div>
        <div class="kpi-value mono">
          {{ info?.db?.pool_in_use ?? "—"
          }}<i> / {{ info?.db?.pool_max ?? "—" }}</i>
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootDbPool", {
              wait: fmtCount(info?.db?.wait_count),
              open: info?.db?.pool_open ?? "—"
            })
          }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">Goroutines</div>
        <div class="kpi-value mono">
          {{ info?.runtime?.goroutines ?? "—" }}
        </div>
        <div class="kpi-foot">
          {{
            t("monitor.infoFootGoroutinesHeap", {
              heap: fmtMB(info?.runtime?.heap_mb)
            })
          }}
        </div>
      </div>
    </div>

    <!-- ======== 趋势 + 流量 ======== -->
    <div class="section-grid trend-grid">
      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ t("monitor.infoTrendTitle") }}</div>
            <div class="panel-sub">{{ trendRange }}</div>
          </div>
          <div class="legend">
            <span class="legend-item">
              <i class="swatch heap" />{{ t("monitor.infoLegendHeap") }}
            </span>
            <span class="legend-item">
              <i class="swatch gor" />Goroutines
            </span>
          </div>
        </div>
        <div class="chart-wrap">
          <div v-if="trend.length > 1" class="y-axis left">
            <span v-for="tick in heapTicks" :key="tick">{{ tick }}</span>
          </div>
          <svg
            class="chart"
            :viewBox="`0 0 ${W} ${H}`"
            preserveAspectRatio="none"
          >
            <defs>
              <linearGradient id="heapGrad" x1="0" y1="0" x2="0" y2="1">
                <stop
                  offset="0%"
                  stop-color="var(--el-color-primary)"
                  stop-opacity="0.28"
                />
                <stop
                  offset="100%"
                  stop-color="var(--el-color-primary)"
                  stop-opacity="0.02"
                />
              </linearGradient>
            </defs>
            <g v-for="gy in gridLines" :key="gy">
              <line :x1="0" :y1="gy" :x2="W" :y2="gy" class="grid-line" />
            </g>
            <path
              :d="areaPath(heapValues, heapAxisMax)"
              fill="url(#heapGrad)"
            />
            <path
              :d="linePath(heapValues, heapAxisMax)"
              fill="none"
              class="line-heap"
            />
            <path
              :d="linePath(goroutineValues, goroutineAxisMax)"
              fill="none"
              class="line-gor"
            />
          </svg>
          <div v-if="trend.length > 1" class="y-axis right">
            <span v-for="tick in goroutineTicks" :key="tick">{{ tick }}</span>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ t("monitor.infoTrafficTitle") }}</div>
            <div class="panel-sub">
              {{
                t("monitor.infoTrafficSub", {
                  s: info?.traffic?.window_seconds ?? 60
                })
              }}
            </div>
          </div>
        </div>
        <div class="qps-bars">
          <i
            v-for="point in qpsPoints"
            :key="point.second"
            :style="{ height: barHeight(point.count) }"
            :title="`${sampleTime(point.second)} · ${point.count}`"
          />
        </div>
        <div class="latency-row">
          <div class="latency-item">
            <span>P50</span>
            <b class="mono">{{ fmtMs(info?.traffic?.latency?.p50_ms) }}</b>
          </div>
          <div class="latency-item">
            <span>P95</span>
            <b class="mono">{{ fmtMs(info?.traffic?.latency?.p95_ms) }}</b>
          </div>
          <div class="latency-item">
            <span>P99</span>
            <b class="mono">{{ fmtMs(info?.traffic?.latency?.p99_ms) }}</b>
          </div>
        </div>
        <div class="status-row">
          <span class="status-chip s2">
            2xx {{ fmtCount(info?.traffic?.status?.s2xx) }}
          </span>
          <span class="status-chip s3">
            3xx {{ fmtCount(info?.traffic?.status?.s3xx) }}
          </span>
          <span class="status-chip s4">
            4xx {{ fmtCount(info?.traffic?.status?.s4xx) }}
          </span>
          <span class="status-chip s5">
            5xx {{ fmtCount(info?.traffic?.status?.s5xx) }}
          </span>
          <span class="status-chip muted">
            {{ t("monitor.infoInFlight") }}
            {{ fmtCount(info?.traffic?.in_flight) }}
          </span>
          <span class="status-chip muted">
            {{ t("monitor.infoTotalRequests") }}
            {{ fmtCount(info?.traffic?.total_requests) }}
          </span>
        </div>
      </div>
    </div>

    <!-- ======== 主机 + 运行时 ======== -->
    <div class="section-grid cols-2">
      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ t("monitor.infoSystemTitle") }}</div>
            <div class="panel-sub">{{ info?.system?.hostname ?? "—" }}</div>
          </div>
          <span class="panel-sub mono">
            {{ fmtUptimeText(info?.system?.host_uptime_seconds ?? 0) }}
          </span>
        </div>
        <div class="kv-grid">
          <div class="kv">
            <span>{{ t("monitor.infoSystemOs") }}</span>
            <b class="mono">{{ osText }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoSystemLoad") }}</span>
            <b class="mono">{{ loadText }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoSystemCpuCores") }}</span>
            <b class="mono">{{ info?.system?.cpu_cores ?? "—" }}</b>
          </div>
        </div>

        <div class="meter-block">
          <div class="meter-head">
            <span>{{ t("monitor.infoCpuUsage") }}</span>
            <b class="mono">{{ fmtPercent(info?.system?.cpu_percent) }}</b>
          </div>
          <div class="meter">
            <i
              :class="meterClass(info?.system?.cpu_percent)"
              :style="{ width: pctWidth(info?.system?.cpu_percent) }"
            />
          </div>
        </div>
        <div class="meter-block">
          <div class="meter-head">
            <span>{{ t("monitor.infoMemUsage") }}</span>
            <b class="mono">
              {{ fmtMB(info?.system?.mem_used_mb) }} /
              {{ fmtMB(info?.system?.mem_total_mb) }}
            </b>
          </div>
          <div class="meter">
            <i
              :class="meterClass(info?.system?.mem_used_percent)"
              :style="{ width: pctWidth(info?.system?.mem_used_percent) }"
            />
          </div>
        </div>
        <div class="meter-block">
          <div class="meter-head">
            <span>{{ t("monitor.infoSwapUsage") }}</span>
            <b class="mono">
              {{ fmtMB(info?.system?.swap_used_mb) }} /
              {{ fmtMB(info?.system?.swap_total_mb) }}
            </b>
          </div>
          <div class="meter">
            <i
              :class="meterClass(info?.system?.swap_used_percent)"
              :style="{ width: pctWidth(info?.system?.swap_used_percent) }"
            />
          </div>
        </div>

        <div class="sub-title">{{ t("monitor.infoDiskTitle") }}</div>
        <div v-if="info?.system?.disks?.length" class="disk-list">
          <div
            v-for="disk in info.system.disks"
            :key="disk.label"
            class="disk-item"
          >
            <div class="disk-head">
              <span class="truncate">{{ diskLabel(disk.label) }}</span>
              <b class="mono">
                {{ fmtPercent(disk.used_percent) }} ·
                {{ t("monitor.infoDiskFree") }} {{ fmtMB(disk.free_mb) }}
              </b>
            </div>
            <div class="meter">
              <i
                :class="meterClass(disk.used_percent)"
                :style="{ width: pctWidth(disk.used_percent) }"
              />
            </div>
          </div>
        </div>
        <div v-else class="empty">{{ t("monitor.infoNoData") }}</div>

        <template v-if="info?.system?.container?.detected">
          <div class="sub-title">{{ t("monitor.infoContainerTitle") }}</div>
          <div class="kv-grid">
            <div class="kv">
              <span>{{ t("monitor.infoContainerCpu") }}</span>
              <b class="mono">
                {{ info.system.container.cpu_limit_cores || "—" }}
              </b>
            </div>
            <div class="kv">
              <span>{{ t("monitor.infoContainerMem") }}</span>
              <b class="mono">
                {{ fmtMB(info.system.container.memory_limit_mb) }}
              </b>
            </div>
            <div class="kv">
              <span>{{ t("monitor.infoContainerUsed") }}</span>
              <b class="mono">
                {{ fmtMB(info.system.container.memory_used_mb) }}
              </b>
            </div>
          </div>
        </template>
      </div>

      <div class="panel">
        <div class="panel-head">
          <div class="panel-title">{{ t("monitor.infoRuntimeTitle") }}</div>
          <span class="panel-sub mono">
            {{ info?.runtime?.go_version ?? "—" }}
          </span>
        </div>
        <div class="kv-grid">
          <div class="kv">
            <span>GOMAXPROCS</span>
            <b class="mono">{{ info?.runtime?.gomaxprocs ?? "—" }}</b>
          </div>
          <div class="kv">
            <span>GOMEMLIMIT</span>
            <b class="mono">
              {{
                info?.runtime?.gomemlimit_set
                  ? fmtMB(info?.runtime?.gomemlimit_mb)
                  : t("monitor.infoRuntimeGomemlimitUnset")
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeGcPercent") }}</span>
            <b class="mono">{{ info?.runtime?.gc_percent ?? "—" }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeHeapSys") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.heap_sys_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeHeapIdle") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.heap_idle_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeHeapReleased") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.heap_released_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeStack") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.stack_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeSys") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.sys_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeRSS") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.rss_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeNextGC") }}</span>
            <b class="mono">{{ fmtMB(info?.runtime?.next_gc_mb) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeAllocRate") }}</span>
            <b class="mono"> {{ fmtMB(info?.runtime?.alloc_rate_mb_s) }}/s </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeGcCpu") }}</span>
            <b class="mono">
              {{ fmtPercent(info?.runtime?.gc_cpu_percent, 2) }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeGcCount") }}</span>
            <b class="mono">{{ info?.runtime?.gc_num ?? "—" }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeGcPause") }}</span>
            <b class="mono">{{ fmtMs(info?.runtime?.gc_pause_ms) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeSchedP99") }}</span>
            <b class="mono">{{ fmtMs(info?.runtime?.sched_latency_p99_ms) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRuntimeProcCpu") }}</span>
            <b class="mono">
              {{ fmtPercent(info?.runtime?.process_cpu_percent) }}
            </b>
          </div>
        </div>
      </div>
    </div>

    <!-- ======== MySQL + Redis ======== -->
    <div class="section-grid cols-2">
      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">MySQL</div>
            <div class="panel-sub mono">
              {{ info?.mysql?.version || "—" }}
            </div>
          </div>
          <span
            class="dep-chip"
            :class="info?.mysql?.status === 'ok' ? 'ok' : 'bad'"
          >
            <span class="dot" />{{ statusText(info?.mysql?.status ?? "error") }}
          </span>
        </div>
        <div class="kv-grid">
          <div class="kv">
            <span>{{ t("monitor.infoMysqlUptime") }}</span>
            <b class="mono">
              {{ fmtUptimeText(info?.mysql?.uptime_seconds ?? 0) }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoMysqlThreads") }}</span>
            <b class="mono">
              {{ info?.mysql?.threads_connected ?? "—" }} /
              {{ info?.mysql?.threads_running ?? "—" }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoMysqlQps") }}</span>
            <b class="mono">
              {{
                info?.mysql?.ready
                  ? info?.mysql?.qps?.toFixed(2)
                  : t("monitor.infoMysqlFirstSample")
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoMysqlSlow") }}</span>
            <b class="mono">
              {{
                info?.mysql?.ready
                  ? info?.mysql?.slow_queries_per_min?.toFixed(2)
                  : "—"
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoMysqlHit") }}</span>
            <b class="mono">
              {{
                info?.mysql?.ready
                  ? fmtPercent(info?.mysql?.buffer_pool_hit_percent, 2)
                  : "—"
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoMysqlLockWaits") }}</span>
            <b class="mono">
              {{
                info?.mysql?.ready
                  ? info?.mysql?.lock_waits_per_min?.toFixed(2)
                  : "—"
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoMysqlAborted") }}</span>
            <b class="mono">{{ fmtCount(info?.mysql?.aborted_connects) }}</b>
          </div>
        </div>

        <div class="sub-title">{{ t("monitor.infoPoolTitle") }}</div>
        <div class="pool-bar">
          <div
            class="pool-seg use"
            :style="{
              width: info?.db?.pool_max
                ? (info.db.pool_in_use / info.db.pool_max) * 100 + '%'
                : '0%'
            }"
          />
          <div
            class="pool-seg idle"
            :style="{
              width: info?.db?.pool_max
                ? (info.db.pool_idle / info.db.pool_max) * 100 + '%'
                : '0%'
            }"
          />
        </div>
        <div class="pool-legend">
          <span>
            <i class="swatch use" />{{ t("monitor.infoPoolInUse") }}
            {{ info?.db?.pool_in_use ?? 0 }}
          </span>
          <span>
            <i class="swatch idle" />{{ t("monitor.infoPoolIdle") }}
            {{ info?.db?.pool_idle ?? 0 }}
          </span>
          <span class="mono">MAX {{ info?.db?.pool_max ?? "—" }}</span>
        </div>
        <div class="kv-grid pool-kv">
          <div class="kv">
            <span>{{ t("monitor.infoPoolWait") }}</span>
            <b class="mono">{{ fmtCount(info?.db?.wait_count) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoPoolWaitDuration") }}</span>
            <b class="mono">{{ fmtMs(info?.db?.wait_duration_ms) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoPoolMaxIdleClosed") }}</span>
            <b class="mono">{{ fmtCount(info?.db?.max_idle_closed) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoPoolLifetimeClosed") }}</span>
            <b class="mono">{{ fmtCount(info?.db?.max_lifetime_closed) }}</b>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">Redis</div>
            <div class="panel-sub mono">
              {{ info?.redis?.version || "—" }} · {{ info?.redis?.role || "—" }}
            </div>
          </div>
          <span
            class="dep-chip"
            :class="info?.redis?.status === 'ok' ? 'ok' : 'bad'"
          >
            <span class="dot" />{{ statusText(info?.redis?.status ?? "error") }}
          </span>
        </div>
        <div class="kv-grid">
          <div class="kv">
            <span>{{ t("monitor.infoRedisUptime") }}</span>
            <b class="mono">
              {{ fmtUptimeText(info?.redis?.uptime_seconds ?? 0) }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisClients") }}</span>
            <b class="mono">
              {{ fmtCount(info?.redis?.connected_clients) }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisBlocked") }}</span>
            <b class="mono">{{ fmtCount(info?.redis?.blocked_clients) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisOps") }}</span>
            <b class="mono">
              {{ info?.redis?.ops_per_sec?.toFixed(2) ?? "—" }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisHit") }}</span>
            <b class="mono">
              {{ fmtPercent(info?.redis?.hit_rate_percent, 2) }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisEvicted") }}</span>
            <b class="mono">
              {{ fmtCount(info?.redis?.evicted_keys) }} /
              {{ fmtCount(info?.redis?.expired_keys) }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisOwnKeys") }}</span>
            <b class="mono">{{ redisOwnKeysText }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoRedisRSS") }}</span>
            <b class="mono">{{ fmtMB(info?.redis?.used_memory_rss_mb) }}</b>
          </div>
        </div>
        <div class="meter-block">
          <div class="meter-head">
            <span>{{ t("monitor.infoRedisMemory") }}</span>
            <b class="mono">
              {{
                info?.redis?.max_memory_mb
                  ? `${fmtMB(info?.redis?.used_memory_mb)} / ${fmtMB(
                      info?.redis?.max_memory_mb
                    )}`
                  : fmtMB(info?.redis?.used_memory_mb)
              }}
            </b>
          </div>
          <div class="meter">
            <i
              :class="meterClass(info?.redis?.memory_used_percent)"
              :style="{
                width: info?.redis?.max_memory_mb
                  ? fmtPercent(info?.redis?.memory_used_percent)
                  : '0%'
              }"
            />
          </div>
        </div>
      </div>
    </div>

    <!-- ======== 慢请求 / 最近 5xx ======== -->
    <div class="panel section-panel">
      <div class="panel-head">
        <div>
          <div class="panel-title">{{ t("monitor.infoSamplesTitle") }}</div>
          <div class="panel-sub">{{ t("monitor.infoSamplesSub") }}</div>
        </div>
      </div>
      <div class="table-grid">
        <div>
          <div class="sub-title">{{ t("monitor.infoSlowTitle") }}</div>
          <table v-if="slowRows.length" class="data-table">
            <thead>
              <tr>
                <th>{{ t("monitor.infoTableTime") }}</th>
                <th>{{ t("monitor.infoTableMethod") }}</th>
                <th>{{ t("monitor.infoTablePath") }}</th>
                <th>{{ t("monitor.infoTableStatus") }}</th>
                <th class="right">{{ t("monitor.infoTableDuration") }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(row, idx) in slowRows"
                :key="`${row.time}-${row.path}-${idx}`"
              >
                <td class="mono">{{ sampleTime(row.time) }}</td>
                <td class="mono">{{ row.method }}</td>
                <td class="mono truncate" :title="row.path">
                  {{ row.path }}
                </td>
                <td>
                  <span class="status-pill" :class="statusType(row.status)">
                    {{ row.status }}
                  </span>
                </td>
                <td class="mono right">{{ fmtMs(row.duration_ms) }}</td>
              </tr>
            </tbody>
          </table>
          <div v-else class="empty">{{ t("monitor.infoNoSamples") }}</div>
        </div>
        <div>
          <div class="sub-title">{{ t("monitor.infoErrorTitle") }}</div>
          <table v-if="errorRows.length" class="data-table">
            <thead>
              <tr>
                <th>{{ t("monitor.infoTableTime") }}</th>
                <th>{{ t("monitor.infoTableMethod") }}</th>
                <th>{{ t("monitor.infoTablePath") }}</th>
                <th>{{ t("monitor.infoTableStatus") }}</th>
                <th class="right">{{ t("monitor.infoTableDuration") }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(row, idx) in errorRows"
                :key="`${row.time}-${row.path}-${idx}`"
              >
                <td class="mono">{{ sampleTime(row.time) }}</td>
                <td class="mono">{{ row.method }}</td>
                <td class="mono truncate" :title="row.path">
                  {{ row.path }}
                </td>
                <td>
                  <span class="status-pill" :class="statusType(row.status)">
                    {{ row.status }}
                  </span>
                </td>
                <td class="mono right">{{ fmtMs(row.duration_ms) }}</td>
              </tr>
            </tbody>
          </table>
          <div v-else class="empty">{{ t("monitor.infoNoSamples") }}</div>
        </div>
      </div>
    </div>

    <!-- ======== 运营 + 部署 ======== -->
    <div class="section-grid cols-2">
      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ t("monitor.infoOpsTitle") }}</div>
            <div class="panel-sub">{{ t("monitor.infoOpsSub") }}</div>
          </div>
        </div>
        <div class="ops-group">
          <div class="sub-title">Redis</div>
          <div class="ops-grid">
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsOnline") }}</span>
              <b class="mono">{{ redisVal(info?.ops?.admin_online) }}</b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsLocked") }}</span>
              <b class="mono">{{ redisVal(info?.ops?.locked_accounts) }}</b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsRiskIpFail") }}</span>
              <b class="mono">{{ redisVal(info?.ops?.risk_ip_fail) }}</b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsRiskIpUser") }}</span>
              <b class="mono">{{ redisVal(info?.ops?.risk_ip_user) }}</b>
            </div>
          </div>
          <div v-if="info?.ops?.capped" class="ops-note">
            {{ t("monitor.infoOpsCapped") }}
          </div>
        </div>
        <div class="ops-group">
          <div class="sub-title">{{ t("monitor.infoOpsCron") }}</div>
          <div class="ops-grid">
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsCronEnabled") }}</span>
              <b class="mono">{{ sqlVal(info?.ops?.cron_enabled) }}</b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsCronFailedLast") }}</span>
              <b class="mono">{{ sqlVal(info?.ops?.cron_failed_last_run) }}</b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsCronFailures24h") }}</span>
              <b class="mono">{{ sqlVal(info?.ops?.cron_failures_24h) }}</b>
            </div>
          </div>
        </div>
        <div class="ops-group">
          <div class="sub-title">{{ t("monitor.infoOpsAudit") }}</div>
          <div class="ops-grid">
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsAuditTotal24h") }}</span>
              <b class="mono">{{ sqlVal(info?.ops?.audit_total_24h) }}</b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsAuditFailed24h") }}</span>
              <b class="mono">{{ sqlVal(info?.ops?.audit_failed_24h) }}</b>
            </div>
          </div>
        </div>
        <div class="ops-group">
          <div class="sub-title">{{ t("monitor.infoOpsAttachment") }}</div>
          <div class="ops-grid">
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsAttachTotal") }}</span>
              <b class="mono">
                {{ sqlVal(info?.ops?.attachments_total) }} /
                {{
                  fmtMB((info?.ops?.attachment_bytes_total ?? 0) / 1024 / 1024)
                }}
              </b>
            </div>
            <div class="ops-item">
              <span>{{ t("monitor.infoOpsAttachToday") }}</span>
              <b class="mono">
                {{ sqlVal(info?.ops?.attachments_today) }} /
                {{
                  fmtMB((info?.ops?.attachment_bytes_today ?? 0) / 1024 / 1024)
                }}
              </b>
            </div>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ t("monitor.infoAppTitle") }}</div>
            <div class="panel-sub mono">
              {{ info?.app?.name || "—" }} · {{ info?.app?.version || "—" }}
            </div>
          </div>
          <span v-if="info?.app?.modified" class="dirty-tag">
            {{ t("monitor.infoAppDirty") }}
          </span>
        </div>
        <div class="kv-list">
          <div class="kv">
            <span>{{ t("monitor.infoAppCommit") }}</span>
            <b class="mono">{{ info?.app?.commit || "—" }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppCommitTime") }}</span>
            <b class="mono">{{ fmtCommitTime(info?.app?.commit_time) }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppRoles") }}</span>
            <b class="mono">{{ info?.app?.roles || "—" }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppMode") }}</span>
            <b class="mono">{{ info?.app?.mode || "—" }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppListen") }}</span>
            <b class="mono">{{ info?.app?.listen_addr || "—" }}</b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppDemo") }}</span>
            <b class="mono">
              {{
                info?.app?.demo_mode
                  ? t("monitor.infoAppEnabled")
                  : t("monitor.infoAppDisabled")
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppApiDocs") }}</span>
            <b class="mono">
              {{
                info?.app?.api_docs
                  ? t("monitor.infoAppEnabled")
                  : t("monitor.infoAppDisabled")
              }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppDb") }}</span>
            <b class="mono">
              {{ info?.app?.db_addr || "—" }} /
              {{ info?.app?.db_name || "—" }}
            </b>
          </div>
          <div class="kv">
            <span>{{ t("monitor.infoAppRedis") }}</span>
            <b class="mono">
              {{ info?.app?.redis_addr || "—" }} / db
              {{ info?.app?.redis_db ?? "—" }}
              <template v-if="info?.app?.redis_key_prefix">
                · {{ info.app.redis_key_prefix }}
              </template>
            </b>
          </div>
        </div>
      </div>
    </div>

    <!-- ======== MySQL 当前慢查询 ======== -->
    <div class="panel slow-panel">
      <div class="panel-head">
        <div>
          <div class="panel-title">{{ t("monitor.infoMySQLSlowTitle") }}</div>
          <div class="panel-sub">{{ t("monitor.infoMySQLSlowSub") }}</div>
        </div>
        <el-button :icon="Refresh" :loading="slowLoading" @click="loadSlow">
          {{ t("monitor.infoMySQLSlowRefresh") }}
        </el-button>
      </div>
      <table v-if="mysqlSlowRows.length" class="data-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>{{ t("monitor.infoMySQLSlowUser") }}</th>
            <th>{{ t("monitor.infoMySQLSlowHost") }}</th>
            <th>{{ t("monitor.infoMySQLSlowDB") }}</th>
            <th>{{ t("monitor.infoMySQLSlowCommand") }}</th>
            <th class="right">{{ t("monitor.infoMySQLSlowTime") }}</th>
            <th>{{ t("monitor.infoMySQLSlowState") }}</th>
            <th>{{ t("monitor.infoMySQLSlowInfo") }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in mysqlSlowRows" :key="row.id">
            <td class="mono">{{ row.id }}</td>
            <td class="mono">{{ row.user }}</td>
            <td class="mono truncate" :title="row.host">{{ row.host }}</td>
            <td class="mono">{{ row.db || "—" }}</td>
            <td class="mono">{{ row.command }}</td>
            <td class="mono right">{{ row.time }}s</td>
            <td class="mono truncate" :title="row.state">
              {{ row.state || "—" }}
            </td>
            <td class="mono truncate slow-sql" :title="row.info">
              {{ row.info || "—" }}
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">{{ t("monitor.infoMySQLSlowEmpty") }}</div>
    </div>
  </PageLayout>
</template>

<style scoped>
/* ===== 遥测面板骨架 ===== */
.telemetry {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  align-items: center;
  justify-content: space-between;
  padding: 18px 22px;
  margin-bottom: 14px;
  background:
    linear-gradient(var(--el-bg-color), var(--el-bg-color)) padding-box,
    repeating-linear-gradient(
        90deg,
        transparent 0,
        transparent 79px,
        var(--el-border-color-extra-light) 79px,
        var(--el-border-color-extra-light) 80px
      )
      border-box;
  border: 1px solid var(--el-border-color-lighter);
  border-left: 4px solid var(--el-color-success);
  border-radius: var(--axon-radius-md, 12px);
  transition: border-color 0.3s;
}

.telemetry.is-warn {
  border-left-color: var(--el-color-warning);
}

.telemetry.is-down {
  border-left-color: var(--el-color-danger);
}

.status-lamp-wrap {
  display: flex;
  gap: 16px;
  align-items: center;
}

.status-lamp {
  flex-shrink: 0;
  width: 14px;
  height: 14px;
  background: var(--el-color-success);
  border-radius: 50%;
  box-shadow: 0 0 0 0 var(--el-color-success-light-5);
  animation: pulse 2.2s infinite;
}

.is-warn .status-lamp {
  background: var(--el-color-warning);
  box-shadow: 0 0 0 0 var(--el-color-warning-light-5);
}

.is-down .status-lamp {
  background: var(--el-color-danger);
  box-shadow: 0 0 0 0 var(--el-color-danger-light-5);
}

@keyframes pulse {
  0% {
    box-shadow: 0 0 0 0 var(--pulse-rgba, rgb(103 194 58 / 45%));
  }

  70% {
    box-shadow: 0 0 0 11px transparent;
  }

  100% {
    box-shadow: 0 0 0 0 transparent;
  }
}

.status-title {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 0.06em;
}

.status-sub {
  margin-top: 3px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.status-side {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.dep-chip {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  padding: 5px 11px;
  font-size: 12px;
  font-weight: 600;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-full, 999px);
}

.dep-chip .dot {
  width: 7px;
  height: 7px;
  background: var(--el-color-success);
  border-radius: 50%;
}

.dep-chip.ok {
  color: var(--el-color-success);
}

.dep-chip.warn {
  color: var(--el-color-warning);
}

.dep-chip.warn .dot {
  background: var(--el-color-warning);
}

.dep-chip.bad,
.dep-chip.error {
  color: var(--el-color-danger);
}

.dep-chip.bad .dot,
.dep-chip.error .dot {
  background: var(--el-color-danger);
}

.refresh-box {
  display: flex;
  gap: 4px;
  align-items: center;
}

/* ===== KPI ===== */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 14px;
  min-height: 96px;
  margin-bottom: 14px;
}

.kpi-card {
  position: relative;
  padding: 16px 18px 13px;
  overflow: hidden;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-md, 12px);
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease;
}

.kpi-card::before {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  height: 2px;
  content: "";
  background: linear-gradient(
    90deg,
    var(--el-color-primary),
    var(--el-color-primary-light-5),
    transparent
  );
  opacity: 0.75;
}

.kpi-card:hover {
  box-shadow: 0 6px 18px -8px var(--el-box-shadow-lighter, rgb(0 0 0 / 12%));
  transform: translateY(-2px);
}

.kpi-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.kpi-value {
  font-size: 26px;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -0.01em;
}

.kpi-value i {
  margin-left: 2px;
  font-size: 13px;
  font-style: normal;
  font-weight: 500;
  color: var(--el-text-color-secondary);
}

.kpi-foot {
  margin-top: 5px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

/* ===== 分组面板 ===== */
.section-grid {
  display: grid;
  gap: 14px;
  margin-bottom: 14px;
}

.trend-grid {
  grid-template-columns: minmax(0, 1.7fr) minmax(320px, 1fr);
}

.cols-2 {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.section-panel {
  margin-bottom: 14px;
}

.panel {
  padding: 16px 18px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-md, 12px);
}

.panel-head {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 12px;
}

.panel-title {
  font-weight: 600;
}

.panel-sub {
  margin-top: 2px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.sub-title {
  margin: 14px 0 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
  letter-spacing: 0.04em;
}

.legend {
  display: flex;
  gap: 14px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.legend-item {
  display: inline-flex;
  gap: 5px;
  align-items: center;
}

.swatch {
  display: inline-block;
  width: 10px;
  height: 3px;
  border-radius: 2px;
}

.swatch.heap {
  background: var(--el-color-primary);
}

.swatch.gor {
  background: var(--el-color-success);
}

.swatch.use {
  background: var(--el-color-primary);
}

.swatch.idle {
  background: var(--el-border-color);
}

.chart-wrap {
  position: relative;
  display: flex;
  gap: 8px;
  width: 100%;
}

.chart {
  display: block;
  flex: 1;
  min-width: 0;
  height: 190px;
  overflow: visible;
}

/* 趋势图左右刻度:左=堆(MB),右=goroutines(个);高度与 .chart 一致,三条刻度对齐 0/50%/100% */
.y-axis {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  height: 190px;
  font-size: 11px;
  line-height: 1;
  color: var(--el-text-color-placeholder);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  pointer-events: none;
}

.y-axis.left {
  align-items: flex-end;
  min-width: 44px;
}

.y-axis.right {
  align-items: flex-start;
  min-width: 24px;
}

.grid-line {
  stroke: var(--el-border-color-extra-light);
  stroke-width: 1;
  stroke-dasharray: 2 4;
}

.line-heap {
  stroke: var(--el-color-primary);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
  vector-effect: non-scaling-stroke;
}

.line-gor {
  opacity: 0.85;
  stroke: var(--el-color-success);
  stroke-width: 1.6;
  stroke-linecap: round;
  stroke-linejoin: round;
  vector-effect: non-scaling-stroke;
}

.kv-list {
  display: flex;
  flex-direction: column;
}

.kv-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px 18px;
}

.kv {
  display: flex;
  gap: 12px;
  align-items: baseline;
  justify-content: space-between;
  font-size: 13px;
}

.kv span {
  flex-shrink: 0;
  color: var(--el-text-color-secondary);
}

.kv b {
  font-weight: 600;
  text-align: right;
  word-break: break-all;
}

.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.meter-block {
  margin-top: 12px;
}

.meter-head {
  display: flex;
  gap: 12px;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 5px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.meter-head b {
  color: var(--el-text-color-primary);
}

.meter {
  height: 8px;
  overflow: hidden;
  background: var(--el-fill-color);
  border-radius: var(--axon-radius-xs, 6px);
}

.meter i {
  display: block;
  height: 100%;
  background: var(--el-color-primary);
  border-radius: var(--axon-radius-xs, 6px);
  transition: width 0.4s ease;
}

.meter i.warn {
  background: var(--el-color-warning);
}

.meter i.danger {
  background: var(--el-color-danger);
}

.disk-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.disk-head {
  display: flex;
  gap: 12px;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 5px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.disk-head .truncate {
  max-width: 60%;
}

/* ===== 流量 ===== */
.qps-bars {
  display: flex;
  gap: 2px;
  align-items: flex-end;
  height: 82px;
  padding: 4px 2px;
  margin-bottom: 10px;
  background: var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

.qps-bars i {
  flex: 1;
  min-width: 0;
  background: var(--el-color-primary);
  border-radius: 2px 2px 0 0;
  opacity: 0.75;
  transition: height 0.3s ease;
}

.qps-bars i:hover {
  opacity: 1;
}

.latency-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-bottom: 10px;
}

.latency-item {
  padding: 8px 10px;
  background: var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

.latency-item span {
  display: block;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.latency-item b {
  font-size: 15px;
}

.status-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.status-chip {
  padding: 3px 8px;
  font-size: 11px;
  background: var(--el-fill-color-light);
  border-radius: var(--axon-radius-full, 999px);
}

.status-chip.s2 {
  color: var(--el-color-success);
}

.status-chip.s3 {
  color: var(--el-color-info);
}

.status-chip.s4 {
  color: var(--el-color-warning);
}

.status-chip.s5 {
  color: var(--el-color-danger);
}

.status-chip.muted {
  color: var(--el-text-color-secondary);
}

/* ===== 表格 ===== */
.table-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.data-table {
  width: 100%;
  font-size: 12px;
  table-layout: fixed;
  border-collapse: collapse;
}

.data-table th,
.data-table td {
  padding: 6px 8px;
  text-align: left;
  border-bottom: 1px solid var(--el-border-color-extra-light);
}

.data-table th {
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.data-table th.right,
.data-table td.right {
  text-align: right;
}

.data-table td.truncate {
  max-width: 0;
}

.status-pill {
  display: inline-block;
  padding: 1px 6px;
  font-size: 11px;
  font-weight: 600;
  border-radius: var(--axon-radius-full, 999px);
}

.status-pill.success {
  color: var(--el-color-success);
  background: var(--el-color-success-light-9);
}

.status-pill.info {
  color: var(--el-color-info);
  background: var(--el-color-info-light-9);
}

.status-pill.warning {
  color: var(--el-color-warning);
  background: var(--el-color-warning-light-9);
}

.status-pill.danger {
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
}

.empty {
  padding: 12px 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

/* ===== 运营 ===== */
.ops-group + .ops-group {
  margin-top: 4px;
}

.ops-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px 18px;
}

.ops-item {
  display: flex;
  gap: 12px;
  align-items: baseline;
  justify-content: space-between;
  font-size: 13px;
}

.ops-item span {
  color: var(--el-text-color-secondary);
}

.ops-item b {
  font-weight: 600;
}

.ops-note {
  margin-top: 6px;
  font-size: 11px;
  color: var(--el-color-warning);
}

.dirty-tag {
  padding: 3px 9px;
  font-size: 11px;
  font-weight: 600;
  color: var(--el-color-warning);
  background: var(--el-color-warning-light-9);
  border-radius: var(--axon-radius-full, 999px);
}

.pool-bar {
  display: flex;
  height: 8px;
  margin-top: 4px;
  overflow: hidden;
  background: var(--el-fill-color);
  border-radius: var(--axon-radius-xs, 6px);
}

.pool-seg.use {
  background: var(--el-color-primary);
}

.pool-seg.idle {
  background: var(--el-border-color);
}

.pool-legend {
  display: flex;
  gap: 10px;
  justify-content: space-between;
  margin-top: 7px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.pool-legend span {
  display: inline-flex;
  gap: 4px;
  align-items: center;
}

.pool-kv {
  margin-top: 12px;
}

.slow-panel {
  margin-top: 16px;
}

.slow-sql {
  max-width: 420px;
  white-space: nowrap;
}

.mono {
  font-family:
    ui-monospace, "SF Mono", "Cascadia Mono", Menlo, Consolas, monospace;
  font-variant-numeric: tabular-nums;
}

@media (width <= 1100px) {
  .trend-grid,
  .cols-2,
  .table-grid {
    grid-template-columns: 1fr;
  }

  .kv-grid,
  .ops-grid {
    grid-template-columns: 1fr;
  }
}
</style>
