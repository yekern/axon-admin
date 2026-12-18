<script setup lang="ts">
/**
 * 视觉令牌回归页 —— 设计 QA(本地路由,无菜单、不进侧边栏)
 *
 * 为什么存在:P0 把颜色/字阶/圆角/阴影/间距收敛成 `--axon-*` 令牌,页面只消费
 * 令牌。本页一次性展示令牌与全局组件,切换偏好设置里的圆角/主题包/暗色后逐项
 * 核对,避免「改了 token、某页没跟上」。
 *
 * 用法:偏好设置里切换亮/暗、圆角 0/8/16、字号/动效;或直接看本页亮暗两套截图。
 */
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { ElNotification } from "element-plus";
import echarts from "@/plugins/echarts";
import { message } from "@/utils/message";

defineOptions({ name: "VisualLabPage" });

const { t, locale } = useI18n();

const sampleText = ref("axon-preview.png");
const sampleModule = ref("attachment");
const sampleSwitch = ref(true);
const sampleCheck = ref(true);
const dialogVisible = ref(false);
const drawerVisible = ref(false);

const typeRows = [
  { token: "--axon-text-display", label: "Display", weight: 600 },
  { token: "--axon-text-page", label: "Page title", weight: 600 },
  { token: "--axon-text-section", label: "Section", weight: 600 },
  { token: "--axon-text-body", label: "Body", weight: 400 },
  { token: "--axon-text-caption", label: "Caption", weight: 400 }
];

const radiusTiles = [
  { token: "--axon-radius-xs", label: "xs" },
  { token: "--axon-radius-sm", label: "sm" },
  { token: "--axon-radius-md", label: "md" },
  { token: "--axon-radius-lg", label: "lg" },
  { token: "--axon-radius-full", label: "full" }
];

const tokenValues = ref<Record<string, string>>({});

function readTokenValues() {
  const styles = getComputedStyle(document.documentElement);
  tokenValues.value = Object.fromEntries(
    radiusTiles.map(item => [
      item.token,
      styles.getPropertyValue(item.token).trim() || "—"
    ])
  );
}

const brandColors = [
  { token: "--axon-primary", label: "primary" },
  { token: "--axon-success", label: "success" },
  { token: "--axon-warning", label: "warning" },
  { token: "--axon-danger", label: "danger" },
  { token: "--axon-info", label: "info" }
];

const neutralColors = [
  { token: "--axon-canvas", label: "canvas" },
  { token: "--axon-surface", label: "surface" },
  { token: "--axon-surface-muted", label: "surface-muted" },
  { token: "--axon-border", label: "border" },
  { token: "--axon-border-strong", label: "border-strong" },
  { token: "--axon-text", label: "text" },
  { token: "--axon-text-secondary", label: "text-secondary" },
  { token: "--axon-text-tertiary", label: "text-tertiary" }
];

const chartColors = ["--c1", "--c2", "--c3", "--c4", "--c5", "--c6"].map(
  token => ({ token, label: token.replace("--", "") })
);

const tableRows = [
  { name: "axon-preview.png", status: "Y" },
  { name: "release-notes.pdf", status: "N" }
];

const chartEl = ref<HTMLElement>();
let chart: ReturnType<typeof echarts.init> | null = null;
let observer: MutationObserver | null = null;
let chartResizeObserver: ResizeObserver | null = null;
let frame = 0;

const cssVar = (name: string, fallback: string) => {
  const value =
    getComputedStyle(document.documentElement).getPropertyValue(name).trim() ||
    fallback;
  return value.startsWith("var(") ? fallback : value;
};

const withAlpha = (color: string, alpha: string) => {
  const hex =
    color.length === 4
      ? `#${color
          .slice(1)
          .split("")
          .map(c => c + c)
          .join("")}`
      : color;
  return /^#[0-9a-f]{6}$/i.test(hex) ? `${hex}${alpha}` : color;
};

