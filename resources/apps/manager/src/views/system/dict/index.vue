<script setup lang="ts">
import { ref, reactive, computed, h, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useI18n } from "vue-i18n";
import { Plus, RefreshRight, Search } from "@element-plus/icons-vue";
import {
  getDictTypeList,
  deleteDictType,
  getDictItemList,
  deleteDictItem,
  dictItemTemplateUrl,
  dictItemImportUrl
} from "@/api/dict";
import { RePagination } from "@/components/RePagination";
import { addDialog } from "@/components/ReDialog";
import { useTablePage } from "@/hooks/useTablePage";
import { errText, errorMessage, isOk } from "@/utils/result";
import { formatDateTime } from "@/utils/formatTime";
import { i18nText } from "@/utils/i18nText";
import ImportDialog from "@/components/ImportDialog.vue";
import TypeForm from "./type-form.vue";
import ItemForm from "./item-form.vue";

defineOptions({ name: "DictPage" });

const { t } = useI18n();

// ============ 左侧:字典类型 ============
const typeKeyword = ref("");
const types = ref<any[]>([]);
const typesLoading = ref(false);
const currentType = ref<any>(null);

const typeName = (row: any) =>
  i18nText(row?.name_i18n, row?.name) || row?.type_key || "";
const hasTypeName = (row: any) => !!i18nText(row?.name_i18n, row?.name);
const typePage = ref(1);
const typePageSize = ref(20);
const typeTotal = ref(0);
const typePageCount = computed(() =>
  Math.max(1, Math.ceil(typeTotal.value / typePageSize.value))
);

