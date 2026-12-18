<script setup lang="ts">
import { computed, reactive, ref, h } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import { postList, deletePost, type PostItem } from "@/api/post";
import { addDialog } from "@/components/ReDialog";
import { Plus } from "@element-plus/icons-vue";
import PostForm from "./form.vue";

defineOptions({ name: "PostPage" });

const { t, locale } = useI18n();

const query = reactive({ keyword: "" });

// label 存 i18n key,列头模板用 t(col.label) 渲染,语言切换即时生效
const columns = ref<ColumnItem[]>([
  { label: "permission.postCode", prop: "code", width: 160, hide: false },
  { label: "permission.postName", prop: "name", minWidth: 160, hide: false },
  {
    label: "permission.postSort",
    prop: "sort",
    width: 80,
    align: "center",
    hide: false
  },
  {
    label: "common.status",
    prop: "status",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "common.remark",
    prop: "remark",
    minWidth: 160,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "common.createTime",
    prop: "created_at",
    width: 170,
    align: "center",
    hide: false
  },
  {
    label: "common.action",
    prop: "action",
    minWidth: 170,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["status", "action"]);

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
  useTablePage<PostItem>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.keyword) params.keyword = query.keyword;
      const res: any = await postList(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("permission.postLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("permission.postLoadFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.keyword = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

const openForm = (row?: any) => {
  let submitHandler: (() => Promise<boolean>) | null = null;
  addDialog({
    title: row ? t("permission.postEditDialog") : t("permission.postAddDialog"),
    width: "520px",
    props: {
      rowData: row || null,
      onSubmit: (h: () => Promise<boolean>) => {
        submitHandler = h;
      }
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(PostForm, options.props),
    beforeSure: async (done, { closeLoading }) => {
      if (submitHandler && (await submitHandler())) {
        done();
      } else {
        closeLoading();
      }
    },
    closeCallBack: ({ args }) => {
      if (args?.command === "sure") paginationRef.value?.refresh();
    }
  });
};

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("permission.postConfirmDelete", { name: row.name, code: row.code }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await deletePost(row.id);
    if (isOk(res)) {
      ElMessage.success(t("common.deleteSuccess"));
      paginationRef.value?.refresh();
    } else {
      ElMessage.error(errText(res, t("common.deleteFail")));
    }
  });
};
</script>

<template>
  <PageLayout
    :title="t('permission.postPageTitle')"
    :desc="t('permission.postPageDesc')"
  >
    <template #filter>
      <el-form
        inline
        size="default"
        :model="query"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('permission.postKeyword')">
          <el-input
            v-model="query.keyword"
            :placeholder="t('permission.postCodePl')"
            clearable
            @keyup.enter="handleSearch"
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
      :title="t('permission.postListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'permission:post:create'"
          type="primary"
          :icon="Plus"
          @click="openForm()"
          >{{ t("permission.postAddDialog") }}</el-button
        >
      </template>

      <template #status="{ row }">
        <el-tag
          effect="dark"
          :type="row.status === 'Y' ? 'success' : 'danger'"
          >{{
            row.status === "Y" ? t("common.enabled") : t("common.disabled")
          }}</el-tag
        >
      </template>
      <template #action="{ row }">
        <el-link
          v-auth="'permission:post:update'"
          type="primary"
          underline="never"
          @click="openForm(row)"
          >{{ t("common.edit") }}</el-link
        >
        <el-divider direction="vertical" />
        <el-link
          v-auth="'permission:post:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(row)"
          >{{ t("common.delete") }}</el-link
        >
      </template>
      <template #empty>
        <el-empty :description="t('permission.postEmpty')" :image-size="80" />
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
