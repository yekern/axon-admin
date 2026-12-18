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
import {
  notifyAlertGet,
  notifyAlertSave,
  notifyCreate,
  notifyPage,
  type NotifyItem,
  type NotifyLevel
} from "@/api/notify";

defineOptions({ name: "NotifyPage" });

const { t, locale } = useI18n();
const activeTab = ref<"notice" | "alert">("notice");

/** 级别文案（info/success/warning/error） */
const levelLabel = (level: string) => {
  switch (level) {
    case "success":
      return t("system.notifyLevelSuccess");
    case "warning":
      return t("system.notifyLevelWarning");
    case "error":
      return t("system.notifyLevelError");
    default:
      return t("system.notifyLevelInfo");
  }
};

/** 级别标签色 */
const levelTagType = (level: string) => {
  switch (level) {
    case "success":
      return "success";
    case "warning":
      return "warning";
    case "error":
      return "danger";
    default:
      return "info";
  }
};

const levelOptions = computed(() => [
  { label: t("system.notifyLevelInfo"), value: "info" },
  { label: t("system.notifyLevelSuccess"), value: "success" },
  { label: t("system.notifyLevelWarning"), value: "warning" },
  { label: t("system.notifyLevelError"), value: "error" }
]);

// ==================== 发布通知 ====================

const publishFormRef = ref();
const publishing = ref(false);
const publishForm = reactive({
  title: "",
  level: "info" as NotifyLevel,
  link: "",
  content: ""
});
const publishRules = {
  title: [
    {
      required: true,
      message: t("system.notifyTitleRequired"),
      trigger: "blur"
    }
  ]
};

