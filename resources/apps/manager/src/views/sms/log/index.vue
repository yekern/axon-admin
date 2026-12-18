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
import { channelList, logPage } from "@/api/sms";

defineOptions({ name: "SmsLogPage" });

const { t, locale } = useI18n();

const query = reactive({ channel_id: "", scene: "", phone: "" });
const channelOptions = ref<any[]>([]);

const columns = ref<ColumnItem[]>([
  { label: "sms.time", prop: "created_at", width: 180, hide: false },
  { label: "sms.channel", prop: "channel_name", minWidth: 120, hide: false },
  {
    label: "sms.provider",
    prop: "provider_name",
    minWidth: 100,
    align: "center",
    hide: false
  },
  { label: "sms.scene", prop: "scene", minWidth: 110, hide: false },
  { label: "sms.phone", prop: "phone", width: 130, hide: false },
  { label: "sms.templateId", prop: "template_id", minWidth: 140, hide: false },
  {
    label: "sms.params",
    prop: "params_json",
    minWidth: 140,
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
    label: "sms.failReason",
    prop: "error_msg",
    minWidth: 180,
    showOverflowTooltip: true,
    hide: false
  },
  { label: "sms.bizId", prop: "biz_id", minWidth: 150, hide: false }
]);

const SLOT_PROPS = new Set(["success"]);

const FORMATTERS: Record<string, (row: any) => string> = {
  created_at: row => formatDateTime(row.created_at),
  error_msg: row => row.error_msg || "-",
  biz_id: row => row.biz_id || "-"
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
  const res: any = await channelList();
  if (isOk(res)) {
    channelOptions.value = (res.data || []).map((item: any) => ({
      ...item,
      optionLabel: `${item.name}（${item.provider_name}）`
    }));
  }
};

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<any>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.channel_id) params.channel_id = query.channel_id;
      if (query.scene) params.scene = query.scene;
      if (query.phone) params.phone = query.phone;
      const res: any = await logPage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("sms.logLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("sms.logLoadFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.channel_id = "";
  query.scene = "";
  query.phone = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

onMounted(fetchChannelOptions);
</script>

<template>
  <PageLayout :title="t('sms.logPageTitle')" :desc="t('sms.logPageDesc')">
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('sms.channel')">
          <el-select
            v-model="query.channel_id"
            :placeholder="t('sms.allChannel')"
            clearable
            style="width: 200px"
          >
            <el-option
              v-for="option in channelOptions"
              :key="option.id"
              :label="option.optionLabel"
              :value="option.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('sms.scene')">
          <el-input
            v-model="query.scene"
            :placeholder="t('sms.plSceneIdentifier')"
            clearable
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('sms.phone')">
          <el-input
            v-model="query.phone"
            :placeholder="t('sms.plPhone')"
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
      :title="t('sms.logListTitle')"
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
          {{ row.success === "Y" ? t("sms.success") : t("sms.fail") }}
        </el-tag>
      </template>
      <template #empty>
        <el-empty :description="t('sms.noData')" :image-size="80" />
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
