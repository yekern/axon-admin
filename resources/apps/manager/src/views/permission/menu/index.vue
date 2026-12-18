<script setup lang="ts">
import { getMenuList, deleteMenu } from "@/api/menu";
import { onMounted, ref, h } from "vue";
import { addDialog } from "@/components/ReDialog";
import { IconifyIconOnline } from "@/components/ReIcon";
import MenuEdit from "./edit.vue";
import { ElMessageBox, ElMessage } from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import { useI18n } from "vue-i18n";
import { type ColumnItem } from "@/types/table";
import { errText, isOk } from "@/utils/result";
import { i18nText } from "@/utils/i18nText";

defineOptions({ name: "MenuPage" });

const { t } = useI18n();

const tableData = ref([]);
let submitHandler: (() => Promise<boolean>) | null = null;

// label 存 i18n key,列头模板用 t(col.label) 渲染,语言切换即时生效
const columns = ref<ColumnItem[]>([
  {
    label: "permission.menuTitle",
    prop: "title",
    minWidth: 180,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "permission.menuName",
    prop: "name",
    minWidth: 150,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "permission.menuType",
    prop: "type",
    minWidth: 110,
    align: "center",
    hide: false
  },
  {
    label: "permission.menuIcon",
    prop: "icon",
    minWidth: 110,
    align: "center",
    hide: false
  },
  {
    label: "permission.menuPath",
    prop: "path",
    minWidth: 150,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "permission.menuComponent",
    prop: "component",
    minWidth: 180,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "permission.menuSort",
    prop: "sort",
    width: 80,
    align: "center",
    hide: false
  },
  {
    label: "permission.menuVisible",
    prop: "is_visible",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "permission.menuEnabled",
    prop: "status",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "common.action",
    prop: "action",
    width: 180,
    fixed: "right",
    hide: false
  }
]);

const fetchMenuList = async () => {
  const res = await getMenuList();
  if (isOk(res)) {
    const data = res.data || [];
    const hasChildrenField = data.some(
      (item: any) => item.children !== undefined
    );
    tableData.value = hasChildrenField
      ? data
      : data.map((item: any) => ({
          ...item,
          hasChildren: item.hasChildren ?? false,
          children: undefined
        }));
  }
};

const handleRefresh = () => fetchMenuList();

const openEditDialog = (row?: any) => {
  submitHandler = null;
  addDialog({
    title: row ? t("permission.menuEditDialog") : t("permission.menuAddDialog"),
    width: "600px",
    props: {
      rowData: row || null,
      pid: row ? row.pid : "0",
      menuOptions: tableData.value,
      onSubmit: (h: () => Promise<boolean>) => {
        submitHandler = h;
      }
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(MenuEdit, options.props),
    beforeSure: async (done, { closeLoading }) => {
      if (submitHandler && (await submitHandler())) {
        done();
      } else {
        closeLoading();
      }
    },
    closeCallBack: ({ args }) => {
      if (args?.command === "sure") fetchMenuList();
    }
  });
};

const handleAdd = () => openEditDialog();
const handleEdit = (row: any) => openEditDialog(row);
const handleDelete = (row: any) => {
  ElMessageBox.confirm(t("permission.menuConfirmDelete"), t("common.hint"), {
    confirmButtonText: t("common.confirm"),
    cancelButtonText: t("common.cancel"),
    type: "warning"
  }).then(async () => {
    const res: any = await deleteMenu(row.id);
    if (isOk(res)) {
      ElMessage.success(t("common.deleteSuccess"));
      fetchMenuList();
    } else {
      ElMessage.error(errText(res, t("common.deleteFail")));
    }
  });
};

onMounted(async () => {
  await fetchMenuList();
});
</script>

<template>
  <PageLayout
    :title="t('permission.menuPageTitle')"
    :desc="t('permission.menuPageDesc')"
  >
    <TableBar :title="t('permission.menuListTitle')" @refresh="handleRefresh">
      <template #buttons>
        <el-button
          v-auth="'permission:menu:add'"
          type="primary"
          :icon="Plus"
          @click="handleAdd"
          >{{ t("common.add") }}</el-button
        >
      </template>

      <DataTable
        :data="tableData"
        row-key="id"
        :indent="20"
        size="default"
        :empty-text="t('permission.menuNoData')"
        :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
      >
        <template v-for="(col, index) in columns" :key="index">
          <el-table-column
            v-if="!col.hide"
            :prop="col.prop"
            :label="t(col.label)"
            :width="col.width"
            :min-width="col.minWidth"
            :align="col.align"
            :fixed="col.fixed"
            :show-overflow-tooltip="col.showOverflowTooltip"
          >
            <template v-if="col.prop === 'title'" #default="{ row }">
              {{ i18nText(row.title_i18n, row.title) }}
            </template>
            <template v-else-if="col.prop === 'type'" #default="{ row }">
              <el-tag
                effect="dark"
                :type="
                  row.type === 0
                    ? 'primary'
                    : row.type === 1
                      ? 'success'
                      : 'danger'
                "
                >{{
                  row.type === 0
                    ? t("permission.menuTypeDir")
                    : row.type === 1
                      ? t("permission.menuTypeItem")
                      : t("permission.menuTypeBtn")
                }}</el-tag
              >
            </template>
            <template v-else-if="col.prop === 'icon'" #default="{ row }">
              <el-icon v-if="row.icon"
                ><IconifyIconOnline :icon="row.icon" width="48" height="48"
              /></el-icon>
              <span v-else>--</span>
            </template>
            <template v-else-if="col.prop === 'is_visible'" #default="{ row }">
              <el-tag
                effect="dark"
                :type="row.is_visible === 'Y' ? 'success' : 'danger'"
                >{{
                  row.is_visible === "Y"
                    ? t("permission.menuYes")
                    : t("permission.menuNo")
                }}</el-tag
              >
            </template>
            <template v-else-if="col.prop === 'status'" #default="{ row }">
              <el-tag
                effect="dark"
                :type="row.status === 'Y' ? 'success' : 'danger'"
                >{{
                  row.status === "Y"
                    ? t("permission.menuYes")
                    : t("permission.menuNo")
                }}</el-tag
              >
            </template>
            <template v-else-if="col.prop === 'action'" #default="{ row }">
              <el-link
                v-auth="'permission:menu:edit'"
                type="primary"
                underline="never"
                @click="handleEdit(row)"
                >{{ t("common.edit") }}</el-link
              >
              <el-divider direction="vertical" />
              <el-link
                v-auth="'permission:menu:del'"
                type="danger"
                underline="never"
                @click="handleDelete(row)"
                >{{ t("common.delete") }}</el-link
              >
            </template>
          </el-table-column>
        </template>
      </DataTable>
    </TableBar>
  </PageLayout>
</template>
