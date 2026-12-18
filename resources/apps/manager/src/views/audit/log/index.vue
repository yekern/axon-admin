<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { Download } from "@element-plus/icons-vue";
import { useI18n } from "vue-i18n";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { downloadExport } from "@/utils/download";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import { auditLogModules, auditLogPage, type AuditLogItem } from "@/api/audit";

defineOptions({ name: "AuditLogPage" });

const { t, locale } = useI18n();

/** 内网来源占位归属地（后端 iptools.LanProvince）；展示走词表 */
const LAN_REGION = "局域网";

/** IP 归属地展示（仅特殊值「局域网」走词表，地名原样） */
const regionText = (region: string) =>
  region === LAN_REGION ? t("audit.regionLan") : region;

/** 筛选条件(时间范围 picker 用毫秒,查询时转秒传后端) */
const timeRange = ref<[number, number] | null>(null);
const query = reactive({
  module: "",
  username: "",
  success: ""
});
/** 有日志记录的模块下拉 */
const moduleOptions = ref<string[]>([]);

const columns = ref<ColumnItem[]>([
  {
    label: "audit.logColTime",
    prop: "created_at",
    width: 170,
    align: "center",
    hide: false
  },
  {
    label: "audit.logColOperator",
    prop: "username",
    width: 120,
    align: "center",
    hide: false
  },
  {
    label: "audit.logColModule",
    prop: "module",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "audit.logColAction",
    prop: "action",
    minWidth: 180,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "audit.logColResult",
    prop: "success",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "audit.logColCost",
    prop: "cost_ms",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "audit.logColDetail",
    prop: "detail",
    width: 80,
    align: "center",
    fixed: "right",
    hide: false
  }
]);

/** 需要自定义插槽渲染的列(其余列走 formatter/原文) */
const SLOT_PROPS = new Set(["module", "success", "detail"]);

/** 简单文本列的格式化 */
const FORMATTERS: Record<string, (row: any) => string> = {
  username: row => row.username || "-",
  cost_ms: row => `${row.cost_ms} ms`,
  created_at: row => formatDateTime(row.created_at)
};

/** 详情抽屉 */
const detailVisible = ref(false);
const detailRow = ref<AuditLogItem | null>(null);

const openDetail = (row: AuditLogItem) => {
  detailRow.value = row;
  detailVisible.value = true;
};

/** JSON 文本美化(非 JSON 原样展示) */
const prettyJSON = (raw: string) => {
  const text = (raw || "").trim();
  if (!text) return "";
  try {
    return JSON.stringify(JSON.parse(text), null, 2);
  } catch {
    return text;
  }
};

/** query string 转对象美化 */
const formatQuery = (raw: string) => {
  const params = new URLSearchParams(raw);
  const out: Record<string, string | string[]> = {};
  params.forEach((value, key) => {
    const current = out[key];
    if (current === undefined) out[key] = value;
    else if (Array.isArray(current)) current.push(value);
    else out[key] = [current, value];
  });
  return JSON.stringify(out, null, 2);
};

/** 请求参数:后端快照可能是 query/body 组合、JSON 或 multipart 说明 */
const formatRequestParams = (raw: string) => {
  const text = (raw || "").trim();
  if (!text) return "";
  const matched = text.match(/^query: ([^\n]*)(?:\nbody: ([\s\S]*))?$/);
  if (!matched) return prettyJSON(text);
  const sections: string[] = [];
  if (matched[1])
    sections.push(`${t("audit.logDetailQuery")}\n${formatQuery(matched[1])}`);
  if (matched[2]) {
    sections.push(`${t("audit.logDetailBody")}\n${prettyJSON(matched[2])}`);
  }
  return sections.join("\n\n");
};

const requestURL = computed(() => {
  if (!detailRow.value) return "";
  try {
    return new URL(detailRow.value.path, window.location.origin).href;
  } catch {
    return detailRow.value.path;
  }
});

const requestParams = computed(() =>
  formatRequestParams(detailRow.value?.req_body || "")
);

