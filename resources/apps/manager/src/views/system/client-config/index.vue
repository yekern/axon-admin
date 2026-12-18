<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, Search } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { type ColumnItem } from "@/types/table";
import {
  VALUE_TYPES,
  clientConfigCandidates,
  clientConfigList,
  clientConfigPublish,
  clientConfigRemove,
  clientConfigSave,
  type ClientConfigItem,
  type ClientConfigPayload
} from "@/api/clientconfig";
import { ReAssetPicker } from "@/components/ReAssetPicker";
import { hasAnyAuth } from "@/router/utils";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { useI18n } from "vue-i18n";

defineOptions({ name: "ClientConfigPage" });

const { t, locale } = useI18n();

type ClientConfigRow = ClientConfigItem & { published: boolean };

const KEY_PATTERN = /^[a-z][a-z0-9_]*(\.[a-z0-9_]+)*$/;

/** JSON 值占位示例(非 UI 文案,保持字面常量) */
const JSON_PLACEHOLDER_EXAMPLE = '{"ios_version":"1.2.0"}';

/** 值类型下拉(VALUE_TYPES 的 label 按当前语言翻译) */
const VALUE_TYPE_LABEL_KEYS: Record<string, string> = {
  string: "clientTypeString",
  bool: "clientTypeBool",
  int: "clientTypeInt",
  json: "clientTypeJson",
  image: "clientTypeImage",
  file: "clientTypeFile"
};

const valueTypeOptions = computed(() =>
  VALUE_TYPES.map(v => ({
    value: v.value,
    label: t(`system.${VALUE_TYPE_LABEL_KEYS[v.value] || v.value}`)
  }))
);

const listLoading = ref(false);
const list = ref<ClientConfigItem[]>([]);
const candidates = ref<ClientConfigItem[]>([]);
const keyword = ref("");
const typeFilter = ref("");
const publishFilter = ref<"published" | "unpublished" | "all">("published");

