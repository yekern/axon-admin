<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useI18n } from "vue-i18n";
import { Plus } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import {
  cronTaskDelete,
  cronTaskPage,
  cronTaskRun,
  cronTaskToggle,
  type CronTaskItem
} from "@/api/cron";
import TaskFormDialog from "./components/TaskFormDialog.vue";

defineOptions({ name: "CronTaskPage" });

const { t, locale } = useI18n();

const query = reactive({ name: "", executor: "", status: "" });

const columns = ref<ColumnItem[]>([
  { label: "cron.taskName", prop: "name", minWidth: 160, hide: false },
  {
    label: "cron.taskType",
    prop: "executor",
    minWidth: 110,
    align: "center",
    hide: false
  },
  { label: "cron.colTarget", prop: "target", minWidth: 200, hide: false },
  {
    label: "cron.colExpression",
    prop: "expression",
    minWidth: 170,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "cron.colNextRun",
    prop: "next_run_at",
    minWidth: 170,
    align: "center",
    hide: false
  },
  {
    label: "cron.colLastRun",
    prop: "last_run_at",
    minWidth: 170,
    align: "center",
    hide: false
  },
  {
    label: "cron.colResult",
    prop: "last_result",
    minWidth: 100,
    align: "center",
    hide: false
  },
  {
    label: "common.status",
    prop: "status",
    minWidth: 100,
    align: "center",
    hide: false
  },
  {
    label: "common.action",
    prop: "action",
    minWidth: 260,
    align: "center",
    fixed: "right",
    hide: false
  },
  {
    label: "cron.colError",
    prop: "last_error",
    minWidth: 150,
    hide: false,
    showOverflowTooltip: true
  }
]);

const SLOT_PROPS = new Set([
  "executor",
  "target",
  "expression",
  "last_result",
  "status",
  "action"
]);