function renderChart() {
  if (!chartEl.value) return;
  if (!chart) chart = echarts.init(chartEl.value);

  const primary = cssVar("--el-color-primary", "#409eff");
  const c2 = cssVar("--c2", "#06b6d4");
  const border = cssVar("--axon-border", "#e4e8ee");
  const text = cssVar("--axon-text-tertiary", "#98a2b3");
  const surface = cssVar("--axon-surface-raised", "#ffffff");
  const foreground = cssVar("--axon-text", "#101828");

  chart.setOption(
    {
      animationDuration: 240,
      grid: { left: 8, right: 12, top: 24, bottom: 8, containLabel: true },
      tooltip: {
        trigger: "axis",
        backgroundColor: surface,
        borderColor: border,
        borderWidth: 1,
        padding: [8, 12],
        textStyle: { color: foreground, fontSize: 12 },
        extraCssText: "border-radius:var(--axon-radius-sm, 8px);box-shadow:none"
      },
      legend: { show: false },
      xAxis: {
        type: "category",
        boundaryGap: false,
        data: ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"],
        axisLine: { show: false },
        axisTick: { show: false },
        axisLabel: { color: text, fontSize: 11 }
      },
      yAxis: {
        type: "value",
        splitLine: { lineStyle: { color: border, type: "dashed" } },
        axisLabel: { color: text, fontSize: 11 }
      },
      series: [
        {
          name: t("lab.visualChartUsers"),
          type: "line",
          smooth: true,
          showSymbol: false,
          data: [12, 18, 15, 24, 28, 26, 34],
          lineStyle: { width: 2, color: primary },
          itemStyle: { color: primary },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: withAlpha(primary, "33") },
              { offset: 1, color: withAlpha(primary, "00") }
            ])
          }
        },
        {
          name: t("lab.visualChartOps"),
          type: "line",
          smooth: true,
          showSymbol: false,
          data: [8, 11, 9, 16, 14, 19, 22],
          lineStyle: { width: 2, color: c2 },
          itemStyle: { color: c2 }
        }
      ]
    },
    true
  );
  chart.resize();
}

const showMessage = () =>
  message(t("lab.visualMessageOk"), { type: "success" });
const showNotify = () =>
  ElNotification({
    title: t("lab.visualNotifyTitle"),
    message: t("lab.visualNotifyBody"),
    type: "info"
  });

const resizeChart = () => chart?.resize();

onMounted(async () => {
  await nextTick();
  readTokenValues();
  renderChart();
  observer = new MutationObserver(() => {
    readTokenValues();
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(renderChart);
  });
  observer.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ["class", "data-theme", "data-theme-pack", "style"]
  });
  window.addEventListener("resize", resizeChart);
  if (chartEl.value) {
    chartResizeObserver = new ResizeObserver(resizeChart);
    chartResizeObserver.observe(chartEl.value);
  }
});

watch(locale, () => renderChart());

onBeforeUnmount(() => {
  cancelAnimationFrame(frame);
  observer?.disconnect();
  window.removeEventListener("resize", resizeChart);
  chartResizeObserver?.disconnect();
  chartResizeObserver = null;
  chart?.dispose();
  chart = null;
});
</script>

