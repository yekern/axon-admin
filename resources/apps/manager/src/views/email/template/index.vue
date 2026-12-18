<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";
import { useI18n } from "vue-i18n";
import { Plus } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { RePagination } from "@/components/RePagination";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import { useTablePage } from "@/hooks/useTablePage";
import RichEditor from "./components/RichEditor.vue";
import {
  channelList,
  templateCreate,
  templateDelete,
  templatePage,
  templatePreview,
  templateTestSend,
  templateUpdate
} from "@/api/email";
import type {
  EmailChannelItem,
  EmailTemplateItem,
  EmailTemplatePayload
} from "@/api/email";

defineOptions({ name: "EmailTemplatePage" });

const { t, locale } = useI18n();

/** 解析 params_json（服务端提取的占位符数组） */
const parseParams = (paramsJson?: string): string[] => {
  if (!paramsJson) return [];
  try {
    const parsed: unknown = JSON.parse(paramsJson);
    if (!Array.isArray(parsed)) return [];
    return parsed.map(String).filter(Boolean);
  } catch {
    return [];
  }
};

/** 从主题/正文提取占位符（与后端 pkg/email 规则一致，用于表单即时回显） */
const extractParams = (subject: string, content: string): string[] => {
  const pattern = /\{\{\s*([A-Za-z0-9_]{1,64})\s*\}\}/g;
  const seen = new Set<string>();
  const result: string[] = [];
  for (const text of [subject, content]) {
    for (const match of text.matchAll(pattern)) {
      if (!seen.has(match[1])) {
        seen.add(match[1]);
        result.push(match[1]);
      }
    }
  }
  return result;
};

/** el-table 插槽行类型为 DefaultRow；数据源已由 tableData 约束，此处仅补回类型 */
const asTemplateRow = (row: unknown): EmailTemplateItem =>
  row as EmailTemplateItem;

