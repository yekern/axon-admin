<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage, ElMessageBox } from "element-plus";
import { Download, UploadFilled } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { AttachmentPreview } from "@/components/AttachmentPreview";
import { AttachmentFileIcon } from "@/components/AttachmentFileIcon";
import { ReAssetPicker } from "@/components/ReAssetPicker";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { formatFileSize } from "@/utils/formatSize";
import { downloadExport } from "@/utils/download";
import { errText, errorMessage, isOk } from "@/utils/result";
import { getFileInfo } from "@/api/upload";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import {
  attachmentDelete,
  attachmentModules,
  attachmentPage,
  attachmentPurge,
  attachmentRestore,
  SOURCE_TYPES,
  STORAGE_TYPES,
  type AttachmentItem
} from "@/api/attachment";

defineOptions({ name: "AttachmentPage" });

const { t, locale } = useI18n();

/** 图片扩展名(列表缩略图/大图预览判断,mime_type 列存的是小写扩展名) */
const IMAGE_EXTS = [
  ".jpg",
  ".jpeg",
  ".png",
  ".gif",
  ".webp",
  ".svg",
  ".bmp",
  ".ico"
];

/** 筛选条件(时间范围 picker 用毫秒,查询时转秒传后端) */
const query = ref({
  keyword: "",
  module: "",
  storage: "",
  source: "admin"
});
/** 视图:正常附件 / 回收站 */
const viewMode = ref<"active" | "trash">("active");
/** 上传时间范围(picker 用 value-format=x 输出毫秒,查询时转秒传后端) */
const timeRange = ref<[number, number] | null>(null);
/** 出现过的业务模块下拉 */
const moduleOptions = ref<string[]>([]);
/** 表格选中行(批量删除) */
const selectedRows = ref<AttachmentItem[]>([]);

/** 实际落盘名:URL 末段(内容 md5 + 扩展名);展示名与实际名分开,排查 URL/存储问题时看它。
 *  私有附件只拿到 /files/<id>?exp=&sig= 临时地址,落盘名不外泄,显示 "-"。 */
