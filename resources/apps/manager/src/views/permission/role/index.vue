<script setup lang="ts">
import { getRoleList, deleteRole } from "@/api/role";
import { RePagination } from "@/components/RePagination";
import { computed, ref, h, reactive } from "vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { formatDateTime } from "@/utils/formatTime";
import { addDialog } from "@/components/ReDialog";
import RoleForm from "./form.vue";
import RolePermissionForm from "./permission.vue";
import { ElMessageBox, ElMessage } from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({ name: "RolePage" });

const { t, locale } = useI18n();

const query = reactive({ name: "" });

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<any>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.name) params.name = query.name;
      const res: any = await getRoleList(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("permission.roleLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("permission.roleLoadFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.name = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

const drawerVisible = ref(false);
const drawerLoading = ref(false);
const currentRoleForPermission = ref<any>(null);
const permissionFormRef = ref();

// label 存 i18n key,列头模板用 t(col.label) 渲染,语言切换即时生效
const columns = ref<ColumnItem[]>([
  { label: "permission.roleName", prop: "name", hide: false },
  { label: "permission.roleKey", prop: "key", hide: false },
  {
    label: "permission.roleStatus",
    prop: "status",
    minWidth: 120,
    hide: false
  },
  {
    label: "permission.roleDesc",
    prop: "remark",
    showOverflowTooltip: true,
    hide: false
  },
  { label: "common.createTime", prop: "created_at", width: 180, hide: false },
  { label: "common.updateTime", prop: "updated_at", width: 180, hide: false },
  {
    label: "common.action",
    prop: "action",
    width: 260,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["status", "action"]);

const FORMATTERS: Record<string, (row: any) => string> = {
  created_at: row => formatDateTime(row.created_at),
  updated_at: row => formatDateTime(row.updated_at)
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

const handleAdd = () => openAddDialog();

const openAddDialog = (row?: any) => {
  let submitHandler: (() => Promise<boolean>) | null = null;
  addDialog({
    title: row ? t("permission.roleEditDialog") : t("permission.roleAddDialog"),
    width: "600px",
    props: {
      rowData: row || null,
      onSubmit: (h: () => Promise<boolean>) => {
        submitHandler = h;
      }
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(RoleForm, options.props),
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

const handleAssignPermission = (row: any) => {
  currentRoleForPermission.value = row;
  drawerVisible.value = true;
};
const handleEdit = (row: any) => openAddDialog(row);
const handleDelete = (row: any) => {
  ElMessageBox.confirm(t("permission.roleConfirmDelete"), t("common.hint"), {
    confirmButtonText: t("common.confirm"),
    cancelButtonText: t("common.cancel")
  }).then(async () => {
    const res: any = await deleteRole(row.id);
    isOk(res)
      ? ElMessage.success(t("common.deleteSuccess"))
      : ElMessage.error(errText(res, t("common.deleteFail")));
    paginationRef.value?.refresh();
  });
};

const handleDrawerSubmit = async () => {
	if (!permissionFormRef.value) return;
	drawerLoading.value = true;
	try {
		if (await permissionFormRef.value.submit()) {
			drawerVisible.value = false;
			paginationRef.value?.refresh();
		}
	} catch (error) {
		ElMessage.error(errorMessage(error, t("common.opFail")));
	} finally {
		drawerLoading.value = false;
	}
};
const handleDrawerClose = () => {
  drawerVisible.value = false;
  currentRoleForPermission.value = null;
};
</script>

<template>
  <PageLayout
    :title="t('permission.rolePageTitle')"
    :desc="t('permission.rolePageDesc')"
  >
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('permission.roleName')">
          <el-input
            v-model="query.name"
            :placeholder="t('permission.roleNamePl')"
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
      :title="t('permission.roleListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'permission:role:add'"
          type="primary"
          :icon="Plus"
          @click="handleAdd"
          >{{ t("common.add") }}</el-button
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
          v-auth="'permission:role:assignPermission'"
          type="primary"
          underline="never"
          @click="handleAssignPermission(row)"
          >{{ t("permission.roleAssignPermission") }}</el-link
        >
        <el-divider direction="vertical" />
        <el-link
          v-auth="'permission:role:edit'"
          type="primary"
          underline="never"
          @click="handleEdit(row)"
          >{{ t("common.edit") }}</el-link
        >
        <el-divider direction="vertical" />
        <el-link
          v-auth="'permission:role:delete'"
          type="danger"
          underline="never"
          :disabled="row.key === 'admin'"
          @click="handleDelete(row)"
          >{{ t("common.delete") }}</el-link
        >
      </template>
      <template #empty>
        <el-empty :description="t('permission.roleEmpty')" :image-size="80" />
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

    <el-drawer
      v-model="drawerVisible"
      :title="t('permission.roleAssignPermission')"
      direction="rtl"
      size="520px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <RolePermissionForm
        v-if="currentRoleForPermission"
        ref="permissionFormRef"
        :row-data="currentRoleForPermission"
      />
      <template #footer>
        <div class="drawer-footer">
          <el-button @click="handleDrawerClose">{{
            t("common.cancel")
          }}</el-button>
          <el-button
            type="primary"
            :loading="drawerLoading"
            @click="handleDrawerSubmit"
            >{{ t("common.confirm") }}</el-button
          >
        </div>
      </template>
    </el-drawer>
  </PageLayout>
</template>

<style scoped>
.drawer-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}
</style>