const columns = ref<ColumnItem[]>([
  {
    label: "email.scene",
    prop: "scene",
    width: 150,
    align: "center",
    hide: false
  },
  { label: "email.sceneName", prop: "scene_name", minWidth: 130, hide: false },
  { label: "email.subject", prop: "subject", minWidth: 220, hide: false },
  {
    label: "email.params",
    prop: "params_json",
    minWidth: 160,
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
    showOverflowTooltip: true,
    hide: false
  },
  { label: "common.updateTime", prop: "updated_at", width: 180, hide: false },
  {
    label: "common.action",
    prop: "action",
    width: 220,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["scene", "params_json", "status", "action"]);

const FORMATTERS: Record<string, (row: any) => string> = {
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

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref<FormInstance>();
const isEdit = ref(false);

const defaultForm = (): EmailTemplatePayload => ({
  id: undefined,
  scene: "",
  scene_name: "",
  subject: "",
  content: "",
  status: "Y",
  remark: ""
});

const formData = ref<EmailTemplatePayload>(defaultForm());

const formParams = computed(() =>
  extractParams(formData.value.subject, formData.value.content)
);

/** 正文是否有可见内容（纯标签/&nbsp;/空段落视为空；纯图片邮件允许） */
const hasVisibleContent = (html: string): boolean => {
  if (/<img\b/i.test(html)) return true;
  const text = html
    .replace(/<[^>]*>/g, "")
    .replace(/&nbsp;|&#160;/gi, " ")
    .trim();
  return text.length > 0;
};

const previewEmpty = computed(() => !hasVisibleContent(formData.value.content));

/** 预览时把 {{key}} 高亮显示，便于运营确认变量位置 */
const livePreviewHtml = computed(() =>
  formData.value.content.replace(
    /\{\{\s*([A-Za-z0-9_]{1,64})\s*\}\}/g,
    (_match, key: string) =>
      `<span style="background:#fff3cd;color:#8a6d3b;padding:0 2px;border-radius:2px;">{{${key}}}</span>`
  )
);

const livePreviewDoc = computed(
  () => `<!doctype html><html><head><meta charset="utf-8">
<style>
html,body{margin:0;padding:0}
body{padding:16px;font-family:Arial,"Helvetica Neue",Helvetica,sans-serif;font-size:14px;line-height:1.6;color:#333}
img{max-width:100%;height:auto}
table{max-width:100%;border-collapse:collapse}
a{color:#409eff}
blockquote{margin:8px 0;padding-left:12px;border-left:3px solid #ddd;color:#666}
pre{padding:8px;background:#f5f5f5;overflow:auto}
</style></head><body>${livePreviewHtml.value}</body></html>`
);

const rules = computed<FormRules>(() => ({
  scene: [
    { required: true, message: t("email.plSceneIdentifier"), trigger: "blur" },
    {
      pattern: /^[a-zA-Z0-9_-]{1,64}$/,
      message: t("email.tplRuleScenePattern"),
      trigger: "blur"
    }
  ],
  scene_name: [
    { required: true, message: t("email.tplRuleSceneName"), trigger: "blur" }
  ],
  subject: [
    { required: true, message: t("email.tplPlSubject"), trigger: "blur" }
  ]
}));

const openCreateDialog = () => {
  isEdit.value = false;
  formData.value = defaultForm();
  dialogVisible.value = true;
};

const openEditDialog = (row: EmailTemplateItem) => {
  isEdit.value = true;
  formData.value = {
    id: row.id,
    scene: row.scene,
    scene_name: row.scene_name,
    subject: row.subject,
    content: row.content,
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
  if (!hasVisibleContent(formData.value.content)) {
    ElMessage.error(t("email.tplContentEmpty"));
    return;
  }
  dialogLoading.value = true;
  try {
    const res = isEdit.value
      ? await templateUpdate(formData.value)
      : await templateCreate(formData.value);
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("email.editSuccess") : t("common.createSuccess")
      );
      dialogVisible.value = false;
      paginationRef.value?.refresh();
    } else {
      ElMessage.error(errText(res, t("email.saveFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("email.saveFail")));
  } finally {
    dialogLoading.value = false;
  }
};

const handleDelete = (row: EmailTemplateItem) => {
  const templateLabel = row.scene_name || row.scene;
  ElMessageBox.confirm(
    t("email.tplConfirmDelete", { name: templateLabel }),
    t("common.hint"),
    { confirmButtonText: t("email.ok"), cancelButtonText: t("common.cancel") }
  )
    .then(async () => {
      const res = await templateDelete(row.id);
      if (isOk(res)) {
        ElMessage.success(t("common.deleteSuccess"));
        paginationRef.value?.refresh();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

// ==================== 测试发送 / 预览 ====================

const channelOptions = ref<EmailChannelItem[]>([]);

const fetchChannelOptions = async () => {
  const res = await channelList();
  if (isOk(res)) {
    channelOptions.value = res.data || [];
  }
};

const testDialogVisible = ref(false);
const testLoading = ref(false);
const previewLoading = ref(false);
const testFormRef = ref<FormInstance>();
const testRow = ref<EmailTemplateItem | null>(null);
const testForm = ref({ channel_id: "", to_email: "" });
const testParamKeys = ref<string[]>([]);
const testParamValues = ref<Record<string, string>>({});
const previewSubject = ref("");
const previewHtml = ref("");

const testRules = computed<FormRules>(() => ({
  to_email: [
    { required: true, message: t("email.tplPlTestEmail"), trigger: "blur" },
    { type: "email", message: t("email.ruleEmail"), trigger: "blur" }
  ]
}));

/** 参数默认值：验证码填 123456、链接填示例地址、其余填 test，便于直接预览 */
const defaultParamValue = (key: string): string => {
  if (/code|captcha|otp/i.test(key)) return "123456";
  if (/url|link/i.test(key)) return "https://example.com";
  return "test";
};

const openTestDialog = (row: EmailTemplateItem) => {
  testRow.value = row;
  testForm.value = { channel_id: "", to_email: "" };
  const keys = parseParams(row.params_json);
  testParamKeys.value = keys;
  const values: Record<string, string> = {};
  keys.forEach(key => {
    values[key] = defaultParamValue(key);
  });
  testParamValues.value = values;
  previewSubject.value = "";
  previewHtml.value = "";
  testDialogVisible.value = true;
};

const collectParams = (): Record<string, string> => {
  const params: Record<string, string> = {};
  testParamKeys.value.forEach(key => {
    params[key] = (testParamValues.value[key] || "").trim();
  });
  return params;
};

const handlePreview = async () => {
  if (!testRow.value) return;
  previewLoading.value = true;
  try {
    const res = await templatePreview({
      template_id: testRow.value.id,
      params: collectParams()
    });
    if (isOk(res) && res.data) {
      previewSubject.value = res.data.subject;
      previewHtml.value = res.data.html;
    } else {
      ElMessage.error(errText(res, t("email.previewFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("email.previewFail")));
  } finally {
    previewLoading.value = false;
  }
};

const handleTestSend = async () => {
  if (!testFormRef.value || !testRow.value) return;
  let valid = false;
  try {
    valid = await testFormRef.value.validate();
  } catch {
    valid = false;
  }
  if (!valid) return;
  testLoading.value = true;
  try {
    const res = await templateTestSend({
      template_id: testRow.value.id,
      channel_id: testForm.value.channel_id || undefined,
      to_email: testForm.value.to_email,
      params: collectParams()
    });
    if (isOk(res)) {
      ElMessage.success(
        t("email.tplTestSuc", {
          name: testRow.value.scene_name || testRow.value.scene
        })
      );
      testDialogVisible.value = false;
    } else {
      ElMessage.error(errText(res, t("email.sendFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("email.sendFail")));
  } finally {
    testLoading.value = false;
  }
};

const { tableData, total, loading, paginationRef, fetchList } =
  useTablePage<EmailTemplateItem>(async ({ page, pageSize }) => {
    try {
      const res = await templatePage({ page, page_size: pageSize });
      if (isOk(res)) {
        return {
          items: res.data?.items || [],
          total: res.data?.total || 0
        };
      }
      ElMessage.error(errText(res, t("email.tplLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("email.tplLoadFail")));
    }
    return null;
  });

const handleRefresh = () => paginationRef.value?.refresh();

onMounted(fetchChannelOptions);
</script>

<template>
  <PageLayout :title="t('email.tplPageTitle')" :desc="t('email.tplPageDesc')">
    <PureDataTable
      :key="locale"
      :title="t('email.tplListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      :adaptive="false"
      @refresh="handleRefresh"
    >
      <template #buttons>
        <el-button
          v-auth="'email:template:add'"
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
          v-auth="'email:template:testSend'"
          type="primary"
          underline="never"
          @click="openTestDialog(asTemplateRow(row))"
        >
          {{ t("email.testSend") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'email:template:edit'"
          type="primary"
          underline="never"
          @click="openEditDialog(asTemplateRow(row))"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'email:template:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(asTemplateRow(row))"
        >
          {{ t("common.delete") }}
        </el-link>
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

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('email.tplEditDialog') : t('email.tplAddDialog')"
      width="94%"
      style="max-width: 1180px"
      top="3vh"
      class="template-dialog"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-width="auto"
      >
        <div class="template-layout">
          <div class="template-form">
            <div class="template-meta">
              <el-form-item :label="t('email.sceneIdentifier')" prop="scene">
                <el-input
                  v-model="formData.scene"
                  :placeholder="t('email.tplPlScene')"
                />
              </el-form-item>
              <el-form-item :label="t('email.sceneName')" prop="scene_name">
                <el-input
                  v-model="formData.scene_name"
                  :placeholder="t('email.tplPlSceneName')"
                />
              </el-form-item>
            </div>
            <el-form-item :label="t('email.subject')" prop="subject">
              <el-input
                v-model="formData.subject"
                maxlength="255"
                show-word-limit
                :placeholder="t('email.tplPlSubject')"
              />
            </el-form-item>

            <el-form-item :label="t('email.templateContent')">
              <div class="editor-field">
                <div class="editor-field-tip">
                  {{ t("email.tplEditorHtmlHint") }}
                </div>
                <RichEditor v-model="formData.content" :params="formParams" />
              </div>
            </el-form-item>

            <div class="template-meta">
              <el-form-item :label="t('email.params')">
                <div class="params-wrap">
                  <template v-if="formParams.length">
                    <el-tag
                      v-for="param in formParams"
                      :key="param"
                      effect="plain"
                      size="small"
                      class="param-tag"
                    >
                      {{ param }}
                    </el-tag>
                  </template>
                  <span v-else class="param-empty">
                    {{ t("email.tplNoParams") }}
                  </span>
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
            </div>
            <el-form-item :label="t('common.remark')" prop="remark">
              <el-input
                v-model="formData.remark"
                type="textarea"
                :rows="2"
                :placeholder="t('email.plRemark')"
              />
            </el-form-item>
          </div>

          <div class="template-preview">
            <div class="pane-header">
              <span class="pane-title">{{ t("email.previewTitle") }}</span>
              <span class="pane-hint">{{
                t("email.tplEditorPreviewHint")
              }}</span>
            </div>
            <div class="preview-subject">
              <span class="preview-subject-label"
                >{{ t("email.subject") }}：</span
              >
              <span class="preview-subject-text">{{
                formData.subject || "-"
              }}</span>
            </div>
            <iframe
              v-if="!previewEmpty"
              :srcdoc="livePreviewDoc"
              sandbox=""
              class="template-preview-frame"
            />
            <el-empty
              v-else
              :description="t('email.editorPreviewEmpty')"
              class="preview-empty"
            />
          </div>
        </div>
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
      :title="t('email.testSend')"
      width="760px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-alert
        v-if="testRow"
        type="info"
        :closable="false"
        show-icon
        class="test-tip"
        :title="`${testRow.scene_name || testRow.scene} · ${testRow.subject}`"
      />
      <el-form
        ref="testFormRef"
        :model="testForm"
        :rules="testRules"
        label-width="auto"
      >
        <el-form-item :label="t('email.channel')">
          <el-select
            v-model="testForm.channel_id"
            :placeholder="t('email.defaultChannelAuto')"
            clearable
            style="width: 90%"
          >
            <el-option
              v-for="option in channelOptions"
              :key="option.id"
              :label="`${option.name}（${option.provider_name}）`"
              :value="option.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('email.toEmail')" prop="to_email">
          <el-input
            v-model="testForm.to_email"
            :placeholder="t('email.tplPlTestEmail')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item
          v-for="key in testParamKeys"
          :key="key"
          :label="key"
          :prop="key"
        >
          <el-input
            v-model="testParamValues[key]"
            :placeholder="t('email.tplPlParamValue', { key })"
            style="width: 90%"
          />
        </el-form-item>
      </el-form>

      <div class="preview-box">
        <div class="preview-header">
          <span class="preview-title">{{ t("email.previewTitle") }}</span>
          <span class="preview-hint">{{ t("email.tplPreviewHint") }}</span>
          <el-button
            size="small"
            :loading="previewLoading"
            @click="handlePreview"
          >
            {{ t("email.preview") }}
          </el-button>
        </div>
        <div v-if="previewSubject" class="preview-subject">
          {{ previewSubject }}
        </div>
        <iframe
          v-if="previewHtml"
          :srcdoc="previewHtml"
          sandbox=""
          class="preview-frame"
        />
      </div>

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
            {{ t("email.send") }}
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

.param-empty {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.test-tip {
  margin-bottom: 16px;
}

:deep(.template-dialog .el-dialog__body) {
  max-height: calc(100vh - 120px);
  overflow-y: auto;
}

.template-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  gap: 24px;
  height: calc(100vh - 160px);
  min-height: 520px;
  max-height: 780px;
}

.template-form {
  min-width: 0;
  padding-right: 4px;
  overflow-y: auto;
}

.template-preview {
  display: flex;
  flex-direction: column;
  min-width: 0;
  height: 100%;
  padding-left: 24px;
  border-left: 1px solid var(--el-border-color-lighter);
}

.template-meta {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 24px;
}

.editor-field {
  width: 100%;
}

.editor-field-tip {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.template-form :deep(.editor-surface) {
  height: 320px;
}

.template-form :deep(.email-editor-content) {
  min-height: 320px;
}

.template-form :deep(.source-input textarea) {
  height: 320px;
}

.pane-header {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 8px;
}

.pane-title {
  font-weight: 600;
}

.pane-hint {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.preview-subject {
  display: flex;
  gap: 4px;
  margin-bottom: 8px;
  overflow: hidden;
  font-weight: 500;
  white-space: nowrap;
}

.preview-subject-label {
  flex: none;
  color: var(--el-text-color-secondary);
}

.preview-subject-text {
  overflow: hidden;
  text-overflow: ellipsis;
}

.template-preview-frame {
  flex: 1;
  width: 100%;
  min-height: 0;
  background: #fff;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

.preview-empty {
  flex: 1;
  min-height: 200px;
  border: 1px dashed var(--el-border-color);
  border-radius: var(--axon-radius-xs, 6px);
}

.params-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 0;
}

@media (width <= 900px) {
  .template-layout {
    grid-template-columns: 1fr;
    height: auto;
    min-height: 0;
  }

  .template-form {
    padding-right: 0;
    overflow: visible;
  }

  .template-preview {
    height: 420px;
    padding-top: 16px;
    padding-left: 0;
    margin-top: 16px;
    border-top: 1px solid var(--el-border-color-lighter);
    border-left: 0;
  }

  .template-meta {
    grid-template-columns: 1fr;
  }
}

.preview-box {
  padding-top: 12px;
  margin-top: 8px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.preview-header {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 8px;
}

.preview-title {
  font-weight: 600;
}

.preview-hint {
  flex: 1;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.preview-frame {
  width: 100%;
  height: 340px;
  background: #fff;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}
</style>