const handlePublish = async () => {
  const valid = await publishFormRef.value?.validate().catch(() => false);
  if (!valid) return;
  const link = publishForm.link.trim();
  if (
    link &&
    (!link.startsWith("/") || link.startsWith("//") || link.includes("://"))
  ) {
    ElMessage.error(t("system.notifyLinkInvalid"));
    return;
  }
  publishing.value = true;
  try {
    const res: any = await notifyCreate(
      {
        title: publishForm.title.trim(),
        content: publishForm.content.trim(),
        level: publishForm.level,
        link
      },
      crypto.randomUUID()
    );
    if (isOk(res)) {
      ElMessage.success(t("system.notifyPublishOk"));
      publishFormRef.value?.resetFields();
      refreshToFirst();
    } else {
      ElMessage.error(errText(res, t("system.notifyPublishFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.notifyPublishFail")));
  } finally {
    publishing.value = false;
  }
};

// ==================== 通知历史 ====================

const columns = ref<ColumnItem[]>([
  {
    label: "system.notifyColTime",
    prop: "created_at",
    width: 170,
    align: "center",
    hide: false
  },
  {
    label: "system.notifyColTitle",
    prop: "title",
    minWidth: 180,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "system.notifyColLevel",
    prop: "level",
    width: 90,
    align: "center",
    hide: false
  },
  {
    label: "system.notifyColCreator",
    prop: "created_by",
    width: 120,
    align: "center",
    hide: false
  },
  {
    label: "system.notifyColLink",
    prop: "link",
    minWidth: 160,
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "system.notifyColContent",
    prop: "content",
    minWidth: 240,
    showOverflowTooltip: true,
    hide: false
  }
]);

const SLOT_PROPS = new Set(["level"]);

const tableColumns = computed<TableColumns[]>(() =>
  columns.value.map(col => ({
    ...col,
    label: t(col.label),
    fixed: col.fixed === false ? undefined : col.fixed,
    slot: SLOT_PROPS.has(col.prop) ? col.prop : undefined,
    formatter:
      col.prop === "created_at"
        ? (row: any) => formatDateTime(row.created_at)
        : undefined
  }))
);

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<NotifyItem>(async ({ page, pageSize }) => {
    try {
      const res: any = await notifyPage({ page, page_size: pageSize });
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("system.notifyLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("system.notifyLoadFail")));
    }
    return null;
  });

const handleRefresh = () => (paginationRef.value as any)?.refresh();

// ==================== 告警设置 ====================

interface AlertForm {
  enabled: boolean;
  min_level: NotifyLevel;
  email_enabled: boolean;
  email_recipients: string[];
  webhook_enabled: boolean;
  webhook_url: string;
  webhook_secret: string;
  clear_webhook_secret: boolean;
}

const alertLoading = ref(false);
const alertSaving = ref(false);
const alertSecretSet = ref(false);
const alertForm = reactive<AlertForm>({
  enabled: false,
  min_level: "warning",
  email_enabled: false,
  email_recipients: [],
  webhook_enabled: false,
  webhook_url: "",
  webhook_secret: "",
  clear_webhook_secret: false
});

const loadAlert = async () => {
  alertLoading.value = true;
  try {
    const res: any = await notifyAlertGet();
    if (isOk(res) && res.data) {
      const data = res.data as any;
      alertForm.enabled = !!data.enabled;
      alertForm.min_level = data.min_level || "warning";
      alertForm.email_enabled = !!data.email_enabled;
      alertForm.email_recipients = Array.isArray(data.email_recipients)
        ? data.email_recipients
        : [];
      alertForm.webhook_enabled = !!data.webhook_enabled;
      alertForm.webhook_url = data.webhook_url || "";
      alertSecretSet.value = !!data.webhook_secret_set;
      alertForm.webhook_secret = "";
      alertForm.clear_webhook_secret = false;
    } else if (!isOk(res)) {
      ElMessage.error(errText(res, t("system.notifyAlertLoadFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.notifyAlertLoadFail")));
  } finally {
    alertLoading.value = false;
  }
};

const handleSaveAlert = async () => {
  if (alertForm.email_enabled && alertForm.email_recipients.length === 0) {
    ElMessage.error(t("system.notifyAlertEmailRequired"));
    return;
  }
  if (
    alertForm.webhook_enabled &&
    !/^https?:\/\/[^\s]+$/i.test(alertForm.webhook_url.trim())
  ) {
    ElMessage.error(t("system.notifyAlertWebhookRequired"));
    return;
  }
  alertSaving.value = true;
  try {
    const res: any = await notifyAlertSave({
      enabled: alertForm.enabled,
      min_level: alertForm.min_level,
      email_enabled: alertForm.email_enabled,
      email_recipients: alertForm.email_recipients,
      webhook_enabled: alertForm.webhook_enabled,
      webhook_url: alertForm.webhook_url.trim(),
      webhook_secret: alertForm.webhook_secret || undefined,
      clear_webhook_secret: alertForm.clear_webhook_secret
    });
    if (isOk(res)) {
      ElMessage.success(t("system.notifyAlertSaveOk"));
      await loadAlert();
    } else {
      ElMessage.error(errText(res, t("system.notifyAlertSaveFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.notifyAlertSaveFail")));
  } finally {
    alertSaving.value = false;
  }
};

onMounted(() => {
  refreshToFirst();
  loadAlert();
});
</script>

<template>
  <PageLayout
    :title="t('system.notifyPageTitle')"
    :desc="t('system.notifyPageDesc')"
  >
    <el-tabs v-model="activeTab" class="notify-tabs">
      <el-tab-pane :label="t('system.notifyTabNotice')" name="notice">
        <div class="notify-panel">
          <h3 class="notify-panel-title">
            {{ t("system.notifyPublishTitle") }}
          </h3>
          <el-form
            ref="publishFormRef"
            :model="publishForm"
            :rules="publishRules"
            label-width="88px"
            @submit.prevent
          >
            <el-row :gutter="16">
              <el-col :xs="24" :md="12">
                <el-form-item :label="t('system.notifyTitle')" prop="title">
                  <el-input
                    v-model="publishForm.title"
                    :placeholder="t('system.notifyTitlePl')"
                    maxlength="128"
                    show-word-limit
                    clearable
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :md="6">
                <el-form-item :label="t('system.notifyLevel')">
                  <el-select v-model="publishForm.level" style="width: 100%">
                    <el-option
                      v-for="item in levelOptions"
                      :key="item.value"
                      :label="item.label"
                      :value="item.value"
                    />
                  </el-select>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :md="6">
                <el-form-item :label="t('system.notifyLink')">
                  <el-input
                    v-model="publishForm.link"
                    :placeholder="t('system.notifyLinkPl')"
                    maxlength="255"
                    clearable
                  />
                </el-form-item>
              </el-col>
            </el-row>
            <el-form-item :label="t('system.notifyContent')">
              <el-input
                v-model="publishForm.content"
                type="textarea"
                :rows="3"
                :placeholder="t('system.notifyContentPl')"
                maxlength="1024"
                show-word-limit
              />
            </el-form-item>
            <el-form-item>
              <el-button
                v-auth="'notify:create'"
                type="primary"
                :loading="publishing"
                @click="handlePublish"
              >
                {{ t("system.notifyPublishBtn") }}
              </el-button>
            </el-form-item>
          </el-form>
        </div>

        <PureDataTable
          :key="locale"
          :title="t('system.notifyHistoryTitle')"
          :columns="tableColumns"
          :data="tableData"
          :loading="loading"
          :adaptive="false"
          @refresh="handleRefresh"
        >
          <template #level="{ row }">
            <el-tag :type="levelTagType(row.level)" effect="plain" size="small">
              {{ levelLabel(row.level) }}
            </el-tag>
          </template>
          <template #empty>
            <el-empty :description="t('system.notifyEmpty')" :image-size="80" />
          </template>
        </PureDataTable>

        <div class="notify-pagination">
          <RePagination
            ref="paginationRef"
            :total="total"
            :fetch-data="fetchList"
          />
        </div>
      </el-tab-pane>

      <el-tab-pane :label="t('system.notifyTabAlert')" name="alert">
        <div class="notify-panel">
          <h3 class="notify-panel-title">{{ t("system.notifyAlertTitle") }}</h3>
          <p class="notify-panel-desc">{{ t("system.notifyAlertDesc") }}</p>
          <el-form
            v-loading="alertLoading"
            :model="alertForm"
            label-width="150px"
            @submit.prevent
          >
            <el-form-item :label="t('system.notifyAlertEnabled')">
              <el-switch v-model="alertForm.enabled" />
            </el-form-item>
            <el-form-item :label="t('system.notifyAlertMinLevel')">
              <el-select v-model="alertForm.min_level" style="width: 220px">
                <el-option
                  v-for="item in levelOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('system.notifyAlertEmailEnabled')">
              <el-switch v-model="alertForm.email_enabled" />
            </el-form-item>
            <el-form-item
              v-if="alertForm.email_enabled"
              :label="t('system.notifyAlertRecipients')"
            >
              <el-select
                v-model="alertForm.email_recipients"
                multiple
                filterable
                allow-create
                default-first-option
                :reserve-keyword="false"
                :placeholder="t('system.notifyAlertRecipientsPl')"
                style="width: 100%"
              />
            </el-form-item>
            <el-form-item :label="t('system.notifyAlertWebhookEnabled')">
              <el-switch v-model="alertForm.webhook_enabled" />
            </el-form-item>
            <el-form-item
              v-if="alertForm.webhook_enabled"
              :label="t('system.notifyAlertWebhookURL')"
            >
              <el-input
                v-model="alertForm.webhook_url"
                :placeholder="t('system.notifyAlertWebhookURLPl')"
                maxlength="512"
                clearable
              />
            </el-form-item>
            <el-form-item
              v-if="alertForm.webhook_enabled"
              :label="t('system.notifyAlertSecret')"
            >
              <el-input
                v-model="alertForm.webhook_secret"
                type="password"
                show-password
                :placeholder="
                  alertSecretSet
                    ? t('system.notifyAlertSecretSet')
                    : t('system.notifyAlertSecretPl')
                "
                maxlength="128"
                clearable
              />
            </el-form-item>
            <el-form-item
              v-if="alertForm.webhook_enabled && alertSecretSet"
              label=" "
            >
              <el-checkbox v-model="alertForm.clear_webhook_secret">
                {{ t("system.notifyAlertClearSecret") }}
              </el-checkbox>
            </el-form-item>
            <el-form-item>
              <el-button
                v-auth="'notify:alert:save'"
                type="primary"
                :loading="alertSaving"
                @click="handleSaveAlert"
              >
                {{ t("system.notifyAlertSaveBtn") }}
              </el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>
    </el-tabs>
  </PageLayout>
</template>

<style scoped>
.notify-tabs {
  padding: 0 4px 4px;
}

.notify-panel {
  padding: 4px 4px 18px;
  margin-bottom: 18px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.notify-panel-title {
  margin: 0 0 14px;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.notify-panel-desc {
  margin: -6px 0 14px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.notify-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