<template>
  <PageLayout :title="t('lab.visualTitle')" :desc="t('lab.visualHint')">
    <div class="visual-lab">
      <section class="lab-block">
        <h3>{{ t("lab.visualColor") }}</h3>
        <h4>{{ t("lab.visualColorBrand") }}</h4>
        <div class="swatches">
          <div v-for="item in brandColors" :key="item.token" class="swatch">
            <span class="chip" :style="{ background: `var(${item.token})` }" />
            <code>{{ item.label }}</code>
          </div>
        </div>

        <h4>{{ t("lab.visualColorNeutral") }}</h4>
        <div class="swatches">
          <div v-for="item in neutralColors" :key="item.token" class="swatch">
            <span class="chip" :style="{ background: `var(${item.token})` }" />
            <code>{{ item.label }}</code>
          </div>
        </div>

        <h4>{{ t("lab.visualColorChart") }}</h4>
        <div class="swatches">
          <div v-for="item in chartColors" :key="item.token" class="swatch">
            <span class="chip" :style="{ background: `var(${item.token})` }" />
            <code>{{ item.label }}</code>
          </div>
        </div>
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualType") }}</h3>
        <div class="type-list">
          <div
            v-for="row in typeRows"
            :key="row.token"
            class="type-row"
            :style="{ fontSize: `var(${row.token})` }"
          >
            <span class="type-name">{{ row.label }}</span>
            <span class="type-sample" :style="{ fontWeight: row.weight }">
              Aa 123
            </span>
            <code>{{ row.token }}</code>
          </div>
        </div>
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualShape") }}</h3>
        <h4>{{ t("lab.visualRadius") }}</h4>
        <p class="hint">{{ t("lab.visualRadiusHint") }}</p>
        <div class="tiles">
          <div
            v-for="item in radiusTiles"
            :key="item.token"
            class="tile radius-tile"
            :style="{ borderRadius: `var(${item.token})` }"
          >
            <code>{{ item.label }} · {{ tokenValues[item.token] }}</code>
          </div>
        </div>

        <h4>{{ t("lab.visualElevation") }}</h4>
        <p class="hint">{{ t("lab.visualElevationHint") }}</p>
        <div class="tiles">
          <div class="tile elevation-1">
            <code>elevation-1</code>
          </div>
          <div class="tile elevation-2">
            <code>elevation-2</code>
          </div>
          <div class="tile elevation-3">
            <code>elevation-3</code>
          </div>
        </div>
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualControl") }}</h3>
        <div class="controls">
          <el-input
            v-model="sampleText"
            class="control-input"
            :placeholder="t('common.name')"
            clearable
          />
          <el-select v-model="sampleModule" class="control-select">
            <el-option label="attachment" value="attachment" />
            <el-option label="cms/article" value="cms/article" />
            <el-option label="user/avatar" value="user/avatar" />
          </el-select>
          <el-switch v-model="sampleSwitch" />
          <el-checkbox v-model="sampleCheck">
            {{ t("common.enabled") }}
          </el-checkbox>
          <el-tag>{{ t("common.enabled") }}</el-tag>
          <el-tag type="success">{{ t("common.enabled") }}</el-tag>
          <el-tag type="danger">{{ t("common.disabled") }}</el-tag>
        </div>
        <div class="controls actions">
          <el-button type="primary">{{ t("common.confirm") }}</el-button>
          <el-button>{{ t("common.cancel") }}</el-button>
          <el-button plain type="primary">{{ t("common.edit") }}</el-button>
          <el-button plain type="danger">{{ t("common.delete") }}</el-button>
          <el-button link type="primary">{{ t("common.search") }}</el-button>
          <el-button type="primary" disabled>
            {{ t("common.disabled") }}
          </el-button>
        </div>
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualTable") }}</h3>
        <DataTable :data="tableRows">
          <el-table-column
            prop="name"
            :label="t('common.name')"
            min-width="180"
          />
          <el-table-column :label="t('common.status')" width="120">
            <template #default="{ row }">
              <el-tag :type="row.status === 'Y' ? 'success' : 'danger'">
                {{
                  row.status === "Y"
                    ? t("common.enabled")
                    : t("common.disabled")
                }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('common.action')" width="100">
            <template #default>
              <el-link type="primary" :underline="false">
                {{ t("common.edit") }}
              </el-link>
            </template>
          </el-table-column>
        </DataTable>
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualEmpty") }}</h3>
        <el-empty :description="t('common.empty')" :image-size="72" />
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualChart") }}</h3>
        <div ref="chartEl" class="chart" />
      </section>

      <section class="lab-block">
        <h3>{{ t("lab.visualOverlay") }}</h3>
        <div class="controls">
          <el-button type="primary" @click="dialogVisible = true">
            {{ t("lab.visualDialog") }}
          </el-button>
          <el-button @click="drawerVisible = true">
            {{ t("lab.visualDrawer") }}
          </el-button>
          <el-button plain @click="showMessage">
            {{ t("lab.visualMessage") }}
          </el-button>
          <el-button plain @click="showNotify">
            {{ t("lab.visualNotify") }}
          </el-button>
        </div>
      </section>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="t('lab.visualDialogTitle')"
      width="480px"
    >
      <el-form label-position="top">
        <el-form-item :label="t('common.name')">
          <el-input v-model="sampleText" />
        </el-form-item>
        <el-form-item :label="t('lab.visualFormModule')">
          <el-select v-model="sampleModule" class="control-select">
            <el-option label="attachment" value="attachment" />
            <el-option label="cms/article" value="cms/article" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">
          {{ t("common.cancel") }}
        </el-button>
        <el-button type="primary" @click="dialogVisible = false">
          {{ t("common.confirm") }}
        </el-button>
      </template>
    </el-dialog>

    <el-drawer
      v-model="drawerVisible"
      :title="t('lab.visualDrawerTitle')"
      size="420px"
    >
      <div class="drawer-body">
        <el-input v-model="sampleText" :placeholder="t('common.name')" />
        <el-tag type="success">{{ t("common.enabled") }}</el-tag>
        <el-button type="primary" @click="drawerVisible = false">
          {{ t("common.confirm") }}
        </el-button>
      </div>
    </el-drawer>
  </PageLayout>
</template>

<style scoped>
.visual-lab {
  display: flex;
  flex-direction: column;
  gap: var(--axon-space-8, 32px);
}

.lab-block {
  min-width: 0;
}

.lab-block h3 {
  padding-left: 8px;
  margin: 0 0 var(--axon-space-3, 12px);
  font-size: var(--axon-text-section);
  font-weight: 600;
  color: var(--axon-text);
  border-left: 3px solid var(--axon-primary);
}

.lab-block h4 {
  margin: var(--axon-space-4, 16px) 0 var(--axon-space-2, 8px);
  font-size: var(--axon-text-caption);
  font-weight: 500;
  color: var(--axon-text-secondary);
}

.hint {
  margin: 0 0 var(--axon-space-3, 12px);
  font-size: var(--axon-text-caption);
  line-height: 1.5;
  color: var(--axon-text-tertiary);
}

.swatches {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: var(--axon-space-2, 8px);
}

.swatch {
  display: flex;
  gap: var(--axon-space-2, 8px);
  align-items: center;
  padding: 8px 10px;
  background: var(--axon-surface-muted);
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-sm, 8px);
}

