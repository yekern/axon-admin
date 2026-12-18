<script setup lang="ts">
/**
 * 缓存管理 —— Redis 运维面板
 * 设计:左侧「缓存总览」(总键 KPI + 业务前缀分布条,前缀单源由后端 overview 下发),
 * 右侧「键扫描」(pattern 输入 + 前缀快捷 chip 带徽标 → 键列表,TTL 色阶提示过期紧迫度)。
 */
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useI18n } from "vue-i18n";
import { Search, Refresh } from "@element-plus/icons-vue";
import { deleteRedisKey, redisKeys, redisOverview } from "@/api/monitor";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({ name: "MonitorCachePage" });

const { t } = useI18n();

// 前缀展示文案(后端下发 pattern 顺序,前端仅映射展示名)
const PRESET_KEYS: Record<string, string> = {
  "sysconfig:*": "monitor.cachePresetSysconfig",
  "attachment:url:*": "monitor.cachePresetAttachment",
  "upload:rate:*": "monitor.cachePresetUploadRate",
  "upload:bytes:*": "monitor.cachePresetUploadQuota",
  "upload:merged:*": "monitor.cachePresetUploadMerged",
  "admin:online:*": "monitor.cachePresetOnline",
  "login:fail_count:*": "monitor.cachePresetLoginFail",
  "login:locked:*": "monitor.cachePresetLocked"
};
const labelOf = (p: string) => (PRESET_KEYS[p] ? t(PRESET_KEYS[p]) : p);

