<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { ElMessage } from "element-plus";
import { Download, Refresh, Search } from "@element-plus/icons-vue";
import { useI18n } from "vue-i18n";
import { formatDateTime } from "@/utils/formatTime";
import { formatFileSize } from "@/utils/formatSize";
import { downloadExport } from "@/utils/download";
import { errText, errorMessage, isOk } from "@/utils/result";
import { hasAuth } from "@/router/utils";
import {
  monitorLogFiles,
  monitorLogTail,
  type MonitorLogFile,
  type MonitorLogTail
} from "@/api/monitor";

defineOptions({ name: "MonitorLogPage" });

const { t } = useI18n();
const canViewLog = computed(() => hasAuth("monitor:log:view"));

type LogField = { key: string; value: string };
type LogEntry = {
  id: number;
  level: string;
  ts: string;
  caller: string;
  message: string;
  fields: LogField[];
  stack: string;
  raw: string;
};

const files = ref<MonitorLogFile[]>([]);
const loading = ref(false);
const tailLoading = ref(false);
const selected = ref<MonitorLogFile | null>(null);
const tail = ref<MonitorLogTail | null>(null);
const lines = ref(200);
const lineOptions = [200, 500, 1000, 2000];
const levelFilter = ref("info");
const keyword = ref("");
const autoRefresh = ref(false);
const autoRefreshMs = 5000;
let autoRefreshTimer: ReturnType<typeof setInterval> | null = null;
/** 防止快速切换文件时旧 tail 响应覆盖新文件 */
let tailRequestSeq = 0;

const levelOptions = computed(() => [
  { label: t("monitor.logLevelAll"), value: "all" },
  { label: "DEBUG+", value: "debug" },
  { label: "INFO+", value: "info" },
  { label: "WARN+", value: "warn" },
  { label: "ERROR+", value: "error" }
]);

/** 对象字段转可读文本（嵌套数组/对象压成紧凑 JSON）。 */
const stringifyLogValue = (value: unknown): string => {
  if (value === null) return "null";
  if (typeof value === "string") return value;
  if (typeof value === "number" || typeof value === "boolean") {
    return String(value);
  }
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
};

/**
 * Axon 运行日志为 zerolog 单行 JSON；解析失败的行（堆栈/普通文本）保留原文。
 * 其余字段（request_id/error 等）平铺在消息下方，stacktrace 折叠展示。
 */
const parseLogEntries = (raw: string): LogEntry[] => {
  return raw
    .split("\n")
    .filter(line => line.trim() !== "")
    .map((line, index) => {
      try {
        const obj = JSON.parse(line) as Record<string, unknown>;
        const level = String(obj.level ?? obj.lvl ?? "").toLowerCase();
        const stack = typeof obj.stacktrace === "string" ? obj.stacktrace : "";
        const fields = Object.entries(obj)
          .filter(
            ([key]) =>
              ![
                "level",
                "lvl",
                "ts",
                "time",
                "caller",
                "msg",
                "message",
                "stacktrace"
              ].includes(key)
          )
          .map(([key, value]) => ({
            key,
            value: stringifyLogValue(value)
          }))
          .filter(field => field.value !== "");
        const message = stringifyLogValue(obj.msg ?? obj.message ?? line);
        return {
          id: index,
          level: level || "info",
          ts: stringifyLogValue(obj.ts ?? obj.time ?? ""),
          caller: stringifyLogValue(obj.caller ?? ""),
          message: message || line,
          fields,
          stack,
          raw: line
        };
      } catch {
        return {
          id: index,
          level: "raw",
          ts: "",
          caller: "",
          message: line,
          fields: [],
          stack: "",
          raw: line
        };
      }
    });
};

const entries = computed(() => parseLogEntries(tail.value?.content ?? ""));

/** 级别筛选按「最低级别」：INFO+ 隐藏 access DEBUG，但仍保留 WARN/ERROR。 */
const levelRank: Record<string, number> = {
  trace: 0,
  debug: 0,
  info: 1,
  warn: 2,
  error: 3,
  fatal: 3,
  panic: 3,
  raw: 1
};
const minLevel: Record<string, number> = {
  debug: 0,
  info: 1,
  warn: 2,
  error: 3
};

