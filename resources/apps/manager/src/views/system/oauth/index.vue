<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import {
  ElMessage,
  ElMessageBox,
  type FormInstance,
  type FormRules
} from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { useI18n } from "vue-i18n";
import { type ColumnItem } from "@/types/table";
import {
  oauthChannelCreate,
  oauthChannelDelete,
  oauthChannelList,
  oauthChannelTest,
  oauthChannelUpdate,
  type OauthChannelItem,
  type OauthChannelPayload
} from "@/api/oauth";

defineOptions({ name: "OauthChannelPage" });

const { t, locale } = useI18n();

const tableData = ref<OauthChannelItem[]>([]);
const loading = ref(false);
const statusSwitching = ref(false);
/** 区分用户点击与组件挂载时的程序性 change；后者直接忽略 */
const statusUserChange = ref(false);
const markStatusUserChange = () => {
  statusUserChange.value = true;
  return true;
};

/** 平台标识 i18n key 映射(未知平台回退 driver_name / 原文) */
const DRIVER_LABEL_KEYS: Record<string, string> = {
  wechat: "oauthWechat",
  alipay: "oauthAlipay"
};

const driverLabelKey = (driver: string): string =>
  DRIVER_LABEL_KEYS[driver] || "";

// label 存 i18n key,列头模板用 t(col.label) 渲染,语言切换即时生效
const columns = ref<ColumnItem[]>([
  {
    label: "system.oauthChannelName",
    prop: "name",
    minWidth: 150,
    hide: false
  },
  {
    label: "system.oauthColPlatform",
    prop: "driver_name",
    minWidth: 110,
    align: "center",
    hide: false
  },
  {
    label: "common.status",
    prop: "status",
    minWidth: 90,
    align: "center",
    hide: false
  },
  {
    label: "system.oauthAppId",
    prop: "app_id",
    minWidth: 170,
    hide: false
  },
  {
    label: "system.oauthColSecret",
    prop: "secret",
    minWidth: 240,
    hide: false
  },
  {
    label: "common.remark",
    prop: "remark",
    showOverflowTooltip: true,
    hide: false
  },
  {
    label: "common.updateTime",
    prop: "updated_at",
    minWidth: 170,
    hide: false
  },
  {
    label: "common.action",
    prop: "action",
    minWidth: 130,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["driver_name", "status", "secret", "action"]);

const FORMATTERS: Record<string, (row: any) => string> = {
  app_id: row => row.app_id || "-",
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

/** 运行时校验列表响应是否为本页渠道行结构 */
const isChannelList = (data: unknown): data is OauthChannelItem[] =>
  Array.isArray(data) &&
  data.every(
    item =>
      typeof item === "object" &&
      item !== null &&
      "id" in item &&
      "name" in item
  );

const fetchChannelList = async () => {
  loading.value = true;
  try {
    const res = await oauthChannelList();
    if (isOk(res)) {
      tableData.value = isChannelList(res.data) ? res.data : [];
    } else {
      ElMessage.error(errText(res, t("system.oauthLoadFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.oauthLoadFail")));
  } finally {
    loading.value = false;
  }
};

const driverLabel = (row: OauthChannelItem) => {
  const key = driverLabelKey(row.driver);
  return row.driver_name || (key ? t(`system.${key}`) : row.driver);
};

/** 密钥状态列：按平台展示脱敏后的密钥/私钥配置状态 */
const secretState = (row: OauthChannelItem) => {
  if (row.driver === "wechat") {
    return row.app_secret
      ? t("system.oauthSecretWechat", { val: row.app_secret })
      : t("system.oauthSecretWechatMissing");
  }
  if (row.driver === "alipay") {
    return row.private_key
      ? t("system.oauthSecretAlipay", { val: row.private_key })
      : t("system.oauthSecretAlipayMissing");
  }
  return row.app_secret || row.private_key || t("system.oauthSecretNone");
};

// ==================== 新增 / 编辑 ====================

const driverOptions = computed(() => [
  { label: t("system.oauthWechat"), value: "wechat" },
  { label: t("system.oauthAlipay"), value: "alipay" }
]);

interface ChannelForm {
  id: string | null;
  name: string;
  driver: string;
  status: string;
  app_id: string;
  /** 微信专用 */
  app_secret: string;
  /** 支付宝专用（PEM 私钥） */
  private_key: string;
  /** 支付宝 extra_json 结构化字段 */
  alipay_public_key: string;
  gateway: string;
  /** 通用 */
  remark: string;
}

const defaultForm = (): ChannelForm => ({
  id: null,
  name: "",
  driver: "wechat",
  status: "Y",
  app_id: "",
  app_secret: "",
  private_key: "",
  alipay_public_key: "",
  gateway: "",
  remark: ""
});

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref<FormInstance>();
const isEdit = ref(false);

const formData = ref<ChannelForm>(defaultForm());

/** 编辑时密钥类字段是否已配置（用于「已配置，留空保持不变」占位提示） */
const secretConfigured = ref({
  app_secret: false,
  private_key: false,
  alipay_public_key: false
});

/** 表单校验规则：名称/平台必填；密钥类字段编辑留空=不修改，不强制必填 */
const rules = computed<FormRules>(() => {
  const next: FormRules = {
    name: [
      { required: true, message: t("system.oauthNameReq"), trigger: "blur" }
    ],
    driver: [
      { required: true, message: t("system.oauthDriverReq"), trigger: "change" }
    ]
  };
  return next;
});

const openCreateDialog = () => {
  isEdit.value = false;
  formData.value = defaultForm();
  secretConfigured.value = {
    app_secret: false,
    private_key: false,
    alipay_public_key: false
  };
  dialogVisible.value = true;
};

/** 展开 extra_json 为结构化字段（支付宝公钥/网关）；非法 JSON 回退为空 */
const parseExtraJSON = (
  raw: string
): { alipay_public_key: string; gateway: string } => {
  if (!raw) return { alipay_public_key: "", gateway: "" };
  try {
    const obj = JSON.parse(raw);
    return {
      alipay_public_key:
        typeof obj.alipay_public_key === "string" ? obj.alipay_public_key : "",
      gateway: typeof obj.gateway === "string" ? obj.gateway : ""
    };
  } catch {
    return { alipay_public_key: "", gateway: "" };
  }
};

const openEditDialog = (row: OauthChannelItem) => {
  isEdit.value = true;
  const extra = parseExtraJSON(row.extra_json);
  // 以默认表单为底:密钥类字段(含支付宝公钥)一律留空,留空=保持后端原值。
  // 列表回显的是脱敏值,回填会被当成新凭据;公钥为空时后端合并语义保留旧值,
  // 因此保存一次不会再清空已配置的公钥。
  formData.value = {
    ...defaultForm(),
    id: row.id,
    name: row.name,
    driver: row.driver,
    status: row.status,
    app_id: row.app_id,
    gateway: extra.gateway,
    remark: row.remark
  };
  secretConfigured.value = {
    app_secret: !!row.app_secret,
    private_key: !!row.private_key,
    alipay_public_key: !!extra.alipay_public_key
  };
  dialogVisible.value = true;
};

/** 切换平台：清空另一平台专属字段与结构化字段 */
const handleDriverChange = (val: string | number | boolean) => {
  formData.value.driver = String(val);
  formData.value.app_secret = "";
  formData.value.private_key = "";
  formData.value.alipay_public_key = "";
  formData.value.gateway = "";
  secretConfigured.value = {
    app_secret: false,
    private_key: false,
    alipay_public_key: false
  };
};

/**
 * 组装支付宝 extra_json:只提交本次真正填写的字段。
 * 公钥留空时不提交该键(后端 MergeExtraJSON 语义:敏感键空值保留旧值),
 * 避免任何一次保存把已配置的公钥清空;gateway 由用户显式维护,始终提交。
 */
const buildExtraJSON = () => {
  const extra: Record<string, string> = { gateway: formData.value.gateway };
  const publicKey = formData.value.alipay_public_key.trim();
  if (publicKey) extra.alipay_public_key = publicKey;
  return JSON.stringify(extra);
};

const buildPayload = (): OauthChannelPayload => {
  const form = formData.value;
  const payload: OauthChannelPayload = {
    name: form.name,
    status: form.status,
    app_id: form.app_id,
    app_secret: form.app_secret,
    private_key: form.private_key,
    remark: form.remark
  };
  // extra_json 仅支付宝使用；微信保持空
  payload.extra_json = form.driver === "alipay" ? buildExtraJSON() : "";
  if (isEdit.value && form.id) {
    payload.id = form.id;
  } else {
    payload.driver = form.driver;
  }
  return payload;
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
    const res = isEdit.value
      ? await oauthChannelUpdate(buildPayload())
      : await oauthChannelCreate(buildPayload());
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("system.oauthEditOk") : t("system.oauthCreateOk")
      );
      dialogVisible.value = false;
      fetchChannelList();
    } else {
      ElMessage.error(errText(res, t("system.oauthSaveFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("system.oauthSaveFail")));
  } finally {
    dialogLoading.value = false;
  }
};

// ==================== 行内操作 ====================

/**
 * 行内启停只改 status：app_secret/private_key 留空保持原值（脱敏值不回传）；
 * extra_json 传空串，后端合并语义下等于「保持原值」，已配置的支付宝公钥/网关不会被清空。
 * 平台标识(driver)不随开关变更。
 */
const handleStatusChange = async (row: OauthChannelItem) => {
  if (!statusUserChange.value) return;
  statusUserChange.value = false;
  if (statusSwitching.value) return;
  statusSwitching.value = true;
  try {
    const res = await oauthChannelUpdate({
      id: row.id,
      name: row.name,
      status: row.status,
      app_id: row.app_id,
      app_secret: "",
      private_key: "",
      extra_json: "",
      remark: row.remark
    });
    if (isOk(res)) {
      ElMessage.success(
        row.status === "Y"
          ? t("system.oauthStatusEnabled")
          : t("system.oauthStatusDisabled")
      );
      fetchChannelList();
    } else {
      row.status = row.status === "Y" ? "N" : "Y";
      ElMessage.error(errText(res, t("system.oauthSwitchFail")));
    }
  } catch (error: unknown) {
    row.status = row.status === "Y" ? "N" : "Y";
    ElMessage.error(errorMessage(error, t("system.oauthSwitchFail")));
  } finally {
    statusSwitching.value = false;
  }
};
const handleTest = async (row: OauthChannelItem) => {
  try {
    const res: any = await oauthChannelTest({ id: row.id });
    if (isOk(res)) {
      ElMessage.success(t("system.oauthTestOk"));
    } else {
      ElMessage.error(errText(res, t("system.oauthTestFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.oauthTestFail")));
  }
};

const handleDelete = (row: OauthChannelItem) => {
  ElMessageBox.confirm(
    t("system.oauthDeleteConfirm", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("system.oauthConfirm"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      try {
        const res = await oauthChannelDelete(row.id);
        if (isOk(res)) {
          ElMessage.success(t("common.deleteSuccess"));
          fetchChannelList();
        } else {
          ElMessage.error(errText(res, t("common.deleteFail")));
        }
      } catch (error: unknown) {
        ElMessage.error(errorMessage(error, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

onMounted(fetchChannelList);
</script>

<template>
  <PageLayout :title="t('system.oauthTitle')" :desc="t('system.oauthDesc')">
    <PureDataTable
      :key="locale"
      :title="t('system.oauthListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      @refresh="fetchChannelList"
    >
      <template #buttons>
        <el-button
          v-auth="'oauth:channel:create'"
          type="primary"
          :icon="Plus"
          @click="openCreateDialog"
        >
          {{ t("common.add") }}
        </el-button>
      </template>

      <template #driver_name="{ row }">
        <el-tag effect="plain">{{
          driverLabel(row as OauthChannelItem)
        }}</el-tag>
      </template>

      <template #status="{ row }">
        <el-switch
          v-if="row.status === 'Y' || row.status === 'N'"
          v-model="row.status"
          active-value="Y"
          inactive-value="N"
          inline-prompt
          :active-text="t('system.oauthSwitchOn')"
          :inactive-text="t('system.oauthSwitchOff')"
          :disabled="statusSwitching"
          :style="{ width: '52px' }"
          :before-change="markStatusUserChange"
          @change="handleStatusChange(row as OauthChannelItem)"
        />
        <span v-else>-</span>
      </template>

      <template #secret="{ row }">
        {{ secretState(row as OauthChannelItem) }}
      </template>

      <template #action="{ row }">
        <el-link
          v-auth="'oauth:channel:update'"
          type="primary"
          underline="never"
          @click="handleTest(row as OauthChannelItem)"
        >
          {{ t("system.oauthTest") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'oauth:channel:update'"
          type="primary"
          underline="never"
          @click="openEditDialog(row as OauthChannelItem)"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'oauth:channel:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(row as OauthChannelItem)"
        >
          {{ t("common.delete") }}
        </el-link>
      </template>

      <template #empty>
        <el-empty :description="t('system.oauthNoData')" :image-size="80" />
      </template>
    </PureDataTable>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('system.oauthDialogEdit') : t('system.oauthDialogAdd')"
      width="640px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-width="auto"
      >
        <el-form-item :label="t('system.oauthChannelName')" prop="name">
          <el-input
            v-model="formData.name"
            :placeholder="t('system.oauthNamePlaceholder')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('system.oauthDriverLabel')" prop="driver">
          <el-select
            v-model="formData.driver"
            :disabled="isEdit"
            style="width: 90%"
            @change="handleDriverChange"
          >
            <el-option
              v-for="option in driverOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          <span v-if="isEdit" class="type-hint">{{
            t("system.oauthDriverFixedHint")
          }}</span>
        </el-form-item>
        <el-form-item :label="t('system.oauthAppId')" prop="app_id">
          <el-input
            v-model="formData.app_id"
            :placeholder="
              formData.driver === 'wechat'
                ? t('system.oauthAppIdWechat')
                : t('system.oauthAppIdAlipay')
            "
            style="width: 90%"
          />
        </el-form-item>

        <!-- 微信专属字段 -->
        <template v-if="formData.driver === 'wechat'">
          <el-form-item :label="t('system.oauthSecretField')" prop="app_secret">
            <el-input
              v-model="formData.app_secret"
              type="password"
              show-password
              :placeholder="
                secretConfigured.app_secret
                  ? t('system.oauthSecretKeep')
                  : t('system.oauthSecretWechatPh')
              "
              style="width: 90%"
            />
          </el-form-item>
        </template>

        <!-- 支付宝专属字段 -->
        <template v-else-if="formData.driver === 'alipay'">
          <el-form-item
            :label="t('system.oauthPrivateKeyField')"
            prop="private_key"
          >
            <el-input
              v-model="formData.private_key"
              type="textarea"
              :rows="4"
              :placeholder="
                secretConfigured.private_key
                  ? t('system.oauthSecretKeep')
                  : t('system.oauthPrivateKeyPh')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item
            :label="t('system.oauthAlipayPubField')"
            prop="alipay_public_key"
          >
            <el-input
              v-model="formData.alipay_public_key"
              type="textarea"
              :rows="3"
              :placeholder="
                secretConfigured.alipay_public_key
                  ? t('system.oauthSecretKeep')
                  : t('system.oauthAlipayPubPh')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('system.oauthGatewayField')" prop="gateway">
            <el-input
              v-model="formData.gateway"
              :placeholder="t('system.oauthGatewayPh')"
              style="width: 90%"
            />
          </el-form-item>
        </template>

        <el-form-item :label="t('common.status')" prop="status">
          <el-radio-group v-model="formData.status">
            <el-radio-button value="Y">{{
              t("common.enabled")
            }}</el-radio-button>
            <el-radio-button value="N">{{
              t("common.disabled")
            }}</el-radio-button>
          </el-radio-group>
          <span class="type-hint">{{ t("system.oauthStatusHint") }}</span>
        </el-form-item>
        <el-form-item :label="t('common.remark')" prop="remark">
          <el-input
            v-model="formData.remark"
            type="textarea"
            :rows="2"
            :placeholder="t('system.oauthRemarkPlaceholder')"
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
  </PageLayout>
</template>

<style scoped>
.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}

.type-hint {
  margin-left: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