const loadTypes = async (resetPage = false) => {
  if (resetPage) typePage.value = 1;
  typesLoading.value = true;
  try {
    const res: any = await getDictTypeList({
      page: typePage.value,
      page_size: typePageSize.value,
      keyword: typeKeyword.value
    });
    if (isOk(res)) {
      types.value = res.data?.items || [];
      typeTotal.value = res.data?.total || types.value.length;
      // 保持选中；翻页/搜索后原选中类型不在当前页则清空右侧
      if (!types.value.find(t => t.id === currentType.value?.id)) {
        currentType.value = null;
      }
    } else {
      ElMessage.error(errText(res, t("system.loadTypesFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.loadTypesFail")));
  } finally {
    typesLoading.value = false;
  }
};

const onTypeSearch = () => {
  loadTypes(true);
};

const onTypePageChange = (page: number) => {
  typePage.value = page;
  loadTypes();
};

const onTypeCurrentChange = (row: any) => {
  currentType.value = row;
  refreshToFirst();
};

const openTypeForm = (row?: any) => {
  let submitHandler: (() => Promise<boolean>) | null = null;
  addDialog({
    title: row ? t("system.editType") : t("system.addType"),
    width: "560px",
    props: {
      rowData: row || null,
      onSubmit: (h: () => Promise<boolean>) => {
        submitHandler = h;
      }
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(TypeForm, options.props),
    beforeSure: async (done, { closeLoading }) => {
      if (submitHandler && (await submitHandler())) {
        done();
      } else {
        closeLoading();
      }
    },
    closeCallBack: ({ args }) => {
      if (args?.command === "sure") {
        loadTypes();
        // 编辑的是当前选中类型时,同步刷新其名称
        if (currentType.value) currentType.value = null;
      }
    }
  });
};

const handleDeleteType = (row: any) => {
  const name = i18nText(row.name_i18n, row.name);
  ElMessageBox.confirm(
    t("system.confirmDeleteType", { name }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await deleteDictType(row.id);
    if (isOk(res)) {
      ElMessage.success(t("common.deleteSuccess"));
      if (currentType.value?.id === row.id) currentType.value = null;
      loadTypes();
    } else {
      ElMessage.error(errText(res, t("common.deleteFail")));
    }
  });
};

// ============ 右侧:当前类型条目 ============
const itemQuery = reactive({ keyword: "", status: "" });
const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<any>(async ({ page, pageSize }) => {
    const type = currentType.value;
    if (!type) return { items: [], total: 0 };
    try {
      const params: any = {
        page,
        page_size: pageSize,
        dict_type: type.type_key
      };
      if (itemQuery.keyword) params.keyword = itemQuery.keyword;
      if (itemQuery.status) params.status = itemQuery.status;
      const res: any = await getDictItemList(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("system.loadItemsFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("system.loadItemsFail")));
    }
    return null;
  });

const handleItemSearch = () => refreshToFirst();
const handleItemReset = () => {
  itemQuery.keyword = "";
  itemQuery.status = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

const openItemForm = (row?: any) => {
  let submitHandler: (() => Promise<boolean>) | null = null;
  addDialog({
    title: row ? t("system.editItem") : t("system.addItem"),
    width: "560px",
    props: {
      rowData: row || null,
      dictTypeKey: currentType.value?.type_key || "",
      dictTypeName: currentType.value
        ? i18nText(currentType.value.name_i18n, currentType.value.name)
        : "",
      onSubmit: (h: () => Promise<boolean>) => {
        submitHandler = h;
      }
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(ItemForm, options.props),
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

const handleDeleteItem = (row: any) => {
  const label = i18nText(row.label_i18n, row.label);
  ElMessageBox.confirm(
    t("system.confirmDeleteItem", { label, value: row.item_value }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await deleteDictItem(row.id);
    if (isOk(res)) {
      ElMessage.success(t("common.deleteSuccess"));
      paginationRef.value?.refresh();
    } else {
      ElMessage.error(errText(res, t("common.deleteFail")));
    }
  });
};

const onImported = () => {
  paginationRef.value?.refresh();
};

const importExtraFields = computed(() =>
  currentType.value ? { dict_type: currentType.value.type_key } : {}
);

const itemPanelTitle = computed(() => {
  if (!currentType.value) return t("system.itemsCol");
  return `${typeName(currentType.value)} ${t("system.itemsCol")}`;
});

onMounted(() => {
  loadTypes();
});

defineExpose({});
</script>

<template>
  <PageLayout :title="t('system.dictTitle')" :desc="t('system.dictDesc')">
    <div class="dict-layout">
      <aside class="type-pane">
        <div class="pane-head">
          <span class="pane-title">
            {{ t("system.dictTypes") }}
            <span class="pane-count">{{ typeTotal }}</span>
          </span>
          <el-button
            v-auth="'dict:type:add'"
            type="primary"
            :icon="Plus"
            @click="openTypeForm()"
          >
            {{ t("system.addType") }}
          </el-button>
        </div>
        <el-input
          v-model="typeKeyword"
          class="type-search"
          :placeholder="t('system.plTypeSearch')"
          clearable
          size="default"
          @keyup.enter="onTypeSearch"
          @clear="onTypeSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <div v-loading="typesLoading" class="type-list">
          <div
            v-for="row in types"
            :key="row.id"
            class="type-item"
            :class="{ 'is-active': currentType?.id === row.id }"
            role="button"
            tabindex="0"
            @click="onTypeCurrentChange(row)"
            @keydown.enter="onTypeCurrentChange(row)"
          >
            <div class="type-main">
              <div class="type-name-line">
                <span class="type-name" :title="typeName(row)">
                  {{ typeName(row) }}
                </span>
                <el-tag v-if="row.status !== 'Y'" type="danger" size="small">
                  {{ t("common.disabled") }}
                </el-tag>
              </div>
              <span v-if="hasTypeName(row)" class="type-key">
                {{ row.type_key }}
              </span>
            </div>
            <span class="type-actions" @click.stop>
              <el-link
                v-auth="'dict:type:edit'"
                type="primary"
                underline="never"
                @click.stop="openTypeForm(row)"
              >
                {{ t("common.edit") }}
              </el-link>
              <el-link
                v-auth="'dict:type:delete'"
                type="danger"
                underline="never"
                @click.stop="handleDeleteType(row)"
              >
                {{ t("common.delete") }}
              </el-link>
            </span>
          </div>
          <el-empty
            v-if="!types.length"
            :description="t('system.noTypes')"
            :image-size="60"
          />
        </div>
        <div v-if="typeTotal > typePageSize" class="type-pagination">
          <el-pagination
            small
            background
            layout="prev, pager, next"
            :pager-count="5"
            :current-page="typePage"
            :page-size="typePageSize"
            :total="typeTotal"
            @current-change="onTypePageChange"
          />
          <span class="type-page-count"
            >{{ typePage }} / {{ typePageCount }}</span
          >
        </div>
      </aside>

      <section class="item-pane">
        <div class="item-head">
          <div class="item-heading">
            <div class="item-title">{{ itemPanelTitle }}</div>
            <div v-if="currentType" class="item-sub">
              {{ currentType.type_key }}
            </div>
          </div>
          <div class="item-actions">
            <template v-if="currentType">
              <ImportDialog
                auth="dict:item:import"
                :import-url="dictItemImportUrl"
                :template-url="dictItemTemplateUrl"
                :template-name="t('system.importTemplateName')"
                :extra-fields="importExtraFields"
                @imported="onImported"
              />
              <el-button
                v-auth="'dict:item:add'"
                type="primary"
                :icon="Plus"
                @click="openItemForm()"
              >
                {{ t("system.addItem") }}
              </el-button>
              <el-button
                :icon="RefreshRight"
                circle
                :title="t('tableBar.refresh')"
                @click="handleRefresh"
              />
            </template>
          </div>
        </div>

        <template v-if="currentType">
          <el-form
            :inline="true"
            :model="itemQuery"
            size="default"
            class="item-filters"
            @submit.prevent="handleItemSearch"
          >
            <el-form-item :label="t('system.keyword')">
              <el-input
                v-model="itemQuery.keyword"
                :placeholder="t('system.plKeyword')"
                clearable
                @keyup.enter="handleItemSearch"
                @clear="handleItemSearch"
              />
            </el-form-item>
            <el-form-item :label="t('common.status')">
              <el-select
                v-model="itemQuery.status"
                :placeholder="t('common.all')"
                clearable
                style="width: 120px"
                @change="handleItemSearch"
              >
                <el-option :label="t('common.enabled')" value="Y" />
                <el-option :label="t('common.disabled')" value="N" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleItemSearch">
                {{ t("common.query") }}
              </el-button>
              <el-button @click="handleItemReset">
                {{ t("common.reset") }}
              </el-button>
            </el-form-item>
          </el-form>

          <DataTable
            :loading="loading"
            :data="tableData"
            size="default"
            :empty-text="t('system.itemEmpty')"
          >
            <el-table-column :label="t('system.label')" min-width="160">
              <template #default="{ row }">
                {{ i18nText(row.label_i18n, row.label) }}
              </template>
            </el-table-column>
            <el-table-column :label="t('system.itemValue')" min-width="160">
              <template #default="{ row }">
                <el-tag type="info" effect="plain">{{ row.item_value }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="t('system.sort')" width="80" prop="sort" />
            <el-table-column :label="t('common.status')" min-width="110">
              <template #default="{ row }">
                <el-tag
                  effect="dark"
                  :type="row.status === 'Y' ? 'success' : 'danger'"
                >
                  {{
                    row.status === "Y"
                      ? t("common.enabled")
                      : t("common.disabled")
                  }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('common.remark')"
              prop="remark"
              min-width="140"
              show-overflow-tooltip
            />
            <el-table-column :label="t('common.createTime')" min-width="170">
              <template #default="{ row }">
                {{ formatDateTime(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column
              :label="t('common.action')"
              width="120"
              fixed="right"
            >
              <template #default="{ row }">
                <el-link
                  v-auth="'dict:item:edit'"
                  type="primary"
                  underline="never"
                  @click="openItemForm(row)"
                >
                  {{ t("common.edit") }}
                </el-link>
                <el-divider direction="vertical" />
                <el-link
                  v-auth="'dict:item:delete'"
                  type="danger"
                  underline="never"
                  @click="handleDeleteItem(row)"
                >
                  {{ t("common.delete") }}
                </el-link>
              </template>
            </el-table-column>
          </DataTable>

          <div class="item-pagination">
            <RePagination
              ref="paginationRef"
              v-model:data="tableData"
              v-model:total="total"
              :fetch-data="fetchList"
            />
          </div>
        </template>
        <el-empty
          v-else
          :description="t('system.selectTypeFirst')"
          :image-size="90"
        />
      </section>
    </div>
  </PageLayout>
</template>

<style scoped>
.dict-layout {
  display: flex;
  flex: 1;
  gap: 18px;
  min-height: 0;
}

.type-pane {
  display: flex;
  flex: 0 0 300px;
  flex-direction: column;
  min-height: 0;
  padding-right: 18px;
  border-right: 1px solid var(--el-border-color-lighter);
}

.pane-head {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
}

.pane-title {
  font-size: 15px;
  font-weight: 600;
}

.pane-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  margin-left: 4px;
  font-size: 11px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
  border-radius: var(--axon-radius-full, 999px);
}

.type-search {
  margin-top: 12px;
}

.type-list {
  flex: 1;
  min-height: 0;
  padding: 8px 4px 0;
  margin: 0 -4px;
  overflow-y: auto;
}

.type-item {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
  padding: 10px;
  cursor: pointer;
  outline: none;
  border: 1px solid transparent;
  border-radius: var(--axon-radius-sm, 8px);
  transition:
    background-color var(--axon-duration-fast) var(--axon-ease-out),
    border-color var(--axon-duration-fast) var(--axon-ease-out);
}

.type-item:hover {
  background: var(--el-fill-color-lighter);
}

.type-item.is-active {
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  border-color: color-mix(in srgb, var(--el-color-primary) 24%, transparent);
}

.type-item:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 1px;
}

.type-main {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.type-name-line {
  display: flex;
  gap: 6px;
  align-items: center;
  min-width: 0;
}

.type-name {
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  white-space: nowrap;
}

.type-key {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.type-actions {
  display: inline-flex;
  flex: none;
  gap: 8px;
  pointer-events: none;
  opacity: 0;
  transition: opacity var(--axon-duration-fast) var(--axon-ease-out);
}

.type-item:hover .type-actions,
.type-item.is-active .type-actions {
  pointer-events: auto;
  opacity: 1;
}

.type-pagination {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
  padding-top: 10px;
  margin-top: 6px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.type-page-count {
  flex: none;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.item-pane {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
}

.item-head {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 14px;
  margin-bottom: 14px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.item-title {
  font-size: 15px;
  font-weight: 600;
}

.item-sub {
  margin-top: 2px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.item-actions {
  display: flex;
  flex: none;
  gap: 8px;
  align-items: center;
}

.item-filters {
  margin-bottom: 14px;
}

.item-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

@media (width <= 1000px) {
  .dict-layout {
    flex-direction: column;
    gap: 12px;
  }

  .type-pane {
    flex: none;
    max-height: 240px;
    padding-right: 0;
    padding-bottom: 12px;
    border-right: 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .type-list {
    flex: none;
    max-height: 170px;
  }

  .type-actions {
    pointer-events: auto;
    opacity: 1;
  }

  .item-head {
    align-items: flex-start;
  }
}
</style>