const columns = ref<ColumnItem[]>([
  {
    label: "system.clientColKey",
    prop: "config_key",
    minWidth: 230,
    hide: false,
    showOverflowTooltip: true
  },
  { label: "common.name", prop: "name", minWidth: 120, hide: false },
  {
    label: "system.clientColType",
    prop: "value_type",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "system.clientColValue",
    prop: "config_value",
    minWidth: 180,
    hide: false
  },
  {
    label: "system.clientStatusLabel",
    prop: "client_visible",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "system.clientColRemark",
    prop: "remark",
    minWidth: 160,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "common.updateTime",
    prop: "updated_at",
    width: 170,
    align: "center",
    hide: false
  },
  {
    label: "common.action",
    prop: "action",
    width: 150,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set([
  "config_key",
  "value_type",
  "config_value",
  "client_visible",
  "action"
]);

const tableColumns = computed<TableColumns[]>(() =>
  columns.value.map(col => ({
    ...col,
    label: t(col.label),
    fixed: col.fixed === false ? undefined : col.fixed,
    slot: SLOT_PROPS.has(col.prop) ? col.prop : undefined,
    formatter:
      col.prop === "updated_at"
        ? (row: any) => formatDateTime(row.updated_at)
        : undefined
  }))
);

// ==================== 已下发 + 未下发系统键 ====================

/** 已下发列表与未下发候选合并；同一 key 以已下发为准 */
const allRows = computed<ClientConfigRow[]>(() => {
  const rows = new Map<string, ClientConfigRow>();
  list.value.forEach(row => {
    rows.set(row.config_key, {
      ...row,
      published: true,
      client_visible: "Y"
    });
  });
  candidates.value.forEach(row => {
    if (!rows.has(row.config_key)) {
      rows.set(row.config_key, {
        ...row,
        published: false,
        client_visible: "N"
      });
    }
  });
  return [...rows.values()];
});

const publishedCount = computed(
  () => allRows.value.filter(row => row.published).length
);
const unpublishedCount = computed(
  () => allRows.value.filter(row => !row.published).length
);

const visibleRows = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return allRows.value.filter(row => {
    if (publishFilter.value === "published" && !row.published) return false;
    if (publishFilter.value === "unpublished" && row.published) return false;
    if (typeFilter.value && row.value_type !== typeFilter.value) return false;
    if (!kw) return true;
    return (
      row.config_key.toLowerCase().includes(kw) ||
      row.name.toLowerCase().includes(kw)
    );
  });
});

const resetFilters = () => {
  keyword.value = "";
  typeFilter.value = "";
  publishFilter.value = "published";
};

const typeTag = (t: string) =>
  t === "bool"
    ? "warning"
    : t === "int"
      ? "success"
      : t === "json"
        ? "danger"
        : t === "image"
          ? "success"
          : t === "file"
            ? "info"
            : "info";

/** 附件类型判定(值=素材库附件 ID) */
const isAssetType = (t: string) => t === "image" || t === "file";

/** 附件 ID 形状(36 位 UUID,后端校验一致) */
const ASSET_ID_PATTERN =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** 表格值预览(未下发行后端不回传值;bool 转开关文案,其余原值截断) */
const previewValue = (row: ClientConfigItem) => {
  if (row.value_hidden) return t("system.clientValueHidden");
  if (row.value_type === "bool")
    return row.config_value === "Y"
      ? t("system.clientOn")
      : t("system.clientOff");
  return row.config_value || t("system.clientEmpty");
};

// ==================== 编辑弹窗(新增/编辑/采纳候选共用) ====================

const dialogVisible = ref(false);
/** create=新增(键可编辑)/edit=编辑(键禁改) */
const dialogMode = ref<"create" | "edit">("create");
const dialogTitle = computed(() =>
  dialogMode.value === "edit"
    ? t("system.clientDlgEdit")
    : t("system.clientDlgCreate")
);
const formRef = ref();
const saving = ref(false);
const form = reactive({
  config_key: "",
  config_value: "",
  value_type: "string",
  client_visible: "Y",
  name: "",
  remark: ""
});

const rules = computed(() => ({
  config_key: [
    { required: true, message: t("system.clientKeyReq"), trigger: "blur" },
    {
      pattern: KEY_PATTERN,
      message: t("system.clientKeyPattern"),
      trigger: "blur"
    }
  ],
  name: [
    { required: true, message: t("system.clientNameReq"), trigger: "blur" }
  ],
  value_type: [
    { required: true, message: t("system.clientTypeReq"), trigger: "change" }
  ]
}));

const resetForm = () => {
  form.config_key = "";
  form.config_value = "";
  form.value_type = "string";
  form.client_visible = "Y";
  form.name = "";
  form.remark = "";
};

const openCreate = () => {
  resetForm();
  dialogMode.value = "create";
  dialogVisible.value = true;
};

const openEdit = (row: ClientConfigItem) => {
  fillForm(row);
  dialogMode.value = "edit";
  dialogVisible.value = true;
};

const fillForm = (row: ClientConfigItem) => {
  form.config_key = row.config_key;
  form.config_value = row.config_value;
  form.value_type = row.value_type;
  form.client_visible = row.client_visible;
  form.name = row.name;
  form.remark = row.remark;
};

/** 切换值类型时:bool 需要 Y/N 语义值,image/file 需要素材附件 ID,其余类型清空原值提示重填 */
watch(
  () => form.value_type,
  (t, old) => {
    if (t === old) return;
    if (t === "bool") {
      form.config_value = form.config_value === "N" ? "N" : "Y";
    } else if (isAssetType(t)) {
      // 旧值非附件 ID(如文本/数字)时清空,避免选择器按脏 ID 回显
      if (!ASSET_ID_PATTERN.test(form.config_value || "")) {
        form.config_value = "";
      }
    } else if (form.config_value === "Y" || form.config_value === "N") {
      form.config_value = "";
    }
  }
);

const submit = async () => {
  if (!formRef.value) return;
  // 校验失败/异常都视为未通过,不继续提交
  let valid = false;
  try {
    valid = await formRef.value.validate();
  } catch {
    valid = false;
  }
  if (!valid) return;
  if (form.value_type === "json" && form.config_value.trim()) {
    try {
      JSON.parse(form.config_value);
    } catch {
      ElMessage.warning(t("system.clientJsonInvalid"));
      return;
    }
  }
  saving.value = true;
  try {
    const payload: ClientConfigPayload = {
      config_key: form.config_key,
      config_value: form.config_value ?? "", // ReAssetPicker 清空回 undefined → 空串(后端视为未设置)
      value_type: form.value_type,
      client_visible: form.client_visible,
      name: form.name,
      remark: form.remark
    };
    const res = await clientConfigSave(payload);
    // 后端业务失败恒 HTTP 200,必须看 success/code,否则会出现「失败了还弹成功」
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("system.clientSaveFail")));
      return;
    }
    ElMessage.success(
      form.client_visible === "Y"
        ? t("system.clientSaveDown")
        : t("system.clientSaveNoDown")
    );
    dialogVisible.value = false;
    await Promise.all([loadList(), loadCandidates()]);
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.clientSaveFail")));
  } finally {
    saving.value = false;
  }
};