const filteredEntries = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return entries.value.filter(entry => {
    if (levelFilter.value !== "all") {
      const min = minLevel[levelFilter.value] ?? 0;
      if ((levelRank[entry.level] ?? 1) < min) return false;
    }
    if (!kw) return true;
    const haystack = [
      entry.raw,
      entry.message,
      entry.caller,
      entry.ts,
      ...entry.fields.map(field => `${field.key}=${field.value}`)
    ]
      .join(" ")
      .toLowerCase();
    return haystack.includes(kw);
  });
});

const levelTagType = (
  level: string
): "primary" | "success" | "warning" | "danger" | "info" => {
  if (["error", "fatal", "panic"].includes(level)) return "danger";
  if (level === "warn") return "warning";
  if (level === "info") return "primary";
  return "info";
};

const levelLabel = (level: string) => level.toUpperCase() || "RAW";

const loadFiles = async (selectFirst = false) => {
  loading.value = true;
  try {
    const res: any = await monitorLogFiles();
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("monitor.logLoadFail")));
      return;
    }
    files.value = res.data || [];
    if (
      selected.value &&
      !files.value.some(file => file.name === selected.value?.name)
    ) {
      selected.value = null;
      tail.value = null;
    }
    if (
      selectFirst &&
      canViewLog.value &&
      !selected.value &&
      files.value.length
    ) {
      const first =
        files.value.find(file => !file.compressed) || files.value[0];
      await selectFile(first);
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("monitor.logLoadFail")));
  } finally {
    loading.value = false;
  }
};

const loadTail = async () => {
  if (!canViewLog.value) return;
  if (!selected.value || selected.value.compressed) return;
  const name = selected.value.name;
  const seq = ++tailRequestSeq;
  tailLoading.value = true;
  try {
    const res: any = await monitorLogTail({ name, lines: lines.value });
    if (seq !== tailRequestSeq) return;
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("monitor.logLoadFail")));
      if (autoRefresh.value) autoRefresh.value = false;
      return;
    }
    tail.value = res.data;
  } catch (error) {
    if (seq === tailRequestSeq) {
      ElMessage.error(errorMessage(error, t("monitor.logLoadFail")));
      if (autoRefresh.value) autoRefresh.value = false;
    }
  } finally {
    if (seq === tailRequestSeq) tailLoading.value = false;
  }
};

const selectFile = async (row: MonitorLogFile) => {
  tailRequestSeq += 1;
  tailLoading.value = false;
  selected.value = row;
  tail.value = null;
  if (row.compressed || !canViewLog.value) return;
  await loadTail();
};

const refreshFiles = async () => {
  await loadFiles(false);
  if (
    canViewLog.value &&
    selected.value &&
    !selected.value.compressed
  ) {
    await loadTail();
  }
};

const handleLinesChange = () => loadTail();

const resetFilters = () => {
  levelFilter.value = "info";
  keyword.value = "";
};

const handleDownload = async (row: MonitorLogFile | null = selected.value) => {
  if (!row) return;
  await downloadExport("monitor/logs/download", { name: row.name }, row.name);
};

const stopAutoRefresh = () => {
  if (autoRefreshTimer) {
    clearInterval(autoRefreshTimer);
    autoRefreshTimer = null;
  }
};

watch(autoRefresh, enabled => {
  stopAutoRefresh();
  if (enabled) {
    autoRefreshTimer = setInterval(() => {
      if (!tailLoading.value) loadTail();
    }, autoRefreshMs);
  }
});

onMounted(() => loadFiles(true));
onBeforeUnmount(stopAutoRefresh);
</script>

