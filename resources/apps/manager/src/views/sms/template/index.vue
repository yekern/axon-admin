<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useI18n } from "vue-i18n";
import { Plus } from "@element-plus/icons-vue";
import { RePagination } from "@/components/RePagination";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import {
  channelList,
  templateCreate,
  templateDelete,
  templatePage,
  templateTestSend,
  templateUpdate
} from "@/api/sms";

defineOptions({ name: "SmsTemplatePage" });

const { t, locale } = useI18n();

/** 解析 params_json（存 JSON 数组字符串，如 ["code"]）为参数名列表 */
const parseParams = (paramsJson?: string): string[] => {
  if (!paramsJson) return [];
  try {
    const parsed = JSON.parse(paramsJson);
    if (!Array.isArray(parsed)) return [];
    return parsed.map(String).filter(Boolean);
  } catch {
    return [];
  }
};

const columns = ref<ColumnItem[]>([
  { label: "sms.channel", prop: "channel_name", minWidth: 140, hide: false },
  {
    label: "sms.scene",
    prop: "scene",
    width: 150,
    align: "center",
    hide: false
  },
  { label: "sms.sceneNameCol", prop: "scene_name", minWidth: 120, hide: false },
  {
    label: "sms.vendorTemplateId",
    prop: "template_id",
    minWidth: 150,
    hide: false
  },
  {
    label: "sms.templateContent",
    prop: "content",
    minWidth: 220,
    showOverflowTooltip: true,
    hide: false
  },
  { label: "sms.params", prop: "params_json", minWidth: 160, hide: false },
  {
    label: "common.status",
    prop: "status",
    width: 90,
    align: "center",
    hide: false
  },
  { label: "common.createTime", prop: "created_at", width: 180, hide: false },
  { label: "common.updateTime", prop: "updated_at", width: 180, hide: false },
  {
    label: "common.action",
    prop: "action",
    width: 200,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["scene", "params_json", "status", "action"]);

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

// ==================== 新增 / 编辑 ====================

const channelOptions = ref<any[]>([]);

const fetchChannelOptions = async () => {
  const res: any = await channelList();
  if (isOk(res)) {
    channelOptions.value = (res.data || []).map((item: any) => ({
      ...item,
      optionLabel: `${item.name}（${item.provider_name}）`
    }));
  }
};

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref();
const isEdit = ref(false);
const paramText = ref("");

const formData = ref({
  id: null as string | null,
  channel_id: "",
  scene: "",
  scene_name: "",
  template_id: "",
  content: "",
  params_json: "",
  status: "Y",
  remark: ""
});

const paramPreview = computed(() =>
  paramText.value
    .split(/[,，]/)
    .map(item => item.trim())
    .filter(Boolean)
);

const rules = computed<any>(() => ({
  channel_id: [
    { required: true, message: t("sms.plChannel"), trigger: "change" }
  ],
  scene: [
    { required: true, message: t("sms.plSceneIdentifier"), trigger: "blur" },
    {
      pattern: /^[a-zA-Z0-9_-]{1,64}$/,
      message: t("sms.tplRuleScenePattern"),
      trigger: "blur"
    }
  ],
  scene_name: [
    { required: true, message: t("sms.tplRuleSceneName"), trigger: "blur" }
  ],
  template_id: [
    { required: true, message: t("sms.tplRuleVendorTpl"), trigger: "blur" }
  ]
}));

const openCreateDialog = () => {
  isEdit.value = false;
  paramText.value = "";
  formData.value = {
    id: null,
    channel_id: "",
    scene: "",
    scene_name: "",
    template_id: "",
    content: "",
    params_json: "",
    status: "Y",
    remark: ""
  };
  dialogVisible.value = true;
};

const openEditDialog = (row: any) => {
  isEdit.value = true;
  paramText.value = parseParams(row.params_json).join(", ");
  formData.value = {
    id: row.id,
    channel_id: row.channel_id,
    scene: row.scene,
    scene_name: row.scene_name,
    template_id: row.template_id,
    content: row.content,
    params_json: row.params_json,
    status: row.status,
    remark: row.remark
  };
  dialogVisible.value = true;
};

const handleDialogConfirm = async () => {
  if (!formRef.value) return;
  let valid = false;
  try {
    valid = await formRef.value.validate();
  } catch {
    valid = false;
  }
  if (!valid) return;
  dialogLoading.value = true;
  try {
    const payload: any = {
      ...formData.value,
      params_json: paramPreview.value.length
        ? JSON.stringify(paramPreview.value)
        : ""
    };
    const res: any = isEdit.value
      ? await templateUpdate(payload)
      : await templateCreate(payload);
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("sms.editSuccess") : t("common.createSuccess")
      );
      dialogVisible.value = false;
      paginationRef.value?.refresh();
    } else {
      ElMessage.error(errText(res, t("sms.saveFail")));
    }
  } catch (error: any) {
    ElMessage.error(error?.message || t("sms.saveFail"));
  } finally {
    dialogLoading.value = false;
  }
};