const storedName = (row: any): string => {
  if (row?.visibility === "private") return "-";
  const url = row?.url ?? "";
  if (!url) return "-";
  const seg = (url.split(/[?#]/)[0] ?? "").split("/").pop() ?? "";
  return seg ? decodeURIComponent(seg) : "-";
};

/** 签名 URL 过期(30 分钟)时重新取一次该行地址;每行最多重试一次,避免裂图死循环 */
const urlRefreshed = new Set<string>();
const refreshRowURL = async (row: any): Promise<void> => {
  const id = row?.id;
  if (!id || urlRefreshed.has(String(id))) return;
  urlRefreshed.add(String(id));
  try {
    const res = await getFileInfo(id);
    if (isOk(res) && res.data?.url) {
      row.url = res.data.url;
      row.thumb_url = res.data.thumb_url || "";
      row.preview_url = res.data.preview_url || "";
    }
  } catch {
    // 取不到就保持占位图标,不打断用户
  }
};

const columns = ref<ColumnItem[]>([
  {
    label: "attachment.colPreview",
    prop: "preview",
    width: 90,
    align: "center",
    hide: false
  },
  { label: "attachment.colName", prop: "name", minWidth: 180, hide: false },
  // 实际落盘名(内容 md5 + 扩展名):与展示名分开,便于排查 URL/存储问题
  {
    label: "attachment.colStoredName",
    prop: "stored_name",
    minWidth: 220,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "attachment.colModule",
    prop: "module",
    width: 130,
    align: "center",
    hide: false
  },
  {
    label: "attachment.colSource",
    prop: "source",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "attachment.colStorage",
    prop: "storage",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "attachment.colSize",
    prop: "size",
    width: 100,
    align: "right",
    hide: false
  },
  {
    label: "attachment.colType",
    prop: "mime_type",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "attachment.colCreatedAt",
    prop: "created_at",
    width: 170,
    align: "center",
    hide: false
  },
  {
    label: "common.action",
    prop: "action",
    minWidth: 210,
    align: "center",
    fixed: "right",
    hide: false
  }
]);

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<AttachmentItem>(async ({ page, pageSize }) => {
    try {
      urlRefreshed.clear();
      const params: any = {
        page,
        page_size: pageSize,
        trashed: viewMode.value === "trash"
      };
      if (query.value.keyword) params.keyword = query.value.keyword;
      if (query.value.module) params.module = query.value.module;
      if (query.value.storage) params.storage = query.value.storage;
      if (query.value.source !== undefined) params.source = query.value.source;
      if (timeRange.value?.length === 2) {
        params.start_at = Math.floor(timeRange.value[0] / 1000);
        params.end_at = Math.floor(timeRange.value[1] / 1000);
      }
      const res: any = await attachmentPage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("attachment.loadListFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("attachment.loadListFail")));
    }
    return null;
  });

const handleSearch = () => refreshToFirst();
const handleViewChange = () => {
  selectedRows.value = [];
  refreshToFirst();
};
const handleReset = () => {
  query.value.keyword = "";
  query.value.module = "";
  query.value.storage = "";
  query.value.source = "admin";
  timeRange.value = null;
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

/** 导出参数与列表同口径(后端忽略分页参数) */
const buildExportParams = () => {
  const params: any = { trashed: viewMode.value === "trash" };
  if (query.value.keyword) params.keyword = query.value.keyword;
  if (query.value.module) params.module = query.value.module;
  if (query.value.storage) params.storage = query.value.storage;
  if (query.value.source !== undefined) params.source = query.value.source;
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
      "attachment/export",
      buildExportParams(),
      "附件列表.xlsx"
    );
  } finally {
    exporting.value = false;
  }
};

const handleSelectionChange = (rows: any[]) => {
  selectedRows.value = rows;
};

/** 是否是图片(按扩展名) */
const isImage = (row: any) =>
  IMAGE_EXTS.includes((row.mime_type || "").toLowerCase());

/** 存储代码 -> 词表键(本地/七牛/OSS/COS/MinIO) */
const storageCodeKey = (value: string) => {
  const map: Record<string, string> = {
    local: "attachment.storageLocal",
    qiniu: "attachment.storageQiniu",
    oss: "attachment.storageOss",
    cos: "attachment.storageCos",
    minio: "attachment.storageMinio"
  };
  return map[value] ?? "";
};

/** 来源代码 -> 词表键(admin=后台;空串=全部;其它值来自定制端,原样展示) */
const sourceCodeKey = (value: string) =>
  value === ""
    ? "common.all"
    : value === "admin"
      ? "attachment.sourceAdmin"
      : "";

/** 筛选下拉文案(按代码取词表) */
const storageFilterLabel = (value: string) => {
  const key = storageCodeKey(value);
  return key ? t(key) : value || "-";
};
const sourceFilterLabel = (value: string) => {
  const key = sourceCodeKey(value);
  return key ? t(key) : value || "-";
};

const storageLabel = (value: string) => {
  const key = storageCodeKey(value);
  return key ? t(key) : value || "-";
};

/** 多选列(PureTable 配置式列,替代 el-table-column type=selection) */
const selectionColumn: TableColumns = {
  type: "selection",
  width: 44,
  align: "center"
};

/** 需要自定义插槽渲染的列(其余列走 formatter/原文) */
const SLOT_PROPS = new Set([
  "preview",
  "name",
  "stored_name",
  "module",
  "source",
  "mime_type",
  "action"
]);

/** 简单文本列的格式化 */
const FORMATTERS: Record<string, (row: any) => string> = {
  storage: row => storageLabel(row.storage),
  size: row => formatFileSize(row.size),
  created_at: row => formatDateTime(row.created_at)
};

const tableColumns = computed<TableColumns[]>(() => [
  selectionColumn,
  ...columns.value.map(col => ({
    ...col,
    label: t(col.label),
    fixed: col.fixed === false ? undefined : col.fixed,
    slot: SLOT_PROPS.has(col.prop) ? col.prop : undefined,
    formatter: FORMATTERS[col.prop]
  }))
]);

/** 附件预览:图片/音视频/PDF/Office/文本统一走共享预览器 */
const previewRef = ref<InstanceType<typeof AttachmentPreview>>();

const handlePreview = (row: any) => {
  if (!row.url) return;
  previewRef.value?.open({
    url: row.preview_url || row.url,
    downloadUrl: row.url,
    name: row.name,
    mime_type: row.mime_type,
    size: row.size
  });
};

/** 复制访问链接 */
const handleCopy = async (row: any) => {
  try {
    await navigator.clipboard.writeText(row.url);
    ElMessage.success(t("attachment.copySuccess"));
  } catch {
    ElMessage.error(t("attachment.copyFail"));
  }
};

/** 单条删除 */
const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("attachment.confirmDelete", { name: row.name }),
    t("attachment.deleteConfirmTitle"),
    {
      type: "warning",
      confirmButtonText: t("common.delete"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await attachmentDelete([row.id]);
      if (isOk(res)) {
        ElMessage.success(t("common.deleteSuccess"));
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

// ==================== 上传附件(复用素材选择器的上传区) ====================
const assetPickerRef = ref<InstanceType<typeof ReAssetPicker>>();
/** 上传入口不消费选择结果;确认后清空,避免下次打开带上已选 ID */
const uploadPickerIds = ref<string[]>([]);
let uploadRefreshTimer: ReturnType<typeof setTimeout> | null = null;

const openUploadPicker = () => assetPickerRef.value?.openDialog();

/** 上传成功已自动入素材库;合并短时间内的多文件上传,只刷新一次列表 */
const scheduleUploadRefresh = () => {
  if (uploadRefreshTimer) clearTimeout(uploadRefreshTimer);
  uploadRefreshTimer = setTimeout(() => {
    uploadRefreshTimer = null;
    refreshToFirst();
  }, 300);
};

const handleAssetUploaded = () => scheduleUploadRefresh();

/** 用户点确定/移除后清空选择;上传本身已在 success 里刷新列表 */
const handleAssetPicked = () => {
  uploadPickerIds.value = [];
};

onBeforeUnmount(() => {
  if (uploadRefreshTimer) clearTimeout(uploadRefreshTimer);
});

/** 从回收站恢复单条 */
const handleRestore = (row: any) => {
  ElMessageBox.confirm(
    t("attachment.restoreConfirm", { name: row.name }),
    t("common.hint"),
    {
      type: "warning",
      confirmButtonText: t("attachment.restore"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await attachmentRestore([row.id]);
      if (isOk(res)) {
        ElMessage.success(t("attachment.restoreOk"));
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.opFail")));
      }
    })
    .catch(() => {});
};

/** 彻底删除单条(不可恢复) */
const handlePurge = (row: any) => {
  ElMessageBox.confirm(
    t("attachment.purgeConfirm", { name: row.name }),
    t("attachment.purgeTitle"),
    {
      type: "error",
      confirmButtonText: t("attachment.purge"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await attachmentPurge([row.id]);
      if (isOk(res)) {
        ElMessage.success(t("attachment.purgeOk"));
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

/** 批量恢复回收站附件 */
const handleBatchRestore = () => {
  const ids = selectedRows.value.map(r => r.id);
  if (ids.length === 0) return;
  ElMessageBox.confirm(
    t("attachment.batchRestoreConfirm", { count: ids.length }),
    t("common.hint"),
    {
      type: "warning",
      confirmButtonText: t("attachment.restore"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await attachmentRestore(ids);
      if (isOk(res)) {
        ElMessage.success(t("attachment.restoreOk"));
        selectedRows.value = [];
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.opFail")));
      }
    })
    .catch(() => {});
};

/** 批量彻底删除回收站附件 */
const handleBatchPurge = () => {
  const ids = selectedRows.value.map(r => r.id);
  if (ids.length === 0) return;
  ElMessageBox.confirm(
    t("attachment.batchPurgeConfirm", { count: ids.length }),
    t("attachment.purgeTitle"),
    {
      type: "error",
      confirmButtonText: t("attachment.purge"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await attachmentPurge(ids);
      if (isOk(res)) {
        ElMessage.success(t("attachment.purgeOk"));
        selectedRows.value = [];
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

/** 批量删除选中行 */
const handleBatchDelete = () => {
  const ids = selectedRows.value.map(r => r.id);
  if (ids.length === 0) return;
  ElMessageBox.confirm(
    t("attachment.confirmBatchDelete", { count: ids.length }),
    t("attachment.batchDeleteConfirmTitle"),
    {
      type: "warning",
      confirmButtonText: t("common.delete"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await attachmentDelete(ids);
      if (isOk(res)) {
        ElMessage.success(
          t("attachment.deletedMsg", {
            count: (res.data as any)?.deleted ?? ids.length
          })
        );
        selectedRows.value = [];
        handleRefresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

const loadModules = async () => {
  const res: any = await attachmentModules();
  if (isOk(res) && Array.isArray(res.data)) {
    moduleOptions.value = res.data;
  }
};

loadModules();
</script>

<template>
  <PageLayout :title="t('attachment.title')" :desc="t('attachment.desc')">
    <template #filter>
      <el-form
        :inline="true"
        :model="query"
        size="default"
        @submit.prevent="handleSearch"
      >
        <el-form-item :label="t('common.status')">
          <el-radio-group v-model="viewMode" @change="handleViewChange">
            <el-radio-button value="active">{{
              t("attachment.activeMode")
            }}</el-radio-button>
            <el-radio-button value="trash">{{
              t("attachment.trashMode")
            }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="t('attachment.colName')">
          <el-input
            v-model="query.keyword"
            :placeholder="t('attachment.plKeyword')"
            clearable
            style="width: 180px"
            @keyup.enter="handleSearch"
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item :label="t('attachment.colModule')">
          <el-select
            v-model="query.module"
            :placeholder="t('common.all')"
            clearable
            filterable
            style="width: 170px"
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
        <el-form-item :label="t('attachment.colStorage')">
          <el-select
            v-model="query.storage"
            :placeholder="t('common.all')"
            clearable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="tItem in STORAGE_TYPES"
              :key="tItem.value"
              :label="storageFilterLabel(tItem.value)"
              :value="tItem.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('attachment.colSource')">
          <el-select
            v-model="query.source"
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option
              v-for="s in SOURCE_TYPES"
              :key="s.label"
              :label="sourceFilterLabel(s.value)"
              :value="s.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('attachment.colCreatedAt')">
          <el-date-picker
            v-model="timeRange"
            type="datetimerange"
            :range-separator="t('attachment.rangeSep')"
            :start-placeholder="t('attachment.plStart')"
            :end-placeholder="t('attachment.plEnd')"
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
      :title="
        viewMode === 'trash'
          ? t('attachment.trashTitle')
          : t('attachment.listTitle')
      "
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
      @selection-change="handleSelectionChange"
    >
      <template #buttons>
        <el-button
          v-auth="'attachment:export'"
          :icon="Download"
          :loading="exporting"
          @click="handleExport"
        >
          {{ t("common.export") }}
        </el-button>
        <el-button
          v-if="viewMode === 'active'"
          type="primary"
          :icon="UploadFilled"
          @click="openUploadPicker"
        >
          {{ t("attachment.uploadAttachment") }}
        </el-button>
        <el-button
          v-if="viewMode === 'active'"
          v-auth="'attachment:attachment:delete'"
          type="danger"
          :disabled="selectedRows.length === 0"
          @click="handleBatchDelete"
        >
          {{
            t("attachment.batchDelete") +
            (selectedRows.length ? `(${selectedRows.length})` : "")
          }}
        </el-button>
        <template v-else>
          <el-button
            v-auth="'attachment:restore'"
            type="success"
            :disabled="selectedRows.length === 0"
            @click="handleBatchRestore"
          >
            {{
              t("attachment.batchRestore") +
              (selectedRows.length ? `(${selectedRows.length})` : "")
            }}
          </el-button>
          <el-button
            v-auth="'attachment:purge'"
            type="danger"
            :disabled="selectedRows.length === 0"
            @click="handleBatchPurge"
          >
            {{
              t("attachment.batchPurge") +
              (selectedRows.length ? `(${selectedRows.length})` : "")
            }}
          </el-button>
        </template>
      </template>
      <template #preview="{ row }">
        <el-image
          v-if="isImage(row)"
          :src="row.thumb_url || row.preview_url || row.url"
          fit="cover"
          class="attach-thumb"
          @click="handlePreview(row)"
          @error="refreshRowURL(row)"
        >
          <template #error>
            <AttachmentFileIcon :name="row.name" :mime_type="row.mime_type" />
          </template>
        </el-image>
        <AttachmentFileIcon
          v-else
          :name="row.name"
          :mime_type="row.mime_type"
        />
      </template>
      <template #name="{ row }">
        <span class="attach-name" :title="row.name">{{ row.name }}</span>
      </template>
      <template #stored_name="{ row }">
        <span class="attach-stored" :title="storedName(row)">{{
          storedName(row)
        }}</span>
      </template>
      <template #module="{ row }">
        <el-tag v-if="row.module" effect="plain" size="small">
          {{ row.module }}
        </el-tag>
        <span v-else class="attach-default">{{
          t("attachment.moduleDefault")
        }}</span>
      </template>
      <template #source="{ row }">
        <el-tag
          v-if="row.source === 'admin'"
          type="info"
          effect="plain"
          size="small"
        >
          {{ t("attachment.sourceAdmin") }}
        </el-tag>
        <span v-else class="attach-default">-</span>
      </template>
      <template #mime_type="{ row }">
        <span class="attach-ext">{{ row.mime_type || "-" }}</span>
      </template>
      <template #action="{ row }">
        <div class="row-actions">
          <el-link type="primary" underline="never" @click="handlePreview(row)">
            {{ t("attachment.preview") }}
          </el-link>
          <el-divider direction="vertical" />
          <el-link type="primary" underline="never" @click="handleCopy(row)">
            {{ t("attachment.copyLink") }}
          </el-link>
          <template v-if="viewMode === 'active'">
            <el-divider direction="vertical" />
            <el-link
              v-auth="'attachment:attachment:delete'"
              type="danger"
              underline="never"
              @click="handleDelete(row)"
            >
              {{ t("common.delete") }}
            </el-link>
          </template>
          <template v-else>
            <el-divider direction="vertical" />
            <el-link
              v-auth="'attachment:restore'"
              type="success"
              underline="never"
              @click="handleRestore(row)"
            >
              {{ t("attachment.restore") }}
            </el-link>
            <el-divider direction="vertical" />
            <el-link
              v-auth="'attachment:purge'"
              type="danger"
              underline="never"
              @click="handlePurge(row)"
            >
              {{ t("attachment.purge") }}
            </el-link>
          </template>
        </div>
      </template>
      <template #empty>
        <el-empty :description="t('attachment.noData')" :image-size="80" />
      </template>
    </PureDataTable>

    <div style="display: flex; justify-content: flex-end; margin-top: 16px">
      <RePagination
        ref="paginationRef"
        :total="total"
        :fetch-data="fetchList"
      />
    </div>

    <!-- 上传入口:复用素材选择器的上传区;根节点隐藏,弹窗通过 append-to-body 展示 -->
    <ReAssetPicker
      ref="assetPickerRef"
      v-model="uploadPickerIds"
      multiple
      :limit="100"
      module="attachment"
      :title="t('attachment.uploadDialogTitle')"
      class="upload-picker"
      @success="handleAssetUploaded"
      @change="handleAssetPicked"
    />

    <!-- 附件预览:图片/音视频/PDF/Office/文本统一弹窗 -->
    <AttachmentPreview ref="previewRef" />
  </PageLayout>
</template>

<style lang="scss" scoped>
.upload-picker {
  display: none;
}

.row-actions {
  display: flex;
  align-items: center;
  white-space: nowrap;
}

.attach-thumb {
  width: 44px;
  height: 44px;
  cursor: pointer;
  border-radius: var(--axon-radius-xs, 6px);
}

.attach-name {
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--el-text-color-primary);
  white-space: nowrap;
}

.attach-default {
  color: var(--el-text-color-secondary);
}

.attach-ext {
  color: var(--el-text-color-regular);
}
</style>
