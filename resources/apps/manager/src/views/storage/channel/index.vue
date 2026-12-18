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
  storageChannelCreate,
  storageChannelDelete,
  storageChannelList,
  storageChannelSetDefault,
  storageChannelTest,
  storageChannelUpdate,
  type StorageChannelItem,
  type StorageChannelPayload
} from "@/api/storage";

defineOptions({ name: "StorageChannelPage" });

const { t, locale } = useI18n();

const tableData = ref<StorageChannelItem[]>([]);
const loading = ref(false);
const statusSwitching = ref(false);
/** 区分用户点击与组件挂载时的程序性 change；后者直接忽略 */
const statusUserChange = ref(false);
const markStatusUserChange = () => {
  statusUserChange.value = true;
  return true;
};

const columns = ref<ColumnItem[]>([
  { label: "common.name", prop: "name", minWidth: 140, hide: false },
  {
    label: "storage.colType",
    prop: "driver_name",
    minWidth: 180,
    align: "center",
    hide: false
  },
  { label: "storage.baseUrl", prop: "base_url", minWidth: 200, hide: false },
  {
    label: "common.status",
    prop: "status",
    width: 110,
    align: "center",
    hide: false
  },
  {
    label: "storage.colDefault",
    prop: "is_default",
    minWidth: 150,
    align: "center",
    hide: false
  },
  {
    label: "storage.colSecretKey",
    prop: "secret_key",
    width: 160,
    hide: false
  },
  {
    label: "common.remark",
    prop: "remark",
    showOverflowTooltip: true,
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

const SLOT_PROPS = new Set([
  "driver_name",
  "base_url",
  "status",
  "is_default",
  "action"
]);

const FORMATTERS: Record<string, (row: any) => string> = {
  secret_key: row => row.secret_key || "-",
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

/** 运行时校验列表响应是否为本页渠道行结构 */
const isChannelList = (data: unknown): data is StorageChannelItem[] =>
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
    const res = await storageChannelList();
    if (isOk(res)) {
      tableData.value = isChannelList(res.data) ? res.data : [];
    } else {
      ElMessage.error(errText(res, t("storage.loadListFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("storage.loadListFail")));
  } finally {
    loading.value = false;
  }
};

// ==================== 新增 / 编辑 ====================

const driverOptions = ref([
  { label: "storage.driverLocal", value: "local" },
  { label: "storage.driverQiniu", value: "qiniu" },
  { label: "storage.driverOss", value: "oss" },
  { label: "storage.driverCos", value: "cos" },
  { label: "storage.driverMinio", value: "minio" }
]);

/** 驱动代码 -> 词表键(列内 driver 标签渲染用) */
const driverLabelKey = (code: string) =>
  driverOptions.value.find(o => o.value === code)?.label ?? "";

/** 各驱动类型的专属表单字段（base_url 等公共字段切换驱动时保留） */
type ExtraField =
  "endpoint" | "region" | "access_key" | "secret_key" | "bucket";
const DRIVER_FIELDS: Record<string, ExtraField[]> = {
  // local:目录由 [storage.local] storage_path 定义、域名按访问地址推导,无专属字段
  local: [],
  qiniu: ["endpoint", "access_key", "secret_key", "bucket"],
  oss: ["endpoint", "region", "access_key", "secret_key", "bucket"],
  minio: ["endpoint", "access_key", "secret_key", "bucket"],
  cos: ["endpoint", "region", "access_key", "secret_key", "bucket"]
};
const ALL_EXTRA_FIELDS: ExtraField[] = [
  "endpoint",
  "region",
  "access_key",
  "secret_key",
  "bucket"
];

interface ChannelForm {
  id: string | null;
  name: string;
  driver: string;
  base_url: string;
  endpoint: string;
  region: string;
  access_key: string;
  secret_key: string;
  bucket: string;
  private_bucket: boolean;
  is_default: string;
  status: string;
  remark: string;
}

const defaultForm = (): ChannelForm => ({
  id: null,
  name: "",
  driver: "local",
  base_url: "",
  endpoint: "",
  region: "",
  access_key: "",
  secret_key: "",
  bucket: "",
  private_bucket: false,
  is_default: "N",
  status: "Y",
  remark: ""
});

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref<FormInstance>();
const isEdit = ref(false);
/** 编辑时的原行数据快照（驱动切换时回填对应字段组用） */
const editRow = ref<StorageChannelItem | null>(null);

const formData = ref<ChannelForm>(defaultForm());

/** 表单校验规则随驱动变化，与后端按驱动校验的必填项保持一致 */
const rules = computed<FormRules>(() => {
  const next: FormRules = {
    name: [
      { required: true, message: t("storage.ruleNameReq"), trigger: "blur" }
    ],
    // 访问域名仅云存储必填:本地存储按 [server] host / 访问域名自动推导
    base_url: [
      {
        required: formData.value.driver !== "local",
        message: t("storage.ruleBaseUrlReq"),
        trigger: "blur"
      }
    ]
  };
  if (formData.value.driver === "cos") {
    // COS endpoint 可留空(默认 https://<bucket>.cos.<region>.myqcloud.com)
    next.region = [
      {
        required: true,
        message: t("storage.ruleRegionReq"),
        trigger: "blur"
      }
    ];
    next.access_key = [
      {
        required: true,
        message: t("storage.ruleAccessKeyReq"),
        trigger: "blur"
      }
    ];
    next.bucket = [
      { required: true, message: t("storage.ruleBucketReq"), trigger: "blur" }
    ];
    if (!isEdit.value) {
      next.secret_key = [
        {
          required: true,
          message: t("storage.ruleSecretKeyReq"),
          trigger: "blur"
        }
      ];
    }
  }
  return next;
});

/**
 * 同步当前驱动对应的字段组：
 * 清空不属于该驱动的专属字段；编辑模式下按原行数据回填当前驱动字段组
 * （secret_key 始终留空，避免把脱敏值当作真实密钥提交）。
 */
const syncDriverFields = () => {
  const driver = formData.value.driver;
  const group = DRIVER_FIELDS[driver] ?? [];
  for (const key of ALL_EXTRA_FIELDS) {
    if (!group.includes(key)) {
      formData.value[key] = "";
    }
  }
  if (isEdit.value && editRow.value) {
    for (const key of group) {
      formData.value[key] =
        key === "secret_key" ? "" : (editRow.value[key] ?? "");
    }
  }
};

const openCreateDialog = () => {
  isEdit.value = false;
  editRow.value = null;
  formData.value = defaultForm();
  dialogVisible.value = true;
};

const openEditDialog = (row: any) => {
  isEdit.value = true;
  editRow.value = row;
  formData.value = {
    id: row.id,
    name: row.name,
    driver: row.driver,
    base_url: row.base_url,
    endpoint: row.endpoint,
    region: row.region,
    access_key: row.access_key,
    secret_key: "",
    bucket: row.bucket,
    private_bucket: row.private_bucket === true,
    is_default: row.is_default,
    status: row.status,
    remark: row.remark
  };
  // 非当前驱动字段保持空，避免把无关的历史字段一并提交
  syncDriverFields();
  dialogVisible.value = true;
};

/** 切换驱动：仅保留公共值（名称/访问域名/大小限制/默认/状态/备注） */
const handleDriverChange = (val: string | number | boolean) => {
  formData.value.driver = String(val);
  syncDriverFields();
};

const buildPayload = (): StorageChannelPayload => {
  const form = formData.value;
  const payload: StorageChannelPayload = {
    name: form.name,
    driver: form.driver,
    base_url: form.base_url,
    endpoint: form.endpoint,
    region: form.region,
    access_key: form.access_key,
    secret_key: form.secret_key,
    bucket: form.bucket,
    private_bucket: form.private_bucket,
    is_default: form.is_default,
    status: form.status,
    remark: form.remark
  };
  if (isEdit.value && form.id) {
    payload.id = form.id;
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
      ? await storageChannelUpdate(buildPayload())
      : await storageChannelCreate(buildPayload());
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("storage.msgEdit") : t("storage.msgCreate")
      );
      dialogVisible.value = false;
      fetchChannelList();
    } else {
      ElMessage.error(errText(res, t("storage.saveFail")));
    }
  } catch (error: unknown) {
    ElMessage.error(errorMessage(error, t("storage.saveFail")));
  } finally {
    dialogLoading.value = false;
  }
};

// ==================== 行内操作 ====================

const handleSetDefault = (row: any) => {
  ElMessageBox.confirm(
    t("storage.confirmSetDefault", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("storage.confirmOk"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      try {
        const res = await storageChannelSetDefault({ id: row.id });
        if (isOk(res)) {
          ElMessage.success(t("storage.msgSetDefault"));
          fetchChannelList();
        } else {
          ElMessage.error(errText(res, t("storage.setFail")));
        }
      } catch (error: unknown) {
        ElMessage.error(errorMessage(error, t("storage.setFail")));
      }
    })
    .catch(() => {});
};

/** 行内启停用：secret_key 必须置空，避免把脱敏密钥提交回后端覆盖真实密钥 */
const handleStatusChange = async (row: any) => {
  if (!statusUserChange.value) return;
  statusUserChange.value = false;
  if (statusSwitching.value) return;
  statusSwitching.value = true;
  try {
    const res = await storageChannelUpdate({
      ...row,
      secret_key: "",
      status: row.status
    });
    if (isOk(res)) {
      ElMessage.success(
        row.status === "Y" ? t("storage.msgEnabled") : t("storage.msgDisabled")
      );
      fetchChannelList();
    } else {
      row.status = row.status === "Y" ? "N" : "Y";
      ElMessage.error(errText(res, t("storage.toggleStatusFail")));
    }
  } catch (error: unknown) {
    row.status = row.status === "Y" ? "N" : "Y";
    ElMessage.error(errorMessage(error, t("storage.toggleStatusFail")));
  } finally {
    statusSwitching.value = false;
  }
};
const handleTest = async (row: any) => {
  try {
    const res: any = await storageChannelTest({ id: row.id });
    if (isOk(res)) {
      ElMessage.success(t("storage.testOk"));
    } else {
      ElMessage.error(errText(res, t("storage.testFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("storage.testFail")));
  }
};

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("storage.confirmDelete", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("storage.confirmOk"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      try {
        const res = await storageChannelDelete(row.id);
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
  <PageLayout :title="t('storage.title')" :desc="t('storage.desc')">
    <PureDataTable
      :key="locale"
      :title="t('storage.listTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      @refresh="fetchChannelList"
    >
      <template #buttons>
        <el-button
          v-auth="'storage:channel:add'"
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

      <template #base_url="{ row }">
        <span v-if="row.driver === 'local'" class="inherit-hint">{{
          t("storage.baseUrlAuto")
        }}</span>
        <span v-else>{{ row.base_url || "-" }}</span>
      </template>

      <template #status="{ row }">
        <el-switch
          v-if="row.status === 'Y' || row.status === 'N'"
          v-model="row.status"
          active-value="Y"
          inactive-value="N"
          inline-prompt
          :active-text="t('storage.swOn')"
          :inactive-text="t('storage.swOff')"
          :disabled="statusSwitching"
          :style="{ width: '52px' }"
          :before-change="markStatusUserChange"
          @change="handleStatusChange(row)"
        />
        <span v-else>-</span>
      </template>

      <template #is_default="{ row }">
        <el-tag v-if="row.is_default === 'Y'" effect="dark" type="success">
          {{ t("storage.tagDefault") }}
        </el-tag>
        <span v-else>-</span>
      </template>

      <template #action="{ row }">
        <template v-if="row.status === 'Y' && row.is_default !== 'Y'">
          <el-link
            v-auth="'storage:channel:setDefault'"
            type="primary"
            underline="never"
            @click="handleSetDefault(row)"
          >
            {{ t("storage.btnSetDefault") }}
          </el-link>
          <el-divider direction="vertical" />
        </template>
        <el-link
          v-auth="'storage:channel:edit'"
          type="primary"
          underline="never"
          @click="handleTest(row)"
        >
          {{ t("storage.test") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'storage:channel:edit'"
          type="primary"
          underline="never"
          @click="openEditDialog(row)"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'storage:channel:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(row)"
        >
          {{ t("common.delete") }}
        </el-link>
      </template>

      <template #empty>
        <el-empty :description="t('storage.noData')" :image-size="80" />
      </template>
    </PureDataTable>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('storage.dlgEdit') : t('storage.dlgAdd')"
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
        <el-form-item :label="t('storage.fName')" prop="name">
          <el-input
            v-model="formData.name"
            :placeholder="t('storage.plName')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('storage.fDriver')" prop="driver">
          <el-select
            v-model="formData.driver"
            style="width: 90%"
            @change="handleDriverChange"
          >
            <el-option
              v-for="option in driverOptions"
              :key="option.value"
              :label="t(option.label)"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item
          v-if="formData.driver !== 'local'"
          :label="t('storage.baseUrl')"
          prop="base_url"
        >
          <el-input
            v-model="formData.base_url"
            :placeholder="
              formData.driver === 'minio'
                ? t('storage.plBaseUrlMinio')
                : formData.driver === 'cos'
                  ? t('storage.plBaseUrlCos')
                  : t('storage.plBaseUrlDefault')
            "
            style="width: 90%"
          />
        </el-form-item>
        <template v-if="formData.driver !== 'local'">
          <el-form-item :label="t('storage.fEndpoint')" prop="endpoint">
            <el-input
              v-model="formData.endpoint"
              :placeholder="
                formData.driver === 'minio'
                  ? t('storage.plEndpointMinio')
                  : formData.driver === 'cos'
                    ? t('storage.plEndpointCos')
                    : t('storage.plEndpointDefault')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item
            v-if="formData.driver === 'oss' || formData.driver === 'cos'"
            label="Region"
            prop="region"
          >
            <el-input
              v-model="formData.region"
              :placeholder="
                formData.driver === 'cos'
                  ? t('storage.plRegionCos')
                  : t('storage.plRegionOss')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item label="AccessKey" prop="access_key">
            <el-input
              v-model="formData.access_key"
              :placeholder="t('storage.plAccessKey')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item label="SecretKey" prop="secret_key">
            <el-input
              v-model="formData.secret_key"
              type="password"
              show-password
              :placeholder="
                isEdit ? t('storage.plSecretKeyKeep') : t('storage.plSecretKey')
              "
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item label="Bucket" prop="bucket">
            <el-input
              v-model="formData.bucket"
              :placeholder="t('storage.plBucket')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('storage.fPrivateBucket')">
            <el-switch
              v-model="formData.private_bucket"
              :active-text="t('storage.yes')"
              :inactive-text="t('storage.no')"
              inline-prompt
              :style="{ width: '52px' }"
            />
            <div class="form-hint">
              {{ t("storage.privateBucketHint") }}
            </div>
          </el-form-item>
        </template>
        <el-form-item :label="t('storage.fIsDefault')" prop="is_default">
          <el-switch
            v-model="formData.is_default"
            active-value="Y"
            inactive-value="N"
            inline-prompt
            :active-text="t('storage.yes')"
            :inactive-text="t('storage.no')"
            :style="{ width: '52px' }"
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
        </el-form-item>
        <el-form-item :label="t('common.remark')" prop="remark">
          <el-input
            v-model="formData.remark"
            type="textarea"
            :rows="2"
            :placeholder="t('storage.plRemark')"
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

.inherit-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.form-hint {
  width: 100%;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}
</style>