// ==================== 测试发送 ====================

const testDialogVisible = ref(false);
const testLoading = ref(false);
const testFormRef = ref();
const testRow = ref<any>(null);
const testForm = ref({ phone: "" });
const testParamKeys = ref<string[]>([]);
const testParamValues = ref<Record<string, string>>({});

const testRules = computed<any>(() => ({
  phone: [
    { required: true, message: t("sms.plPhone"), trigger: "blur" },
    {
      pattern: /^1[3-9]\d{9}$/,
      message: t("sms.rulePhonePattern"),
      trigger: "blur"
    }
  ]
}));

const openTestDialog = (row: any) => {
  testRow.value = row;
  testForm.value = { phone: "" };
  const keys = parseParams(row.params_json);
  testParamKeys.value = keys;
  const values: Record<string, string> = {};
  keys.forEach(key => {
    // 验证码类参数默认填任意数字，方便直接测试发送
    values[key] = /code|验证码/i.test(key) ? "123456" : "";
  });
  testParamValues.value = values;
  testDialogVisible.value = true;
};

const handleTestSend = async () => {
  if (!testFormRef.value) return;
  let valid = false;
  try {
    valid = await testFormRef.value.validate();
  } catch {
    valid = false;
  }
  if (!valid) return;
  testLoading.value = true;
  try {
    const params: Record<string, string> = {};
    testParamKeys.value.forEach(key => {
      params[key] = (testParamValues.value[key] || "").trim();
    });
    const res: any = await templateTestSend({
      channel_id: testRow.value.channel_id,
      scene: testRow.value.scene,
      phone: testForm.value.phone,
      params
    });
    if (isOk(res)) {
      ElMessage.success(
        t("sms.tplTestSuc", {
          name: testRow.value.channel_name || t("sms.currentChannel")
        })
      );
      testDialogVisible.value = false;
    } else {
      ElMessage.error(errText(res, t("sms.sendFail")));
    }
  } catch (error: any) {
    ElMessage.error(error?.message || t("sms.sendFail"));
  } finally {
    testLoading.value = false;
  }
};