const handleRemove = async (row: ClientConfigItem) => {
  // 确认框的「取消」与请求异常分开处理:取消静默返回,异常必须提示
  const confirmed = await ElMessageBox.confirm(
    t("system.clientRemoveConfirmMsg", { key: row.config_key }),
    t("system.clientRemoveTitle"),
    {
      type: "warning",
      confirmButtonText: t("system.clientRemove"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(() => true)
    .catch(() => false);
  if (!confirmed) return;
  try {
    const res = await clientConfigRemove(row.config_key);
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("system.clientRemoveFail")));
      return;
    }
    ElMessage.success(t("system.clientRemovedOk"));
    await Promise.all([loadList(), loadCandidates()]);
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.clientRemoveFail")));
  }
};

const handlePublish = async (row: ClientConfigRow) => {
  try {
    // 候选行不回传值:只提交键,由后端保留原值并切换下发标记
    const res = await clientConfigPublish(row.config_key);
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("system.clientPublishFail")));
      return;
    }
    ElMessage.success(t("system.clientPublishOk"));
    await Promise.all([loadList(), loadCandidates()]);
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.clientPublishFail")));
  }
};

// ==================== 未下发候选 ====================

const candidatesLoading = ref(false);

// ==================== 未下发候选 ====================

const loadCandidates = async () => {
  if (!hasAnyAuth(["clientconfig:add", "clientconfig:edit"])) return;
  candidatesLoading.value = true;
  try {
    const res = await clientConfigCandidates();
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("system.clientLoadFail")));
      return;
    }
    candidates.value = (res.data as ClientConfigItem[]) || [];
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.clientLoadFail")));
  } finally {
    candidatesLoading.value = false;
  }
};

const loadList = async () => {
  listLoading.value = true;
  try {
    const res = await clientConfigList();
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("system.clientLoadFail")));
      return;
    }
    list.value = (res.data as ClientConfigItem[]) || [];
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.clientLoadFail")));
  } finally {
    listLoading.value = false;
  }
};

onMounted(() => {
  loadList();
  // 候选接口按「新增/编辑」权限保护;只读角色只看已下发列表,避免无权限请求报错
  if (hasAnyAuth(["clientconfig:add", "clientconfig:edit"])) {
    loadCandidates();
  }
});
</script>