const FORMATTERS: Record<string, (row: any) => string> = {
  next_run_at: row => (row.next_run_at ? formatDateTime(row.next_run_at) : "-"),
  last_run_at: row => (row.last_run_at ? formatDateTime(row.last_run_at) : "-")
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

// ==================== 弹窗状态 ====================

const dialogVisible = ref(false);
/** 编辑对象;null = 新增 */
const editingTask = ref<CronTaskItem | null>(null);

const openCreate = () => {
  editingTask.value = null;
  dialogVisible.value = true;
};
const openEdit = (row: any) => {
  editingTask.value = row;
  dialogVisible.value = true;
};

// ==================== 执行/启停/删除 ====================

const actioning = ref(false);
const handleRun = async (row: any) => {
  if (actioning.value) return;
  actioning.value = true;
  try {
    const res = await cronTaskRun(row.id);
    if (isOk(res)) {
      ElMessage.success(t("cron.taskRunMsg"));
    } else {
      ElMessage.error(errText(res, t("cron.taskRunFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("cron.taskRunFail")));
  } finally {
    actioning.value = false;
  }
};

const handleToggle = async (row: any) => {
  const target = row.status === "Y" ? "N" : "Y";
  const res = await cronTaskToggle(row.id, target);
  if (isOk(res)) {
    ElMessage.success(
      target === "Y" ? t("cron.taskEnabledMsg") : t("cron.taskDisabledMsg")
    );
    handleRefresh();
  } else {
    ElMessage.error(errText(res, t("common.opFail")));
  }
};

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("cron.taskConfirmDelete", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  )
    .then(async () => {
      const res = await cronTaskDelete(row.id);
      if (isOk(res)) {
        ElMessage.success(t("common.deleteSuccess"));
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<CronTaskItem>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.name) params.name = query.name;
      if (query.executor) params.executor = query.executor;
      if (query.status) params.status = query.status;
      const res: any = await cronTaskPage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("cron.taskLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("cron.taskLoadFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.name = "";
  query.executor = "";
  query.status = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();
</script>

<template>
  <PageLayout :title="t('cron.taskTitle')" :desc="t('cron.taskDesc')">
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('cron.taskName')">
          <el-input
            v-model="query.name"
            :placeholder="t('cron.taskPlName')"
            clearable
            style="width: 180px"
            @clear="handleSearch"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('cron.taskType')">
          <el-select
            v-model="query.executor"
            :placeholder="t('common.all')"
            clearable
            style="width: 140px"
            @change="handleSearch"
          >
            <el-option :label="t('cron.executorHttp')" value="http" />
            <el-option :label="t('cron.executorInternal')" value="internal" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('common.status')">
          <el-select
            v-model="query.status"
            :placeholder="t('common.all')"
            clearable
            style="width: 110px"
            @change="handleSearch"
          >
            <el-option :label="t('common.enabled')" value="Y" />
            <el-option :label="t('common.disabled')" value="N" />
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
      :title="t('cron.taskListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'cron:task:add'"
          type="primary"
          :icon="Plus"
          @click="openCreate"
          >{{ t("cron.taskAdd") }}</el-button
        >
      </template>

      <template #executor="{ row }">
        <el-tag :type="row.executor === 'http' ? 'primary' : 'warning'">
          {{
            row.executor === "http"
              ? t("cron.executorHttp")
              : t("cron.executorInternal")
          }}
        </el-tag>
      </template>
      <template #target="{ row }">
        <span v-if="row.executor === 'http'" class="target-text">
          {{ row.method }} {{ row.target_url }}
        </span>
        <el-tag v-else effect="plain">{{ row.action }}</el-tag>
      </template>
      <template #expression="{ row }">
        <code class="expr-text">{{ row.expression }}</code>
      </template>
      <template #last_result="{ row }">
        <el-tag
          v-if="row.last_result === 'success'"
          type="success"
          effect="dark"
          >{{ t("cron.resultSuccess") }}</el-tag
        >
        <el-tag v-else-if="row.last_result === 'fail'" type="danger">{{
          t("cron.resultFail")
        }}</el-tag>
        <el-tag v-else-if="row.last_result === 'skip'" type="warning">{{
          t("cron.resultSkip")
        }}</el-tag>
        <span v-else>-</span>
      </template>
      <template #status="{ row }">
        <el-tag :type="row.status === 'Y' ? 'success' : 'danger'">{{
          row.status === "Y" ? t("common.enabled") : t("common.disabled")
        }}</el-tag>
      </template>
      <template #action="{ row }">
        <div class="row-actions">
          <el-link
            v-auth="'cron:task:run'"
            type="primary"
            underline="never"
            @click="handleRun(row)"
            >{{ t("cron.taskRunBtn") }}</el-link
          >
          <el-divider direction="vertical" />
          <el-link
            v-auth="'cron:task:toggle'"
            type="primary"
            underline="never"
            @click="handleToggle(row)"
            >{{
              row.status === "Y" ? t("common.disabled") : t("common.enabled")
            }}</el-link
          >
          <el-divider direction="vertical" />
          <el-link
            v-auth="'cron:task:edit'"
            type="primary"
            underline="never"
            @click="openEdit(row)"
            >{{ t("common.edit") }}</el-link
          >
          <el-divider direction="vertical" />
          <el-link
            v-auth="'cron:task:delete'"
            type="danger"
            underline="never"
            @click="handleDelete(row)"
            >{{ t("common.delete") }}</el-link
          >
        </div>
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

    <!-- 新增/编辑弹窗(表单与周期档位逻辑独立维护) -->
    <TaskFormDialog
      v-model="dialogVisible"
      :task="editingTask"
      @success="handleRefresh"
    />
  </PageLayout>
</template>

<style scoped>
.target-text {
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.expr-text {
  padding: 2px 6px;
  font-family: Menlo, Consolas, monospace;
  font-size: 12px;
  background: var(--el-fill-color-light);
  border-radius: var(--axon-radius-xs, 6px);
}

/* 操作列强制单行(列被压缩时不折行堆叠) */
.row-actions {
  display: flex;
  align-items: center;
  white-space: nowrap;
}
</style>
