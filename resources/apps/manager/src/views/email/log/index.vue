<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import { channelList, logPage } from "@/api/email";
import type { EmailChannelItem, EmailLogItem } from "@/api/email";

defineOptions({ name: "EmailLogPage" });

const { t, locale } = useI18n();

const query = reactive({ channel_id: "", scene: "", to_email: "" });
const channelOptions = ref<EmailChannelItem[]>([]);

const columns = ref<ColumnItem[]>([
  { label: "email.time", prop: "created_at", width: 180, hide: false },
  { label: "email.channel", prop: "channel_name", minWidth: 130, hide: false },
  {
    label: "email.provider",
    prop: "provider_name",
    width: 100,
    align: "center",
    hide: false
  },
  { label: "email.scene", prop: "scene", minWidth: 120, hide: false },
  { label: "email.toEmail", prop: "to_email", minWidth: 180, hide: false },
  {
    label: "email.subject",
    prop: "subject",
    minWidth: 220,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "email.params",
    prop: "params_json",
    minWidth: 150,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "common.status",
    prop: "success",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "email.messageId",
    prop: "message_id",
    minWidth: 220,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "email.failReason",
    prop: "error_msg",
    minWidth: 180,
    showOverflowTooltip: true,
    hide: false
  }
]);

const SLOT_PROPS = new Set(["success"]);

const FORMATTERS: Record<string, (row: any) => string> = {
  created_at: row => formatDateTime(row.created_at),
  error_msg: row => row.error_msg || "-",
  message_id: row => row.message_id || "-"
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

const fetchChannelOptions = async () => {
  const res = await channelList();
  if (isOk(res)) {
    channelOptions.value = res.data || [];
  }
};

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<EmailLogItem>(async ({ page, pageSize }) => {
    try {
      const params: {
        page: number;
        page_size: number;
        channel_id?: string;
        scene?: string;
        to_email?: string;
      } = { page, page_size: pageSize };
      if (query.channel_id) params.channel_id = query.channel_id;
      if (query.scene) params.scene = query.scene;
      if (query.to_email) params.to_email = query.to_email;
      const res = await logPage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("email.logLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("email.logLoadFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.channel_id = "";
  query.scene = "";
  query.to_email = "";
  refreshToFirst();
};
const handleRefresh = () => paginationRef.value?.refresh();

onMounted(fetchChannelOptions);
</script>

<template>
  <PageLayout :title="t('email.logPageTitle')" :desc="t('email.logPageDesc')">
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('email.channel')">
          <el-select
            v-model="query.channel_id"
            :placeholder="t('email.allChannel')"
            clearable
            style="width: 200px"
          >
            <el-option
              v-for="option in channelOptions"
              :key="option.id"
              :label="`${option.name}（${option.provider_name}）`"
              :value="option.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('email.scene')">
          <el-input
            v-model="query.scene"
            :placeholder="t('email.plSceneIdentifier')"
            clearable
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('email.toEmail')">
          <el-input
            v-model="query.to_email"
            :placeholder="t('email.tplPlTestEmail')"
            clearable
            @clear="handleSearch"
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
      :title="t('email.logListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #success="{ row }">
        <el-tag
          effect="dark"
          :type="row.success === 'Y' ? 'success' : 'danger'"
        >
          {{ row.success === "Y" ? t("email.success") : t("email.fail") }}
        </el-tag>
      </template>
      <template #empty>
        <el-empty :description="t('email.noData')" :image-size="80" />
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