const responseParams = computed(() => {
  const row = detailRow.value;
  if (!row) return "";
  if (row.resp_body) return prettyJSON(row.resp_body);
  return JSON.stringify(
    { success: row.success === "Y", code: row.resp_code },
    null,
    2
  );
});

/** 历史记录/认证接口未采集响应体 */
const responseLegacy = computed(
  () => !!detailRow.value && !detailRow.value.resp_body
);

const deviceText = (row: AuditLogItem) =>
  [row.browser, row.os].filter(Boolean).join(" · ") || "-";

const tableColumns = computed<TableColumns[]>(() =>
  columns.value.map(col => ({
    ...col,
    label: t(col.label),
    fixed: col.fixed === false ? undefined : col.fixed,
    slot: SLOT_PROPS.has(col.prop) ? col.prop : undefined,
    formatter: FORMATTERS[col.prop]
  }))
);

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<AuditLogItem>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.module) params.module = query.module;
      if (query.username) params.username = query.username;
      if (query.success) params.success = query.success;
      if (timeRange.value?.length === 2) {
        params.start_at = Math.floor(timeRange.value[0] / 1000);
        params.end_at = Math.floor(timeRange.value[1] / 1000);
      }
      const res: any = await auditLogPage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("audit.logLoadListFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("audit.logLoadListFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.module = "";
  query.username = "";
  query.success = "";
  timeRange.value = null;
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

/** 导出参数与列表同口径(后端忽略分页参数) */
const buildExportParams = () => {
  const params: any = {};
  if (query.module) params.module = query.module;
  if (query.username) params.username = query.username;
  if (query.success) params.success = query.success;
  if (timeRange.value?.length === 2) {
    params.start_at = Math.floor(timeRange.value[0] / 1000);
    params.end_at = Math.floor(timeRange.value[1] / 1000);
  }
  return params;
};

const exporting = ref(false);
const handleExport = async () => {
  exporting.value = true;
  try {
    await downloadExport(
      "audit/log/export",
      buildExportParams(),
      "操作日志.xlsx"
    );
  } finally {
    exporting.value = false;
  }
};

onMounted(async () => {
  const res: any = await auditLogModules();
  if (isOk(res) && Array.isArray(res.data)) {
    moduleOptions.value = res.data;
  }
});
</script>

<template>
  <PageLayout :title="t('audit.logPageTitle')" :desc="t('audit.logPageDesc')">
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('audit.logColModule')">
          <el-select
            v-model="query.module"
            :placeholder="t('common.all')"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option
              v-for="m in moduleOptions"
              :key="m"
              :label="m"
              :value="m"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('audit.logColOperator')">
          <el-input
            v-model="query.username"
            :placeholder="t('audit.logPlUsername')"
            clearable
            style="width: 160px"
            @keyup.enter="handleSearch"
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('audit.logColResult')">
          <el-select
            v-model="query.success"
            :placeholder="t('common.all')"
            clearable
            style="width: 100px"
            @change="handleSearch"
          >
            <el-option :label="t('audit.logSuccess')" value="Y" />
            <el-option :label="t('audit.logFail')" value="N" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('audit.logColTime')">
          <el-date-picker
            v-model="timeRange"
            type="datetimerange"
            :range-separator="t('audit.logDateSep')"
            :start-placeholder="t('audit.logStartTime')"
            :end-placeholder="t('audit.logEndTime')"
            value-format="x"
            style="width: 360px"
            @change="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">{{
            t("common.query")
          }}</el-button>
          <el-button @click="handleReset">{{ t("common.reset") }}</el-button>
        </el-form-item>
      </el-form>
    </template>

    <PureDataTable
      :key="locale"
      :title="t('audit.logListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'audit:log:export'"
          :icon="Download"
          :loading="exporting"
          @click="handleExport"
        >
          {{ t("common.export") }}
        </el-button>
      </template>
      <template #module="{ row }">
        <el-tag effect="plain" size="small">{{ row.module }}</el-tag>
      </template>
      <template #success="{ row }">
        <el-tag
          :type="row.success === 'Y' ? 'success' : 'danger'"
          effect="dark"
        >
          {{ row.success === "Y" ? t("audit.logSuccess") : t("audit.logFail") }}
        </el-tag>
      </template>
      <template #detail="{ row }">
        <el-link type="primary" underline="never" @click="openDetail(row)">
          {{ t("audit.logColDetail") }}
        </el-link>
      </template>
      <template #empty>
        <el-empty :description="t('audit.logNoData')" :image-size="80" />
      </template>
    </PureDataTable>

    <div style="display: flex; justify-content: flex-end; margin-top: 16px">
      <RePagination
        ref="paginationRef"
        :total="total"
        :fetch-data="fetchList"
      />
    </div>

    <el-drawer
      v-model="detailVisible"
      :title="t('audit.logDetailTitle')"
      direction="rtl"
      size="min(720px, 100%)"
      destroy-on-close
    >
      <template v-if="detailRow">
        <div class="detail-heading">
          <div class="detail-action">
            {{ detailRow.action || detailRow.path }}
          </div>
          <div class="detail-sub">
            <el-tag size="small" effect="plain">{{ detailRow.method }}</el-tag>
            <span class="detail-path">{{ detailRow.path }}</span>
          </div>
        </div>

        <el-descriptions :column="2" border size="small">
          <el-descriptions-item :label="t('audit.logColOperator')">
            {{ detailRow.username || "-" }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logColModule')">
            {{ detailRow.module || "-" }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logColResult')">
            <el-tag
              :type="detailRow.success === 'Y' ? 'success' : 'danger'"
              effect="dark"
            >
              {{
                detailRow.success === "Y"
                  ? t("audit.logSuccess")
                  : t("audit.logFail")
              }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logDetailRespCode')">
            {{ detailRow.resp_code }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logDetailGuard')">
            {{ detailRow.guard || "-" }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logColCost')">
            {{ detailRow.cost_ms }} ms
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logColTime')">
            {{ formatDateTime(detailRow.created_at) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logColIp')">
            {{ detailRow.ip || "-" }}
            <span v-if="detailRow.ip_region" class="ip-region">
              · {{ regionText(detailRow.ip_region) }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item :label="t('audit.logDetailBrowser')" :span="2">
            {{ deviceText(detailRow) }}
          </el-descriptions-item>
          <el-descriptions-item
            :label="t('audit.logDetailUserAgent')"
            :span="2"
          >
            <span class="ua-text">{{ detailRow.user_agent || "-" }}</span>
          </el-descriptions-item>
        </el-descriptions>

        <div class="detail-section">
          <div class="detail-section-title">
            {{ t("audit.logDetailRequestUrl") }}
          </div>
          <pre class="code-block">{{ detailRow.method }} {{ requestURL }}</pre>
        </div>

        <div class="detail-section">
          <div class="detail-section-title">
            {{ t("audit.logDetailRequestParams") }}
          </div>
          <pre v-if="requestParams" class="code-block">{{ requestParams }}</pre>
          <div v-else class="detail-empty">
            {{ t("audit.logDetailNoData") }}
          </div>
        </div>

        <div class="detail-section">
          <div class="detail-section-title">
            {{ t("audit.logDetailResponse") }}
          </div>
          <div v-if="responseLegacy" class="detail-hint">
            {{ t("audit.logDetailResponseEmpty") }}
          </div>
          <pre class="code-block">{{ responseParams }}</pre>
        </div>
      </template>
    </el-drawer>
  </PageLayout>
</template>

<style scoped>
.ip-region {
  margin-left: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.detail-heading {
  margin-bottom: 16px;
}

.detail-action {
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.detail-sub {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-top: 8px;
  color: var(--el-text-color-secondary);
}

.detail-path {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  word-break: break-all;
}

.detail-section {
  margin-top: 20px;
}

.detail-section-title {
  margin-bottom: 8px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.detail-hint {
  margin-bottom: 8px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.detail-empty {
  color: var(--el-text-color-placeholder);
}

.code-block {
  max-height: 360px;
  padding: 12px 14px;
  margin: 0;
  overflow: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-primary);
  word-break: break-word;
  white-space: pre-wrap;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

.ua-text {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
</style>
