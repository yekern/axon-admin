<script setup lang="ts">
import { computed, reactive, ref } from "vue";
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
import { auditLogPage, type AuditLogItem } from "@/api/audit";

defineOptions({ name: "LoginLogPage" });

const { t, te, locale } = useI18n();

/** 登录日志 = 审计数据按登录路径过滤(module=auth + path 精确,成功/失败全量) */
const LOGIN_PATH = "/admin/api/auth/login";

/** 内网来源占位归属地（后端 iptools.LanProvince）；展示走词表 */
const LAN_REGION = "局域网";

/** IP 归属地展示（仅特殊值「局域网」走词表，地名原样） */
const regionText = (region: string) =>
  region === LAN_REGION ? t("audit.regionLan") : region;

/** 浏览器/设备展示（如 "Chrome 152 · macOS"；未识别回退 UA 原样/tooltip） */
const deviceText = (row: AuditLogItem) =>
  [row.browser, row.os].filter(Boolean).join(" · ");

/** 错误码文案（命中错误表 err.<code>，未命中显示码本身） */
const errName = (code: number) => {
  const key = `err.${code}`;
  return te(key) ? t(key) : String(code);
};

const timeRange = ref<[number, number] | null>(null);
const query = reactive({
  username: "",
  success: ""
});

const columns = ref<ColumnItem[]>([
  {
    label: "audit.loginColTime",
    prop: "created_at",
    width: 170,
    align: "center",
    hide: false
  },
  {
    label: "audit.loginColUsername",
    prop: "username",
    width: 140,
    align: "center",
    hide: false
  },
  {
    label: "audit.loginColResult",
    prop: "success",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "audit.loginColErrorCode",
    prop: "resp_code",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "audit.loginColIp",
    prop: "ip",
    minWidth: 210,
    align: "center",
    hide: false
  },
  {
    label: "audit.loginColUa",
    prop: "user_agent",
    minWidth: 220,
    hide: false
  },
  {
    label: "audit.loginColCost",
    prop: "cost_ms",
    minWidth: 100,
    align: "center",
    hide: false
  }
]);

/** 需要自定义插槽渲染的列(其余列走 formatter/原文) */
const SLOT_PROPS = new Set(["success", "resp_code", "ip", "user_agent"]);

/** 简单文本列的格式化 */
const FORMATTERS: Record<string, (row: any) => string> = {
  created_at: row => formatDateTime(row.created_at)
};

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
      const params: any = {
        page,
        page_size: pageSize,
        module: "auth",
        path: LOGIN_PATH
      };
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
      ElMessage.error(errText(res, t("audit.loginLoadListFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("audit.loginLoadListFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.username = "";
  query.success = "";
  timeRange.value = null;
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

/** 导出参数与列表同口径(后端强制限定登录路径) */
const buildExportParams = () => {
  const params: any = {};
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
      "audit/log/login/export",
      buildExportParams(),
      "登录日志.xlsx"
    );
  } finally {
    exporting.value = false;
  }
};
</script>

<template>
  <PageLayout
    :title="t('audit.loginPageTitle')"
    :desc="t('audit.loginPageDesc')"
  >
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('audit.loginColUsername')">
          <el-input
            v-model="query.username"
            :placeholder="t('audit.loginPlUsername')"
            clearable
            @keyup.enter="handleSearch"
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('audit.loginColResult')">
          <el-select
            v-model="query.success"
            :placeholder="t('common.all')"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option :label="t('audit.loginSuccess')" value="Y" />
            <el-option :label="t('audit.loginFail')" value="N" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('audit.loginColTime')">
          <el-date-picker
            v-model="timeRange"
            type="datetimerange"
            :start-placeholder="t('audit.loginStartTime')"
            :end-placeholder="t('audit.loginEndTime')"
            style="width: 360px"
            value-format="x"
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
      :title="t('audit.loginListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'audit:login:export'"
          :icon="Download"
          :loading="exporting"
          @click="handleExport"
        >
          {{ t("common.export") }}
        </el-button>
      </template>
      <template #success="{ row }">
        <el-tag
          effect="dark"
          :type="row.success === 'Y' ? 'success' : 'danger'"
          >{{
            row.success === "Y" ? t("audit.loginSuccess") : t("audit.loginFail")
          }}</el-tag
        >
      </template>
      <template #resp_code="{ row }">
        <el-tooltip
          v-if="row.success !== 'Y' && row.resp_code"
          :content="errName(row.resp_code)"
          placement="top"
        >
          <el-tag type="info" effect="plain" size="small">{{
            row.resp_code
          }}</el-tag>
        </el-tooltip>
        <span v-else>-</span>
      </template>
      <template #ip="{ row }">
        <span class="ip-cell">
          <span>{{ row.ip || "-" }}</span>
          <span v-if="row.ip_region" class="ip-region"
            >· {{ regionText(row.ip_region) }}</span
          >
        </span>
      </template>
      <template #user_agent="{ row }">
        <el-tooltip
          v-if="row.user_agent"
          :content="row.user_agent"
          placement="top"
          :show-after="200"
        >
          <span class="device-cell">{{
            deviceText(row as AuditLogItem) || t("audit.loginUaUnknown")
          }}</span>
        </el-tooltip>
        <span v-else>-</span>
      </template>
      <template #empty>
        <el-empty :description="t('audit.loginNoData')" :image-size="80" />
      </template>
    </PureDataTable>

    <div style="display: flex; justify-content: flex-end; margin-top: 16px">
      <RePagination
        ref="paginationRef"
        v-model:data="tableData"
        v-model:total="total"
        :fetch-data="fetchList"
      />
    </div>
  </PageLayout>
</template>

<style scoped>
.ip-cell {
  white-space: nowrap;
}

.ip-region {
  margin-left: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.device-cell {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