.swatch .chip {
  flex: none;
  width: 24px;
  height: 24px;
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-xs, 6px);
}

.swatch code,
.tile code {
  font-size: var(--axon-text-caption);
  color: var(--axon-text-secondary);
}

.type-list {
  display: flex;
  flex-direction: column;
  gap: var(--axon-space-2, 8px);
}

.type-row {
  display: flex;
  gap: var(--axon-space-4, 16px);
  align-items: baseline;
  padding-bottom: var(--axon-space-2, 8px);
  border-bottom: 1px dashed var(--axon-border);
}

.type-name {
  flex: none;
  width: 88px;
  font-size: var(--axon-text-caption);
  color: var(--axon-text-tertiary);
}

.type-sample {
  color: var(--axon-text);
}

.type-row code {
  margin-left: auto;
  font-size: var(--axon-text-caption);
  color: var(--axon-text-tertiary);
}

.tiles {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  gap: var(--axon-space-3, 12px);
  margin-bottom: var(--axon-space-4, 16px);
}

.tile {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 64px;
  background: var(--axon-surface-muted);
  border: 1px solid var(--axon-border);
}

.radius-tile {
  background: var(--axon-surface);
}

.elevation-1 {
  background: var(--axon-surface);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--axon-elevation-1);
}

.elevation-2 {
  background: var(--axon-surface-raised);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--axon-elevation-2);
}

.elevation-3 {
  background: var(--axon-surface-raised);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--axon-elevation-3);
}

.controls {
  display: flex;
  flex-wrap: wrap;
  gap: var(--axon-space-3, 12px);
  align-items: center;
}

.controls.actions {
  margin-top: var(--axon-space-3, 12px);
}

.control-input {
  width: 220px;
}

.control-select {
  width: 180px;
}

.chart {
  width: 100%;
  height: 240px;
}

.drawer-body {
  display: flex;
  flex-direction: column;
  gap: var(--axon-space-4, 16px);
  align-items: flex-start;
}
</style>