<template>
  <PageLayout
    :title="t('monitor.logPageTitle')"
    :desc="t('monitor.logPageDesc')"
  >
    <div class="log-layout">
      <aside class="log-sidebar">
        <div class="log-sidebar__head">
          <span>{{ t("monitor.logCount", { n: files.length }) }}</span>
          <el-button
            link
            type="primary"
            :icon="Refresh"
            :loading="loading"
            @click="refreshFiles"
          >
            {{ t("monitor.logRefresh") }}
          </el-button>
        </div>
        <div v-loading="loading" class="log-file-list">
          <button
            v-for="file in files"
            :key="file.name"
            type="button"
            class="log-file"
            :class="{ 'is-active': selected?.name === file.name }"
            @click="selectFile(file)"
          >
            <span class="log-file__name">
              <span class="log-file__title">{{ file.name }}</span>
              <el-tag
                v-if="file.compressed"
                size="small"
                type="info"
                effect="plain"
              >
                GZ
              </el-tag>
            </span>
            <span class="log-file__meta">
              {{ formatFileSize(file.size) }} ·
              {{ formatDateTime(file.mod_time) }}
            </span>
          </button>
          <el-empty
            v-if="!loading && files.length === 0"
            :description="t('monitor.logEmpty')"
          />
        </div>
      </aside>

      <section class="log-main">
        <div class="log-toolbar">
          <div class="log-toolbar__group log-toolbar__filters">
            <el-select
              v-model="levelFilter"
              class="log-level"
              :aria-label="t('monitor.logLevel')"
            >
              <el-option
                v-for="option in levelOptions"
                :key="option.value"
                :label="option.label"
                :value="option.value"
              />
            </el-select>
            <el-input
              v-model="keyword"
              class="log-keyword"
              clearable
              :prefix-icon="Search"
              :placeholder="t('monitor.logSearchPl')"
            />
            <el-button text @click="resetFilters">
              {{ t("common.reset") }}
            </el-button>
          </div>
          <div class="log-toolbar__group log-toolbar__actions">
            <el-select
              v-model="lines"
              class="log-lines"
              :aria-label="t('monitor.logTailLines', { n: lines })"
              @change="handleLinesChange"
            >
              <el-option
                v-for="n in lineOptions"
                :key="n"
                :label="t('monitor.logTailLines', { n })"
                :value="n"
              />
            </el-select>
            <div class="log-auto">
              <span>{{ t("monitor.logAutoRefresh") }}</span>
              <el-switch v-model="autoRefresh" />
            </div>
            <el-button
              v-auth="'monitor:log:view'"
              :icon="Refresh"
              :loading="tailLoading"
              :disabled="!selected || selected.compressed"
              @click="loadTail"
            >
              {{ t("monitor.logRefresh") }}
            </el-button>
            <el-button
              v-auth="'monitor:log:view'"
              :icon="Download"
              :disabled="!selected"
              @click="handleDownload(selected)"
            >
              {{ t("monitor.logDownload") }}
            </el-button>
          </div>
        </div>

        <div class="log-main__head">
          <span class="log-current-name">
            {{ selected?.name || t("monitor.logPageTitle") }}
          </span>
          <span v-if="selected && !selected.compressed" class="log-total">
            {{
              t("monitor.logEntriesCount", {
                shown: filteredEntries.length,
                total: entries.length
              })
            }}
          </span>
        </div>

        <el-alert
          v-if="tail?.truncated"
          type="warning"
          :closable="false"
          show-icon
          class="log-truncated"
          :title="t('monitor.logTailTruncated')"
        />

        <div v-loading="tailLoading" class="log-stream">
          <div
            v-for="entry in filteredEntries"
            :key="entry.id"
            class="log-entry"
            :class="`is-${entry.level}`"
          >
            <div class="log-entry__head">
              <el-tag
                size="small"
                effect="plain"
                :type="levelTagType(entry.level)"
              >
                {{ levelLabel(entry.level) }}
              </el-tag>
              <span v-if="entry.ts" class="log-entry__ts">
                {{ entry.ts }}
              </span>
              <span v-if="entry.caller" class="log-entry__caller">
                {{ entry.caller }}
              </span>
            </div>
            <div
              class="log-entry__message"
              :class="{ 'is-raw': entry.level === 'raw' }"
            >
              {{ entry.message }}
            </div>
            <div v-if="entry.fields.length" class="log-entry__fields">
              <span
                v-for="field in entry.fields"
                :key="field.key"
                class="log-field"
              >
                <span class="log-field__key">{{ field.key }}</span>
                <span class="log-field__value">{{ field.value }}</span>
              </span>
            </div>
            <details v-if="entry.level !== 'raw'" class="log-stack log-raw">
              <summary>{{ t("monitor.logRaw") }}</summary>
              <pre>{{ entry.raw }}</pre>
            </details>
            <details v-if="entry.stack" class="log-stack">
              <summary>{{ t("monitor.logStackTrace") }}</summary>
              <pre>{{ entry.stack }}</pre>
            </details>
          </div>

          <el-empty
            v-if="!tailLoading && filteredEntries.length === 0"
            :description="
              !selected
                ? t('monitor.logSelectFile')
                : selected.compressed
                  ? t('monitor.logGzTip')
                  : tail?.content
                    ? t('monitor.logNoMatch')
                    : t('monitor.logTailEmpty')
            "
          />
        </div>
      </section>
    </div>
  </PageLayout>