// ============ 总览 ============
const overview = ref<any>(null);
const overviewLoading = ref(false);
const presets = computed(() => overview.value?.presets || []);
const bizTotal = computed(() =>
  presets.value.reduce(
    (sum: number, p: any) => sum + (p.capped ? 500 : p.count),
    0
  )
);
const loadOverview = async () => {
  overviewLoading.value = true;
  try {
    const res: any = await redisOverview();
    if (isOk(res)) {
      overview.value = res.data;
    } else {
      ElMessage.error(errText(res, t("monitor.cacheLoadOverviewFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("monitor.cacheLoadOverviewFail")));
  } finally {
    overviewLoading.value = false;
  }
};

// ============ 扫描 ============
const pattern = ref("sysconfig:*");
const items = ref<any[]>([]);
const scanning = ref(false);
const searchedPattern = ref("");

const fmtCount = (p: any) => (p.capped ? "500+" : String(p.count));

const scan = async (preset?: string) => {
  if (preset) pattern.value = preset;
  if (!pattern.value.trim()) {
    ElMessage.warning(t("monitor.cacheScanPlWarn"));
    return;
  }
  scanning.value = true;
  try {
    const res: any = await redisKeys({
      pattern: pattern.value.trim(),
      limit: 500
    });
    if (isOk(res)) {
      items.value = res.data?.items || [];
      searchedPattern.value = pattern.value.trim();
      if (items.value.length === 0) {
        ElMessage.info(
          t("monitor.cacheNoMatchInfo", { pattern: searchedPattern.value })
        );
      }
    } else {
      ElMessage.error(errText(res, t("monitor.cacheScanFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("monitor.cacheScanFail")));
  } finally {
    scanning.value = false;
  }
};

// TTL 色阶:永不过期灰、<1min 红(将过期)、<5min 琥珀、其余主色
const ttlMeta = (ttl: number) => {
  if (ttl === -1)
    return { text: t("monitor.cacheTtlNever"), type: "info" as const };
  if (ttl < 60)
    return {
      text: t("monitor.cacheTtlSecAfter", { n: ttl }),
      type: "danger" as const
    };
  if (ttl < 300)
    return {
      text: t("monitor.cacheTtlMinutes", { n: Math.floor(ttl / 60) }),
      type: "warning" as const
    };
  if (ttl < 3600)
    return {
      text: t("monitor.cacheTtlMinutes", { n: Math.floor(ttl / 60) }),
      type: "primary" as const
    };
  return {
    text: t("monitor.cacheTtlHours", { n: (ttl / 3600).toFixed(1) }),
    type: "primary" as const
  };
};

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("monitor.cacheConfirmDeleteMsg", { key: row.key }),
    t("monitor.cacheDangerTitle"),
    {
      confirmButtonText: t("monitor.cacheConfirmDeleteBtn"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await deleteRedisKey(row.key);
    if (isOk(res)) {
      ElMessage.success(t("monitor.cacheDeleted"));
      scan(searchedPattern.value || undefined);
      loadOverview();
    } else {
      ElMessage.error(errText(res, t("common.deleteFail")));
    }
  });
};

const scanCountText = computed(() => {
  if (!searchedPattern.value) return "";
  return items.value.length >= 500
    ? t("monitor.cacheLimitReached")
    : t("monitor.cacheKeyCount", { count: items.value.length });
});

onMounted(() => {
  loadOverview();
  scan();
});
</script>

<template>
  <PageLayout
    :title="t('monitor.cachePageTitle')"
    :desc="t('monitor.cachePageDesc')"
  >
    <div class="cache-layout">
      <!-- ======== 左:总览 ======== -->
      <div v-loading="overviewLoading" class="overview-col">
        <div class="panel head-panel">
          <div class="ov-title">CACHE OVERVIEW</div>
          <div class="ov-kpis">
            <div class="ov-kpi">
              <div class="ov-kpi-label">{{ t("monitor.cacheTotalKeys") }}</div>
              <div class="ov-kpi-value mono">
                {{ overview?.total_keys ?? "—" }}
              </div>
            </div>
            <div class="ov-kpi">
              <div class="ov-kpi-label">{{ t("monitor.cacheBizKeys") }}</div>
              <div class="ov-kpi-value mono">{{ bizTotal }}</div>
              <div class="ov-kpi-foot">
                {{ t("monitor.cacheBizTotalFoot", { count: presets.length }) }}
              </div>
            </div>
          </div>
        </div>

        <div class="panel">
          <div class="panel-title-row">
            <span class="panel-title">{{ t("monitor.cachePrefixTitle") }}</span>
            <el-button text :icon="Refresh" @click="loadOverview">{{
              t("monitor.cacheRefresh")
            }}</el-button>
          </div>
          <div class="dist-list">
            <button
              v-for="p in presets"
              :key="p.pattern"
              class="dist-row"
              :class="{ active: pattern === p.pattern }"
              @click="scan(p.pattern)"
            >
              <div class="dist-head">
                <span class="dist-label">{{ labelOf(p.pattern) }}</span>
                <span class="dist-count mono">{{ fmtCount(p) }}</span>
              </div>
              <div class="dist-bar">
                <div
                  class="dist-bar-fill"
                  :style="{
                    width:
                      bizTotal > 0
                        ? `${Math.min(100, ((p.capped ? 500 : p.count) / bizTotal) * 100)}%`
                        : '0%'
                  }"
                />
              </div>
              <div class="dist-pat mono">{{ p.pattern }}</div>
            </button>
          </div>
        </div>
      </div>

      <!-- ======== 右:键扫描 ======== -->
      <div class="scan-col">
        <div class="panel">
          <div class="panel-title-row">
            <span class="panel-title">{{ t("monitor.cacheScanTitle") }}</span>
            <span v-if="scanCountText" class="scan-count mono">{{
              scanCountText
            }}</span>
          </div>
          <div class="scan-bar">
            <el-input
              v-model="pattern"
              :placeholder="t('monitor.cachePlPattern')"
              clearable
              class="pattern-input mono"
              @keyup.enter="scan()"
              @clear="scan()"
            >
              <template #prepend>pattern</template>
            </el-input>
            <el-button type="primary" :icon="Search" @click="scan()">{{
              t("monitor.cacheScanBtn")
            }}</el-button>
          </div>

          <div class="chip-row">
            <span
              v-for="p in presets"
              :key="p.pattern"
              class="chip"
              :class="{ active: pattern === p.pattern }"
              @click="scan(p.pattern)"
            >
              {{ labelOf(p.pattern) }}
              <i class="mono">{{ fmtCount(p) }}</i>
            </span>
          </div>

          <DataTable
            :loading="scanning"
            :data="items"
            row-key="key"
            size="default"
            class="keys-table"
            :empty-text="t('monitor.cacheNoKeys')"
          >
            <el-table-column
              prop="key"
              :label="t('monitor.cacheColKey')"
              min-width="300"
            >
              <template #default="{ row }">
                <span class="key-text mono">{{ row.key }}</span>
              </template>
            </el-table-column>
            <el-table-column
              prop="type"
              :label="t('monitor.cacheColType')"
              width="90"
              align="center"
            >
              <template #default="{ row }">
                <el-tag type="info" effect="plain" size="small">{{
                  row.type
                }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('monitor.cacheColTtl')"
              width="150"
              align="center"
            >
              <template #default="{ row }">
                <el-tag
                  :type="ttlMeta(row.ttl_seconds).type"
                  effect="light"
                  size="small"
                >
                  {{ ttlMeta(row.ttl_seconds).text }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('common.action')"
              width="100"
              fixed="right"
            >
              <template #default="{ row }">
                <el-button
                  v-auth="'monitor:cache:delete'"
                  type="danger"
                  link
                  @click="handleDelete(row)"
                  >{{ t("common.delete") }}</el-button
                >
              </template>
            </el-table-column>
          </DataTable>
        </div>
      </div>
    </div>
  </PageLayout>
</template>

<style scoped>
.cache-layout {
  display: grid;
  grid-template-columns: 340px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.overview-col {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.panel {
  padding: 16px 18px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-md, 12px);
}

.head-panel {
  position: relative;
  overflow: hidden;
}

.head-panel::before {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  height: 2px;
  content: "";
  background: linear-gradient(90deg, var(--el-color-primary), transparent);
}

.ov-title {
  margin-bottom: 12px;
  font-size: 12px;
  font-weight: 700;
  color: var(--el-text-color-secondary);
  letter-spacing: 0.12em;
}

.ov-kpis {
  display: flex;
  gap: 22px;
}

.ov-kpi-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.ov-kpi-value {
  margin-top: 4px;
  font-size: 30px;
  font-weight: 700;
  letter-spacing: -0.01em;
}

.ov-kpi-foot {
  margin-top: 2px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.panel-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.panel-title {
  font-weight: 600;
}

.dist-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dist-row {
  padding: 8px 10px;
  text-align: left;
  cursor: pointer;
  background: none;
  border: 1px solid transparent;
  border-radius: var(--axon-radius-sm, 8px);
  transition: background 0.15s;
}

.dist-row:hover {
  background: var(--el-fill-color-light);
}

.dist-row.active {
  background: var(--el-color-primary-light-9);
  border-color: var(--el-color-primary-light-7);
}

.dist-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}

.dist-label {
  font-size: 13px;
  font-weight: 500;
}

.dist-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.dist-bar {
  height: 4px;
  margin-top: 6px;
  overflow: hidden;
  background: var(--el-fill-color);
  border-radius: 2px;
}

.dist-bar-fill {
  height: 100%;
  background: linear-gradient(
    90deg,
    var(--el-color-primary),
    var(--el-color-primary-light-5)
  );
  border-radius: 2px;
  transition: width 0.4s ease;
}

.dist-pat {
  margin-top: 4px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

/* 右栏 */
.scan-bar {
  display: flex;
  gap: 10px;
}

.pattern-input {
  flex: 1;
}

.chip-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 12px 0 14px;
}

.chip {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  padding: 4px 10px;
  font-size: 12px;
  color: var(--el-text-color-regular);
  cursor: pointer;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-full, 999px);
  transition: all 0.15s;
}

.chip i {
  font-style: normal;
  color: var(--el-text-color-secondary);
}

.chip:hover {
  color: var(--el-color-primary);
  border-color: var(--el-color-primary-light-5);
}

.chip.active {
  color: var(--axon-on-primary);
  background: var(--el-color-primary);
  border-color: var(--el-color-primary);
}

.chip.active i {
  color: color-mix(in srgb, var(--axon-on-primary) 85%, transparent);
}

.scan-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.key-text {
  font-size: 12.5px;
}

.mono {
  font-family:
    ui-monospace, "SF Mono", "Cascadia Mono", Menlo, Consolas, monospace;
  font-variant-numeric: tabular-nums;
}

@media (width <= 1100px) {
  .cache-layout {
    grid-template-columns: 1fr;
  }
}
</style>