<template>
  <PageLayout :title="t('system.clientTitle')" :desc="t('system.clientDesc')">
    <template #filter>
      <el-form inline size="default" class="client-filter">
        <el-form-item>
          <el-input
            v-model="keyword"
            :placeholder="t('system.clientSearchPlaceholder')"
            clearable
            class="kw-input"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item>
          <el-select
            v-model="typeFilter"
            :placeholder="t('system.clientTypeLabel')"
            clearable
            class="type-filter"
          >
            <el-option
              v-for="opt in valueTypeOptions"
              :key="opt.value"
              :label="opt.label"
              :value="opt.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('system.clientStatusLabel')">
          <el-radio-group v-model="publishFilter" size="default">
            <el-radio-button value="published">
              {{ t("system.clientPublished") }} ({{ publishedCount }})
            </el-radio-button>
            <el-radio-button value="unpublished">
              {{ t("system.clientUnpublished") }} ({{ unpublishedCount }})
            </el-radio-button>
            <el-radio-button value="all">
              {{ t("system.clientAll") }} ({{ allRows.length }})
            </el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item>
          <el-button @click="resetFilters">{{ t("common.reset") }}</el-button>
        </el-form-item>
      </el-form>
    </template>

    <PureDataTable
      :key="locale"
      :title="t('system.clientListTitle')"
      :columns="tableColumns"
      :data="visibleRows"
      :loading="listLoading || candidatesLoading"
      :adaptive="false"
      @refresh="loadList"
    >
      <template #buttons>
        <el-button
          v-auth="'clientconfig:add'"
          type="primary"
          :icon="Plus"
          @click="openCreate"
        >
          {{ t("system.clientAddConfig") }}
        </el-button>
      </template>
      <template #config_key="{ row }">
        <span class="key-cell">{{ row.config_key }}</span>
      </template>
      <template #value_type="{ row }">
        <el-tag :type="typeTag(row.value_type)" size="small">
          {{ row.value_type }}
        </el-tag>
      </template>
      <template #config_value="{ row }">
        <span v-if="row.value_hidden" class="value-empty">
          {{ t("system.clientValueHidden") }}
        </span>
        <el-tag
          v-else-if="row.value_type === 'bool'"
          :type="row.config_value === 'Y' ? 'success' : 'danger'"
          size="small"
        >
          {{ previewValue(row as ClientConfigItem) }}
        </el-tag>
        <el-image
          v-else-if="row.value_type === 'image' && row.url"
          :src="row.url"
          :preview-src-list="[row.url as string]"
          preview-teleported
          fit="cover"
          class="thumb-img"
        />
        <el-link
          v-else-if="row.value_type === 'file' && row.url"
          :href="row.url"
          target="_blank"
          type="primary"
          underline="never"
        >
          {{ t("system.clientOpen") }}
        </el-link>
        <span
          v-else-if="
            (row.value_type === 'image' || row.value_type === 'file') &&
            !row.url
          "
          class="value-empty"
        >
          {{ t("system.clientEmpty") }}
        </span>
        <el-tooltip
          v-else
          :content="previewValue(row as ClientConfigItem)"
          :disabled="row.value_hidden || (row.config_value || '').length <= 40"
          placement="top"
        >
          <span class="value-cell">
            {{ previewValue(row as ClientConfigItem) }}
          </span>
        </el-tooltip>
      </template>
      <template #client_visible="{ row }">
        <el-tag :type="row.published ? 'success' : 'info'" effect="plain">
          {{
            row.published
              ? t("system.clientPublished")
              : t("system.clientUnpublished")
          }}
        </el-tag>
      </template>
      <template #action="{ row }">
        <div class="row-actions">
          <template v-if="row.published">
            <el-link
              v-auth="'clientconfig:edit'"
              type="primary"
              underline="never"
              @click="openEdit(row as ClientConfigRow)"
            >
              {{ t("common.edit") }}
            </el-link>
            <el-divider direction="vertical" />
            <el-link
              v-auth="'clientconfig:remove'"
              type="danger"
              underline="never"
              @click="handleRemove(row as ClientConfigRow)"
            >
              {{ t("system.clientRemove") }}
            </el-link>
          </template>
          <el-link
            v-else
            v-auth="'clientconfig:add'"
            type="primary"
            underline="never"
            @click="handlePublish(row as ClientConfigRow)"
          >
            {{ t("system.clientPublish") }}
          </el-link>
        </div>
      </template>
      <template #empty>
        <el-empty
          :description="t('system.clientEmptyListDesc')"
          :image-size="90"
        />
      </template>
    </PureDataTable>

    <!-- 编辑弹窗(新增/编辑共用) -->

    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="560px"
      destroy-on-close
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="auto">
        <el-form-item :label="t('system.clientColKey')" prop="config_key">
          <el-input
            v-model="form.config_key"
            placeholder="client.service_phone"
            :disabled="dialogMode === 'edit'"
          />
          <div v-if="dialogMode === 'edit'" class="form-hint">
            {{ t("system.clientKeyFixedTip") }}
          </div>
        </el-form-item>
        <el-form-item :label="t('system.clientNameField')" prop="name">
          <el-input
            v-model="form.name"
            :placeholder="t('system.clientNamePlaceholder')"
            maxlength="64"
          />
        </el-form-item>
        <el-form-item :label="t('system.clientTypeLabel')" prop="value_type">
          <el-select v-model="form.value_type" style="width: 180px">
            <el-option
              v-for="opt in valueTypeOptions"
              :key="opt.value"
              :label="opt.label"
              :value="opt.value"
            />
          </el-select>
          <span class="form-hint">{{ t("system.clientTypeHint") }}</span>
        </el-form-item>
        <el-form-item :label="t('system.clientValueLabel')" prop="config_value">
          <el-switch
            v-if="form.value_type === 'bool'"
            v-model="form.config_value"
            active-value="Y"
            inactive-value="N"
            inline-prompt
            :active-text="t('system.clientOn')"
            :inactive-text="t('system.clientOff')"
          />
          <ReAssetPicker
            v-else-if="
              form.value_type === 'image' || form.value_type === 'file'
            "
            v-model="form.config_value"
            :type="form.value_type === 'image' ? 'image' : 'file'"
            module="clientconfig"
          />
          <el-input
            v-else-if="form.value_type === 'int'"
            v-model="form.config_value"
            :placeholder="t('system.clientIntPlaceholder')"
            maxlength="20"
            class="int-input"
          />
          <el-input
            v-else-if="form.value_type === 'string'"
            v-model="form.config_value"
            :placeholder="t('system.clientStringPlaceholder')"
            maxlength="512"
          />
          <el-input
            v-else
            v-model="form.config_value"
            type="textarea"
            :rows="3"
            :placeholder="
              t('system.clientJsonPlaceholder', {
                example: JSON_PLACEHOLDER_EXAMPLE
              })
            "
            class="json-input"
          />
        </el-form-item>
        <el-form-item :label="t('system.clientColRemark')" prop="remark">
          <el-input
            v-model="form.remark"
            :placeholder="t('system.clientRemarkPlaceholder')"
            maxlength="256"
          />
        </el-form-item>
        <el-form-item :label="t('system.clientVisibleLabel')">
          <el-switch
            v-model="form.client_visible"
            active-value="Y"
            inactive-value="N"
            inline-prompt
            :active-text="t('system.clientPublish')"
            :inactive-text="t('system.clientBackendOnly')"
          />
          <span class="form-hint">{{ t("system.clientVisibleHint") }}</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <!-- 新增/编辑/采纳共用一个弹窗:入口按钮已分别按 clientconfig:add / clientconfig:edit
             控制(弹窗 destroy-on-close,每次打开按当前模式重建)。v-auth 数组是 AND,
             保存按钮需要「任一」,因此用 hasAnyAuth 而不是 v-auth="[...]" -->
        <el-button @click="dialogVisible = false">{{
          t("common.cancel")
        }}</el-button>
        <el-button
          v-if="hasAnyAuth(['clientconfig:add', 'clientconfig:edit'])"
          type="primary"
          :loading="saving"
          @click="submit"
        >
          {{ t("common.save") }}
        </el-button>
      </template>
    </el-dialog>
  </PageLayout>
</template>

<style lang="scss" scoped>
.kw-input {
  width: 260px;
}

.type-filter {
  width: 160px;
}

.thumb-img {
  width: 44px;
  height: 44px;
  border-radius: var(--axon-radius-xs, 6px);
}

.row-actions {
  display: flex;
  align-items: center;
  white-space: nowrap;
}

.key-cell {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
}

.value-cell {
  overflow: hidden;
  text-overflow: ellipsis;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  white-space: nowrap;
}

.value-empty {
  color: var(--el-text-color-placeholder);
}

.form-hint {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}

.int-input {
  width: 240px;
}

.json-input {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
}
</style>