const handleDelete = (row: any) => {
  const templateLabel = `${row.channel_name || ""} / ${
    row.scene_name || row.scene
  }`;
  ElMessageBox.confirm(
    t("sms.tplConfirmDelete", { name: templateLabel }),
    t("common.hint"),
    { confirmButtonText: t("sms.ok"), cancelButtonText: t("common.cancel") }
  )
    .then(async () => {
      const res: any = await templateDelete(row.id);
      if (isOk(res)) {
        ElMessage.success(t("common.deleteSuccess"));
        paginationRef.value?.refresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<any>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      const res: any = await templatePage(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("sms.tplLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("sms.tplLoadFail")));
    }
    return null;
  });

const handleRefresh = () => (paginationRef.value as any)?.refresh();

onMounted(fetchChannelOptions);
</script>

<template>
  <PageLayout :title="t('sms.tplPageTitle')" :desc="t('sms.tplPageDesc')">
    <PureDataTable
      :key="locale"
      :title="t('sms.tplListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'sms:template:add'"
          type="primary"
          :icon="Plus"
          @click="openCreateDialog"
        >
          {{ t("common.add") }}
        </el-button>
      </template>

      <template #scene="{ row }">
        <el-tag effect="plain">{{ row.scene }}</el-tag>
      </template>

      <template #params_json="{ row }">
        <template v-if="parseParams(row.params_json).length">
          <el-tag
            v-for="(param, paramIndex) in parseParams(row.params_json)"
            :key="paramIndex"
            effect="plain"
            size="small"
            class="param-tag"
          >
            {{ param }}
          </el-tag>
        </template>
        <span v-else>-</span>
      </template>

      <template #status="{ row }">
        <el-tag effect="dark" :type="row.status === 'Y' ? 'success' : 'danger'">
          {{ row.status === "Y" ? t("common.enabled") : t("common.disabled") }}
        </el-tag>
      </template>

      <template #action="{ row }">
        <el-link
          v-auth="'sms:template:testSend'"
          type="primary"
          underline="never"
          @click="openTestDialog(row)"
        >
          {{ t("sms.testSend") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'sms:template:edit'"
          type="primary"
          underline="never"
          @click="openEditDialog(row)"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'sms:template:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(row)"
        >
          {{ t("common.delete") }}
        </el-link>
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

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('sms.tplEditDialog') : t('sms.tplAddDialog')"
      width="600px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-width="auto"
      >
        <el-form-item :label="t('sms.channel')" prop="channel_id">
          <el-select
            v-model="formData.channel_id"
            :placeholder="t('sms.plChannel')"
            style="width: 90%"
          >
            <el-option
              v-for="option in channelOptions"
              :key="option.id"
              :label="option.optionLabel"
              :value="option.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('sms.sceneIdentifier')" prop="scene">
          <el-input
            v-model="formData.scene"
            :placeholder="t('sms.tplPlScene')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('sms.sceneName')" prop="scene_name">
          <el-input
            v-model="formData.scene_name"
            :placeholder="t('sms.tplPlSceneName')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('sms.vendorTemplateId')" prop="template_id">
          <el-input
            v-model="formData.template_id"
            :placeholder="t('sms.tplPlVendorTpl')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('sms.templateContent')" prop="content">
          <el-input
            v-model="formData.content"
            type="textarea"
            :rows="3"
            :maxlength="512"
            :placeholder="t('sms.tplContentPl')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('sms.params')" prop="params_json">
          <div style="width: 90%">
            <el-input
              v-model="paramText"
              :placeholder="t('sms.tplPlParams')"
              clearable
            />
            <div v-if="paramPreview.length" class="param-preview">
              <el-tag
                v-for="(param, index) in paramPreview"
                :key="index"
                effect="plain"
                size="small"
                class="param-tag"
              >
                {{ param }}
              </el-tag>
            </div>
          </div>
        </el-form-item>
        <el-form-item :label="t('common.status')" prop="status">
          <el-radio-group v-model="formData.status">
            <el-radio-button value="Y">{{
              t("common.enabled")
            }}</el-radio-button>
            <el-radio-button value="N">{{
              t("common.disabled")
            }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="t('common.remark')" prop="remark">
          <el-input
            v-model="formData.remark"
            type="textarea"
            :rows="2"
            :placeholder="t('sms.plRemark')"
            style="width: 90%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogVisible = false">{{
            t("common.cancel")
          }}</el-button>
          <el-button
            type="primary"
            :loading="dialogLoading"
            @click="handleDialogConfirm"
          >
            {{ t("common.save") }}
          </el-button>
        </div>
      </template>
    </el-dialog>

    <el-dialog
      v-model="testDialogVisible"
      :title="t('sms.testSend')"
      width="480px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-alert
        v-if="testRow"
        type="info"
        :closable="false"
        show-icon
        class="test-tip"
        :title="`${testRow.channel_name || t('sms.unknownChannel')} · ${
          testRow.scene_name || testRow.scene
        }`"
      />
      <el-form
        ref="testFormRef"
        :model="testForm"
        :rules="testRules"
        label-width="auto"
      >
        <el-form-item :label="t('sms.phone')" prop="phone">
          <el-input
            v-model="testForm.phone"
            :placeholder="t('sms.tplPlTestPhone')"
            maxlength="11"
            style="width: 90%"
          />
        </el-form-item>
        <template v-if="testParamKeys.length">
          <el-form-item
            v-for="key in testParamKeys"
            :key="key"
            :label="key"
            :prop="key"
          >
            <el-input
              :model-value="testParamValues[key]"
              :placeholder="t('sms.tplPlParamValue', { key })"
              style="width: 90%"
              @update:model-value="val => (testParamValues[key] = val)"
            />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="testDialogVisible = false">{{
            t("common.cancel")
          }}</el-button>
          <el-button
            type="primary"
            :loading="testLoading"
            @click="handleTestSend"
          >
            {{ t("sms.send") }}
          </el-button>
        </div>
      </template>
    </el-dialog>
  </PageLayout>
</template>

<style scoped>
.param-tag {
  margin-right: 6px;
}

.param-preview {
  margin-top: 8px;
  line-height: 24px;
}

.test-tip {
  margin-bottom: 16px;
}

.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}
</style>
