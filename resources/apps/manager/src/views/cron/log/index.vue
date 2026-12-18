<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import { cronLogPage, type CronLogItem } from "@/api/cron";

defineOptions({ name: "CronLogPage" });

const { t, locale } = useI18n();

const query = reactive({ task_name: "", status: "" });

const columns = ref<ColumnItem[]>([
  {
    label: "cron.colStartAt",
    prop: "started_at",
    minWidth: 170,
    align: "center",
    hide: false
  },
  { label: "cron.colTask", prop: "task_name", minWidth: 140, hide: false },
  {
    label: "cron.colTrace",
    prop: "trace_id",
    minWidth: 140,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "cron.colTrigger",
    prop: "trigger_type",
    minWidth: 120,
    align: "center",
    hide: false
  },
  {
    label: "cron.colResult",
    prop: "status",
    minWidth: 110,
    align: "center",
    hide: false
  },
  {
    label: "cron.colHttp",
    prop: "http_code",
    minWidth: 90,
    align: "center",
    hide: false
  },
  {
    label: "cron.colCost",
    prop: "cost_ms",
    minWidth: 90,
    align: "center",
    hide: false
  },
  {
    label: "cron.colError",
    prop: "error",
    minWidth: 180,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "cron.colEndAt",
    prop: "finished_at",
    minWidth: 170,
    align: "center",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["trigger_type", "status"]);

const FORMATTERS: Record<string, (row: any) => string> = {
  started_at: row => formatDateTime(row.started_at),
  finished_at: row => formatDateTime(row.finished_at),
  http_code: row => row.http_code || "-",
  cost_ms: row => `${row.cost_ms} ms`,
  trace_id: row => row.trace_id || "-"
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
  useTablePage<CronLogItem>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.task_name) params.task_name = query.task_name;
      if (query.status) params.status = query.status;
      const res: any = await cronLogPage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("cron.logLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("cron.logLoadFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.task_name = "";
  query.status = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();
</script>

<template>
  <PageLayout :title="t('cron.logTitle')" :desc="t('cron.logDesc')">
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('cron.taskName')">
          <el-input
            v-model="query.task_name"
            :placeholder="t('cron.logPlTaskName')"
            clearable
            style="width: 180px"
            @keyup.enter="handleSearch"
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('cron.colResult')">
          <el-select
            v-model="query.status"
            :placeholder="t('common.all')"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option :label="t('cron.resultSuccess')" value="success" />
            <el-option :label="t('cron.resultFail')" value="fail" />
            <el-option :label="t('cron.resultSkip')" value="skip" />
          </el-select>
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
      :title="t('cron.logListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #trigger_type="{ row }">
        <el-tag :type="row.trigger_type === 'manual' ? 'warning' : 'info'">{{
          row.trigger_type === "manual"
            ? t("cron.triggerManual")
            : t("cron.triggerSchedule")
        }}</el-tag>
      </template>
      <template #status="{ row }">
        <el-tag
          :type="
            row.status === 'success'
              ? 'success'
              : row.status === 'fail'
                ? 'danger'
                : 'warning'
          "
          effect="dark"
          >{{
            row.status === "success"
              ? t("cron.resultSuccess")
              : row.status === "fail"
                ? t("cron.resultFail")
                : t("cron.resultSkip")
          }}</el-tag
        >
      </template>
      <template #empty>
        <el-empty :description="t('cron.noData')" :image-size="80" />
      </template>
    </PureDataTable>

    <div style="display: flex; justify-content: flex-end; margin-top: 16px">
      <RePagination
        ref="paginationRef"
        :total="total"
        :fetch-data="fetchList"
      />
    </div>
  </PageLayout>
</template>