</template>

<style scoped>
.log-layout {
  display: flex;
  gap: 12px;
  height: calc(100vh - 230px);
  min-height: 420px;
}

.log-sidebar {
  display: flex;
  flex: 0 0 250px;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
}

.log-sidebar__head {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.log-file-list {
  flex: 1;
  min-height: 0;
  padding: 4px;
  overflow: auto;
}

.log-file {
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 100%;
  padding: 9px 10px;
  font: inherit;
  color: inherit;
  text-align: left;
  cursor: pointer;
  background: transparent;
  border: 0;
  border-left: 3px solid transparent;
  border-radius: var(--axon-radius-xs, 6px);
  transition:
    background 0.15s ease,
    border-color 0.15s ease;
}

.log-file:hover {
  background: var(--el-fill-color-light);
}

.log-file.is-active {
  background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);
  border-left-color: var(--el-color-primary);
}

.log-file__name {
  display: flex;
  gap: 6px;
  align-items: center;
  min-width: 0;
}

.log-file__title {
  min-width: 0;
  overflow: hidden;
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.log-file__meta {
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
}

.log-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.log-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  align-items: center;
  justify-content: space-between;
  padding: 0 2px 8px;
}

.log-toolbar__group {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.log-toolbar__filters {
  flex: 1;
  min-width: 280px;
}

.log-toolbar__actions {
  margin-left: auto;
}

.log-level {
  width: 122px;
}

.log-keyword {
  flex: 1;
  min-width: 180px;
}

.log-lines {
  width: 130px;
}

.log-auto {
  display: flex;
  gap: 7px;
  align-items: center;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.log-main__head {
  display: flex;
  gap: 12px;
  align-items: baseline;
  justify-content: space-between;
  padding: 0 2px 8px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.log-current-name {
  overflow: hidden;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.log-total {
  flex: 0 0 auto;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.log-truncated {
  margin-top: 8px;
}

.log-stream {
  flex: 1;
  min-height: 0;
  padding: 8px 2px 0;
  overflow: auto;
}

.log-entry {
  padding: 9px 12px;
  margin-bottom: 7px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-left: 3px solid var(--el-color-info);
  border-radius: var(--axon-radius-xs, 6px);
}

.log-entry.is-info {
  border-left-color: var(--el-color-primary);
}

.log-entry.is-warn {
  border-left-color: var(--el-color-warning);
}

.log-entry.is-error,
.log-entry.is-fatal,
.log-entry.is-panic {
  border-left-color: var(--el-color-danger);
}

.log-entry.is-debug,
.log-entry.is-trace,
.log-entry.is-raw {
  border-left-color: var(--el-color-info);
}

.log-entry__head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-bottom: 5px;
}

.log-entry__ts,
.log-entry__caller {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
}

.log-entry__caller {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.log-entry__message {
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-primary);
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.log-entry__message.is-raw,
.log-field,
.log-stack pre {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.log-entry__fields {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 6px;
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
}

.log-field {
  display: inline-flex;
  gap: 4px;
  max-width: 100%;
  overflow-wrap: anywhere;
}

.log-field__key {
  color: var(--el-text-color-placeholder);
}

.log-field__key::after {
  content: ":";
}

.log-field__value {
  color: var(--el-text-color-regular);
}

.log-stack {
  margin-top: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.log-stack summary {
  cursor: pointer;
  user-select: none;
}

.log-stack pre {
  max-height: 200px;
  padding: 8px;
  margin: 6px 0 0;
  overflow: auto;
  font-size: 11.5px;
  line-height: 1.5;
  white-space: pre-wrap;
  background: var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

@media (max-width: 900px) {
  .log-layout {
    flex-direction: column;
    height: auto;
    min-height: 0;
  }

  .log-sidebar {
    flex: 0 0 auto;
    width: 100%;
    max-height: 220px;
  }

  .log-main {
    min-height: 420px;
    height: calc(100vh - 360px);
  }

  .log-keyword {
    min-width: 140px;
  }
}
</style>
