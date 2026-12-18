<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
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
import { type ColumnItem } from "@/types/table";
import {
  payChannelCreate,
  payChannelDelete,
  payChannelList,
  payChannelTest,
  payChannelUpdate,
  type PayChannelItem,
  type PayChannelPayload
} from "@/api/pay";

defineOptions({ name: "PayChannelPage" });

const { t, locale } = useI18n();

const tableData = ref<PayChannelItem[]>([]);
const loading = ref(false);
const statusSwitching = ref(false);
/** 区分用户点击与组件挂载时的程序性 change；后者直接忽略 */
const statusUserChange = ref(false);
const markStatusUserChange = () => {
  statusUserChange.value = true;
  return true;
};

const columns = ref<ColumnItem[]>([
  { label: "common.name", prop: "name", minWidth: 120, hide: false },
  {
    label: "pay.colType",
    prop: "driver_name",
    minWidth: 140,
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
  { label: "pay.colAppId", prop: "app_id", minWidth: 170, hide: false },
  { label: "pay.colMchId", prop: "mch_id", width: 150, hide: false },
  { label: "pay.colNotifyUrl", prop: "notify_url", minWidth: 230, hide: false },
  {
    label: "common.remark",
    prop: "remark",
    showOverflowTooltip: true,
    hide: false
  },
  { label: "common.updateTime", prop: "updated_at", width: 170, hide: false },
  {
    label: "common.action",
    prop: "action",
    minWidth: 170,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set(["driver_name", "status", "action"]);

const FORMATTERS: Record<string, (row: any) => string> = {
  app_id: row => row.app_id || "-",
  mch_id: row => row.mch_id || "-",
  notify_url: row => row.notify_url || "-",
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
const isChannelList = (data: unknown): data is PayChannelItem[] =>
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
    const res = await payChannelList();
    if (isOk(res)) {
      tableData.value = isChannelList(res.data) ? res.data : [];
    } else {
      ElMessage.error(errText(res, t("pay.loadListFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("pay.loadListFail")));
  } finally {
    loading.value = false;
  }
};

// ==================== 新增 / 编辑 ====================

const driverOptions = ref([
  { label: "pay.driverWechat", value: "wechat" },
  { label: "pay.driverAlipay", value: "alipay" },
  { label: "pay.driverMock", value: "mock" }
]);

/** 驱动代码 -> 词表键(列内 driver 标签渲染用) */
const driverLabelKey = (code: string) =>
  driverOptions.value.find(o => o.value === code)?.label ?? "";

interface ChannelForm {
  id: string | null;
  name: string;
  driver: string;
  status: string;
  app_id: string;
  /** 微信专用 */
  mch_id: string;
  api_v3_key: string;
  merchant_serial_no: string;
  merchant_private_key: string;
  /** 支付宝专用 */
  app_private_key: string;
  alipay_public_key: string;
  gateway: string;
  /** 通用 */
  notify_url: string;
  remark: string;
}

const defaultForm = (): ChannelForm => ({
  id: null,
  name: "",
  driver: "wechat",
  status: "Y",
  app_id: "",
  mch_id: "",
  api_v3_key: "",
  merchant_serial_no: "",
  merchant_private_key: "",
  app_private_key: "",
  alipay_public_key: "",
  gateway: "",
  notify_url: "",
  remark: ""
});

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref<FormInstance>();
const isEdit = ref(false);

const formData = ref<ChannelForm>(defaultForm());

/** 表单校验规则随支付类型变化：新增按驱动必填，编辑时密钥类留空=不修改 */
const rules = computed<FormRules>(() => {
  const driver = formData.value.driver;
  if (driver === "mock") {
    // Mock(开发测试)驱动无需任何凭据与回调地址
    return {
      name: [{ required: true, message: t("pay.ruleNameReq"), trigger: "blur" }]
    };
  }
  const next: FormRules = {
    name: [{ required: true, message: t("pay.ruleNameReq"), trigger: "blur" }],
    app_id: [
      {
        required: true,
        message:
          driver === "wechat"
            ? t("pay.ruleAppIdWechatReq")
            : t("pay.ruleAppIdAlipayReq"),
        trigger: "blur"
      }
    ],
    notify_url: [
      { required: true, message: t("pay.ruleNotifyUrlReq"), trigger: "blur" }
    ]
  };
  if (!isEdit.value) {
    if (driver === "wechat") {
      next.mch_id = [
        { required: true, message: t("pay.ruleMchIdReq"), trigger: "blur" }
      ];
      next.api_v3_key = [
        { required: true, message: t("pay.ruleApiV3KeyReq"), trigger: "blur" }
      ];
      next.merchant_serial_no = [
        { required: true, message: t("pay.ruleSerialNoReq"), trigger: "blur" }
      ];
      next.merchant_private_key = [
        { required: true, message: t("pay.rulePrivateKeyReq"), trigger: "blur" }
      ];
    } else {
      next.app_private_key = [
        {
          required: true,
          message: t("pay.ruleAppPrivateKeyReq"),
          trigger: "blur"
        }
      ];
      next.alipay_public_key = [
        {
          required: true,
          message: t("pay.ruleAlipayPublicKeyReq"),
          trigger: "blur"
        }
      ];
    }
  }
  return next;
});

const openCreateDialog = () => {
  isEdit.value = false;
  formData.value = defaultForm();
  dialogVisible.value = true;
};

const openEditDialog = (row: any) => {
  isEdit.value = true;
  formData.value = {
    id: row.id,
    name: row.name,
    driver: row.driver,
    status: row.status,
    app_id: row.app_id,
    mch_id: row.mch_id,
    api_v3_key: "",
    merchant_serial_no: row.merchant_serial_no,
    merchant_private_key: "",
    app_private_key: "",
    alipay_public_key: "",
    gateway: row.gateway,
    notify_url: row.notify_url,
    remark: row.remark
  };
  dialogVisible.value = true;
};

/** 切换支付类型：清空另一类型的专属字段 */
const handleDriverChange = (val: string | number | boolean) => {
  formData.value.driver = String(val);
  if (formData.value.driver === "wechat") {
    formData.value.app_private_key = "";
    formData.value.alipay_public_key = "";
    formData.value.gateway = "";
  } else {
    formData.value.mch_id = "";
    formData.value.api_v3_key = "";
    formData.value.merchant_serial_no = "";
    formData.value.merchant_private_key = "";
  }
  if (formData.value.driver === "mock") {
    // mock 无凭据:清空公共凭据字段,避免提交假值
    formData.value.app_id = "";
    formData.value.notify_url = "";
  }
};

const buildPayload = (): PayChannelPayload => {
  const form = formData.value;
  const payload: PayChannelPayload = {
    name: form.name,
    status: form.status,
    app_id: form.app_id,
    mch_id: form.mch_id,
    api_v3_key: form.api_v3_key,
    merchant_serial_no: form.merchant_serial_no,
    merchant_private_key: form.merchant_private_key,
    app_private_key: form.app_private_key,
    alipay_public_key: form.alipay_public_key,
    gateway: form.gateway,
    notify_url: form.notify_url,
    remark: form.remark
  };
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
      ? await payChannelUpdate(buildPayload())
      : await payChannelCreate(buildPayload());
    if (isOk(res)) {
      ElMessage.success(isEdit.value ? t("pay.msgEdit") : t("pay.msgCreate"));
      dialogVisible.value = false;
      fetchChannelList();
    } else {
      ElMessage.error(errText(res, t("pay.saveFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("pay.saveFail")));
  } finally {
    dialogLoading.value = false;
  }
};

// ==================== 行内操作 ====================

/**
 * 行内启停用：密钥/私钥必须置空，避免把脱敏回显值提交回后端覆盖真实密钥；
 * 支付类型不随开关变更
 */
const handleStatusChange = async (row: any) => {
  if (!statusUserChange.value) return;
  statusUserChange.value = false;
  if (statusSwitching.value) return;
  statusSwitching.value = true;
  try {
    const res = await payChannelUpdate({
      id: row.id,
      name: row.name,
      status: row.status,
      app_id: row.app_id,
      mch_id: row.mch_id,
      api_v3_key: "",
      merchant_serial_no: row.merchant_serial_no,
      merchant_private_key: "",
      app_private_key: "",
      alipay_public_key: "",
      gateway: row.gateway,
      notify_url: row.notify_url,
      remark: row.remark
    });
    if (isOk(res)) {
      ElMessage.success(
        row.status === "Y" ? t("pay.msgEnabled") : t("pay.msgDisabled")
      );
      fetchChannelList();
    } else {
      row.status = row.status === "Y" ? "N" : "Y";
      ElMessage.error(errText(res, t("pay.toggleStatusFail")));
    }
  } catch (error: unknown) {
    row.status = row.status === "Y" ? "N" : "Y";
    ElMessage.error(errorMessage(error, t("pay.toggleStatusFail")));
  } finally {
    statusSwitching.value = false;
  }
};
const handleTest = async (row: any) => {
  try {
    const res: any = await payChannelTest({ id: row.id });
    if (isOk(res)) {
      ElMessage.success(t("pay.testOk"));
    } else {
      ElMessage.error(errText(res, t("pay.testFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("pay.testFail")));
  }
};

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("pay.confirmDelete", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("pay.confirmOk"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      try {
        const res = await payChannelDelete(row.id);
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
  <PageLayout :title="t('pay.title')" :desc="t('pay.desc')">
    <PureDataTable
      :key="locale"
      :title="t('pay.listTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      @refresh="fetchChannelList"
    >
      <template #buttons>
        <el-button
          v-auth="'pay:channel:add'"
          type="primary"
          :icon="Plus"
          @click="openCreateDialog"
        >
          {{ t("common.add") }}
        </el-button>
      </template>
      <template #driver_name="{ row }">
        <el-tag effect="plain">{{ t(driverLabelKey(row.driver)) }}</el-tag>
      </template>
      <template #status="{ row }">
        <el-switch
          v-if="row.status === 'Y' || row.status === 'N'"
          v-model="row.status"
          active-value="Y"
          inactive-value="N"
          inline-prompt
          :active-text="t('pay.swOn')"
          :inactive-text="t('pay.swOff')"
          :disabled="statusSwitching"
          :style="{ width: '52px' }"
          :before-change="markStatusUserChange"
          @change="handleStatusChange(row)"
        />
        <span v-else>-</span>
      </template>
      <template #action="{ row }">
        <el-link
          v-auth="'pay:channel:edit'"
          type="primary"
          underline="never"
          @click="handleTest(row)"
        >
          {{ t("pay.test") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'pay:channel:edit'"
          type="primary"
          underline="never"
          @click="openEditDialog(row)"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'pay:channel:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(row)"
        >
          {{ t("common.delete") }}
        </el-link>
      </template>
      <template #empty>
        <el-empty :description="t('pay.noData')" :image-size="80" />
      </template>
    </PureDataTable>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('pay.dlgEdit') : t('pay.dlgAdd')"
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
        <el-form-item :label="t('pay.fName')" prop="name">
          <el-input
            v-model="formData.name"
            :placeholder="t('pay.plName')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('pay.fDriver')" prop="driver">
          <el-radio-group
            v-model="formData.driver"
            :disabled="isEdit"
            @change="handleDriverChange"
          >
            <el-radio-button
              v-for="option in driverOptions"
              :key="option.value"
              :value="option.value"
            >
              {{ t(option.label) }}
            </el-radio-button>
          </el-radio-group>
          <span v-if="isEdit" class="type-hint">{{
            t("pay.driverFixedTip")
          }}</span>
        </el-form-item>
        <el-form-item
          v-if="formData.driver !== 'mock'"
          label="AppID"
          prop="app_id"
        >
          <el-input
            v-model="formData.app_id"
            :placeholder="
              formData.driver === 'wechat'
                ? t('pay.plAppIdWechat')
                : t('pay.plAppIdAlipay')
            "
            style="width: 90%"
          />
        </el-form-item>

        <!-- 微信支付专属字段 -->
        <template v-if="formData.driver === 'wechat'">
          <el-form-item :label="t('pay.fMchId')" prop="mch_id">
            <el-input
              v-model="formData.mch_id"
              :placeholder="t('pay.plMchId')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('pay.fApiV3Key')" prop="api_v3_key">
            <el-input
              v-model="formData.api_v3_key"
              type="password"
              show-password
              :placeholder="
                isEdit ? t('pay.plApiV3KeyKeep') : t('pay.plApiV3Key')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('pay.fSerialNo')" prop="merchant_serial_no">
            <el-input
              v-model="formData.merchant_serial_no"
              :placeholder="t('pay.plSerialNo')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item
            :label="t('pay.fMerchantPrivateKey')"
            prop="merchant_private_key"
          >
            <el-input
              v-model="formData.merchant_private_key"
              type="textarea"
              :rows="4"
              :placeholder="
                isEdit ? t('pay.plPrivateKeyKeep') : t('pay.plPrivateKey')
              "
              style="width: 90%"
            />
          </el-form-item>
        </template>

        <!-- 支付宝专属字段 -->
        <template v-else-if="formData.driver === 'alipay'">
          <el-form-item :label="t('pay.fAppPrivateKey')" prop="app_private_key">
            <el-input
              v-model="formData.app_private_key"
              type="textarea"
              :rows="4"
              :placeholder="
                isEdit ? t('pay.plAppPrivateKeyKeep') : t('pay.plAppPrivateKey')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item
            :label="t('pay.fAlipayPublicKey')"
            prop="alipay_public_key"
          >
            <el-input
              v-model="formData.alipay_public_key"
              type="textarea"
              :rows="3"
              :placeholder="
                isEdit
                  ? t('pay.plAlipayPublicKeyKeep')
                  : t('pay.plAlipayPublicKey')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('pay.fGateway')" prop="gateway">
            <el-input
              v-model="formData.gateway"
              :placeholder="t('pay.plGateway')"
              style="width: 90%"
            />
          </el-form-item>
        </template>

        <el-form-item
          v-if="formData.driver !== 'mock'"
          :label="t('pay.fNotifyUrl')"
          prop="notify_url"
        >
          <el-input
            v-model="formData.notify_url"
            :placeholder="t('pay.plNotifyUrl')"
            style="width: 90%"
          />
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
          <span class="type-hint">{{ t("pay.fStatusHint") }}</span>
        </el-form-item>
        <el-form-item :label="t('common.remark')" prop="remark">
          <el-input
            v-model="formData.remark"
            type="textarea"
            :rows="2"
            :placeholder="t('pay.plRemark')"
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
