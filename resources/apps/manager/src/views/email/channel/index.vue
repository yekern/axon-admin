<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";
import { useI18n } from "vue-i18n";
import { Plus } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import {
  channelCreate,
  channelDelete,
  channelList,
  channelSetDefault,
  channelUpdate
} from "@/api/email";
import type { EmailChannelItem, EmailChannelPayload } from "@/api/email";
import {
  customPresetKey,
  emailProviderPresets,
  findPresetKey
} from "./presets";

defineOptions({ name: "EmailChannelPage" });

const { t, locale } = useI18n();

const tableData = ref<EmailChannelItem[]>([]);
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
    label: "email.provider",
    prop: "provider_name",
    width: 100,
    align: "center",
    hide: false
  },
  { label: "email.host", prop: "host", minWidth: 190, hide: false },
  {
    label: "email.encryption",
    prop: "encryption",
    width: 130,
    align: "center",
    hide: false
  },
  { label: "email.fromEmail", prop: "from_email", minWidth: 200, hide: false },
  {
    label: "email.defaultChannel",
    prop: "is_default",
    minWidth: 150,
    align: "center",
    hide: false
  },
  {
    label: "common.status",
    prop: "status",
    width: 110,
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
    minWidth: 170,
    fixed: "right",
    hide: false
  }
]);

const SLOT_PROPS = new Set([
  "provider_name",
  "host",
  "encryption",
  "from_email",
  "is_default",
  "status",
  "action"
]);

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

/** el-table 插槽行类型为 DefaultRow；数据源已由 tableData 约束，此处仅补回类型 */
const asChannelRow = (row: unknown): EmailChannelItem =>
  row as EmailChannelItem;

const fetchChannelList = async () => {
  loading.value = true;
  try {
    const res = await channelList();
    if (isOk(res)) {
      tableData.value = res.data || [];
    } else {
      ElMessage.error(errText(res, t("email.chLoadFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("email.chLoadFail")));
  } finally {
    loading.value = false;
  }
};

// ==================== 新增 / 编辑 ====================

const providerOptions = computed(() => [
  { label: t("email.providerSmtp"), value: "smtp" },
  { label: t("email.providerMock"), value: "mock" }
]);

const encryptionOptions = computed(() => [
  { label: t("email.encryptionSsl"), value: "ssl" },
  { label: t("email.encryptionTls"), value: "tls" },
  { label: t("email.encryptionNone"), value: "none" }
]);

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref<FormInstance>();
const isEdit = ref(false);
const presetKey = ref(customPresetKey);

const activePreset = computed(() =>
  emailProviderPresets.find(item => item.key === presetKey.value)
);

const activePresetHint = computed(() =>
  activePreset.value ? t(activePreset.value.hintKey) : ""
);

const defaultForm = (): EmailChannelPayload => ({
  id: undefined,
  name: "",
  provider: "smtp",
  host: "",
  port: 465,
  username: "",
  password: "",
  encryption: "ssl",
  from_name: "",
  from_email: "",
  is_default: "N",
  status: "Y",
  remark: ""
});

const formData = ref<EmailChannelPayload>(defaultForm());

const rules = computed<FormRules>(() => {
  const next: FormRules = {
    name: [{ required: true, message: t("email.chPlName"), trigger: "blur" }],
    provider: [
      { required: true, message: t("email.plChannel"), trigger: "change" }
    ],
    from_email: [
      { required: true, message: t("email.chPlFromEmail"), trigger: "blur" },
      { type: "email", message: t("email.ruleEmail"), trigger: "blur" }
    ]
  };
  if (formData.value.provider === "smtp") {
    next.host = [
      { required: true, message: t("email.chPlHost"), trigger: "blur" }
    ];
    if (!isEdit.value && formData.value.username) {
      next.password = [
        { required: true, message: t("email.chPlPassword"), trigger: "blur" }
      ];
    }
  }
  return next;
});

const openCreateDialog = () => {
  isEdit.value = false;
  presetKey.value = customPresetKey;
  formData.value = defaultForm();
  dialogVisible.value = true;
};

const openEditDialog = (row: EmailChannelItem) => {
  isEdit.value = true;
  presetKey.value = findPresetKey(row.host, row.port, row.encryption || "ssl");
  // 编辑时密码回显为空，留空表示不修改，避免把脱敏值当作真实密码提交
  formData.value = {
    id: row.id,
    name: row.name,
    provider: row.provider,
    host: row.host,
    port: row.port,
    username: row.username,
    password: "",
    encryption: row.encryption || "ssl",
    from_name: row.from_name,
    from_email: row.from_email,
    is_default: row.is_default,
    status: row.status,
    remark: row.remark
  };
  dialogVisible.value = true;
};

/** 切换加密方式时，若端口仍是常见默认值则同步为对应默认端口 */
const handleEncryptionChange = (value: string) => {
  const commonPorts = [25, 465, 587];
  if (commonPorts.includes(formData.value.port)) {
    formData.value.port = value === "tls" ? 587 : value === "none" ? 25 : 465;
  }
};

/** 选择服务商预设：先清空预设标记，再填字段，避免 watcher 把刚选的预设重置掉 */
const handlePresetChange = async (key: string) => {
  const previousHost = formData.value.host.trim().toLowerCase();
  presetKey.value = customPresetKey;
  await nextTick();
  if (key === customPresetKey) return;
  const preset = emailProviderPresets.find(item => item.key === key);
  if (!preset) return;

  // 换服务商时不复用上一家的账号/密码：
  // 当前账号若等于任一预设的固定账号（如 SendGrid 的 apikey），切到别家时清空；
  // 服务器地址变化说明确实换了厂商，密码（通常是授权码）必须重填。
  const isPresetUsername = emailProviderPresets.some(
    item => item.username && item.username === formData.value.username
  );
  if (!preset.username && isPresetUsername) {
    formData.value.username = "";
  }
  if (previousHost !== preset.host) {
    formData.value.password = "";
  }

  formData.value.provider = "smtp";
  formData.value.host = preset.host;
  formData.value.port = preset.port;
  formData.value.encryption = preset.encryption;
  if (preset.username) {
    formData.value.username = preset.username;
  }
  presetKey.value = key;
};

/** 切到非 SMTP 驱动时，预设不再适用 */
const handleProviderChange = (value: string) => {
  if (value !== "smtp") {
    presetKey.value = customPresetKey;
  }
};

/** 手动改服务器/端口/加密方式后，若已偏离预设则回到「自定义」 */
watch(
  () => [formData.value.host, formData.value.port, formData.value.encryption],
  () => {
    const preset = activePreset.value;
    if (!preset) return;
    const changed =
      formData.value.host.trim().toLowerCase() !== preset.host ||
      formData.value.port !== preset.port ||
      formData.value.encryption !== preset.encryption;
    if (changed) {
      presetKey.value = customPresetKey;
    }
  }
);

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
      ? await channelUpdate(formData.value)
      : await channelCreate(formData.value);
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("email.editSuccess") : t("common.createSuccess")
      );
      dialogVisible.value = false;
      fetchChannelList();
    } else {
      ElMessage.error(errText(res, t("email.saveFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("email.saveFail")));
  } finally {
    dialogLoading.value = false;
  }
};

// ==================== 行内操作 ====================

const toUpdatePayload = (
  row: EmailChannelItem,
  overrides: Partial<EmailChannelPayload>
): EmailChannelPayload => ({
  id: row.id,
  name: row.name,
  provider: row.provider,
  host: row.host,
  port: row.port,
  username: row.username,
  // 密码必须置空，避免把脱敏值提交回后端覆盖真实密码
  password: "",
  encryption: row.encryption,
  from_name: row.from_name,
  from_email: row.from_email,
  is_default: row.is_default,
  status: row.status,
  remark: row.remark,
  ...overrides
});

const handleSetDefault = (row: EmailChannelItem) => {
  ElMessageBox.confirm(
    t("email.chConfirmSetDefault", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("email.ok"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res = await channelSetDefault({ id: row.id });
      if (isOk(res)) {
        ElMessage.success(t("email.chSetDefaultSuc"));
        fetchChannelList();
      } else {
        ElMessage.error(errText(res, t("email.chSetDefaultFail")));
      }
    })
    .catch(() => {});
};

const handleStatusChange = async (row: EmailChannelItem) => {
  if (!statusUserChange.value) return;
  statusUserChange.value = false;
  if (statusSwitching.value) return;
  statusSwitching.value = true;
  try {
    const res = await channelUpdate(
      toUpdatePayload(row, { status: row.status })
    );
    if (isOk(res)) {
      ElMessage.success(
        row.status === "Y" ? t("email.enabledDone") : t("email.disabledDone")
      );
      fetchChannelList();
    } else {
      row.status = row.status === "Y" ? "N" : "Y";
      ElMessage.error(errText(res, t("email.chToggleFail")));
    }
  } catch (error) {
    row.status = row.status === "Y" ? "N" : "Y";
    ElMessage.error(errorMessage(error, t("email.chToggleFail")));
  } finally {
    statusSwitching.value = false;
  }
};
const handleDelete = (row: EmailChannelItem) => {
  ElMessageBox.confirm(
    t("email.chConfirmDelete", { name: row.name }),
    t("common.hint"),
    { confirmButtonText: t("email.ok"), cancelButtonText: t("common.cancel") }
  )
    .then(async () => {
      const res = await channelDelete(row.id);
      if (isOk(res)) {
        ElMessage.success(t("common.deleteSuccess"));
        fetchChannelList();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

const encryptionLabel = (value: string) => {
  if (value === "tls") return t("email.encryptionTls");
  if (value === "none") return t("email.encryptionNone");
  return t("email.encryptionSsl");
};

onMounted(fetchChannelList);
</script>

<template>
  <PageLayout :title="t('email.chPageTitle')" :desc="t('email.chPageDesc')">
    <PureDataTable
      :key="locale"
      :title="t('email.chListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      @refresh="fetchChannelList"
    >
      <template #buttons>
        <el-button
          v-auth="'email:channel:add'"
          type="primary"
          :icon="Plus"
          @click="openCreateDialog"
        >
          {{ t("common.add") }}
        </el-button>
      </template>

      <template #provider_name="{ row }">
        <el-tag effect="plain">{{ row.provider_name }}</el-tag>
      </template>
      <template #host="{ row }">
        {{ row.provider === "mock" ? "-" : `${row.host}:${row.port}` }}
      </template>
      <template #encryption="{ row }">
        {{ encryptionLabel(row.encryption) }}
      </template>
      <template #from_email="{ row }">
        <div>{{ row.from_email }}</div>
        <div v-if="row.from_name" class="from-name">
          {{ row.from_name }}
        </div>
      </template>
      <template #is_default="{ row }">
        <el-tag v-if="row.is_default === 'Y'" effect="dark" type="success">
          {{ t("email.default") }}
        </el-tag>
        <el-link
          v-else-if="row.status === 'Y'"
          v-auth="'email:channel:setDefault'"
          type="primary"
          underline="never"
          @click="handleSetDefault(asChannelRow(row))"
        >
          {{ t("email.setDefault") }}
        </el-link>
        <span v-else>-</span>
      </template>
      <template #status="{ row }">
        <el-switch
          v-if="row.status === 'Y' || row.status === 'N'"
          v-model="row.status"
          active-value="Y"
          inactive-value="N"
          inline-prompt
          :active-text="t('email.chOn')"
          :inactive-text="t('email.chOff')"
          :disabled="statusSwitching"
          :style="{ width: '52px' }"
          :before-change="markStatusUserChange"
          @change="handleStatusChange(asChannelRow(row))"
        />
        <span v-else>-</span>
      </template>
      <template #action="{ row }">
        <el-link
          v-auth="'email:channel:edit'"
          type="primary"
          underline="never"
          @click="openEditDialog(asChannelRow(row))"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'email:channel:delete'"
          type="danger"
          underline="never"
          @click="handleDelete(asChannelRow(row))"
        >
          {{ t("common.delete") }}
        </el-link>
      </template>
      <template #empty>
        <el-empty :description="t('email.noData')" :image-size="80" />
      </template>
    </PureDataTable>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('email.chEditDialog') : t('email.chAddDialog')"
      width="620px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-width="auto"
      >
        <el-form-item :label="t('email.chName')" prop="name">
          <el-input
            v-model="formData.name"
            :placeholder="t('email.chPlName')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('email.provider')" prop="provider">
          <el-select
            v-model="formData.provider"
            :placeholder="t('email.plProvider')"
            style="width: 90%"
            @change="handleProviderChange"
          >
            <el-option
              v-for="option in providerOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item
          v-if="formData.provider === 'smtp'"
          :label="t('email.preset')"
        >
          <div style="width: 90%">
            <el-select
              v-model="presetKey"
              style="width: 100%"
              @change="handlePresetChange"
            >
              <el-option
                :label="t('email.presetCustom')"
                :value="customPresetKey"
              />
              <el-option
                v-for="preset in emailProviderPresets"
                :key="preset.key"
                :label="t(preset.labelKey)"
                :value="preset.key"
              />
            </el-select>
            <div class="preset-hint">{{ t("email.presetTip") }}</div>
            <div v-if="activePresetHint" class="preset-hint preset-hint-strong">
              {{ activePresetHint }}
            </div>
          </div>
        </el-form-item>
        <el-form-item :label="t('email.fromName')" prop="from_name">
          <el-input
            v-model="formData.from_name"
            :placeholder="t('email.chPlFromName')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('email.fromEmail')" prop="from_email">
          <el-input
            v-model="formData.from_email"
            :placeholder="t('email.chPlFromEmail')"
            style="width: 90%"
          />
        </el-form-item>
        <template v-if="formData.provider === 'smtp'">
          <el-form-item :label="t('email.host')" prop="host">
            <el-input
              v-model="formData.host"
              :placeholder="t('email.chPlHost')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('email.port')" prop="port">
            <el-input-number
              v-model="formData.port"
              :min="1"
              :max="65535"
              controls-position="right"
              style="width: 180px"
            />
          </el-form-item>
          <el-form-item :label="t('email.encryption')" prop="encryption">
            <el-select
              v-model="formData.encryption"
              style="width: 90%"
              @change="handleEncryptionChange"
            >
              <el-option
                v-for="option in encryptionOptions"
                :key="option.value"
                :label="option.label"
                :value="option.value"
              />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('email.username')" prop="username">
            <el-input
              v-model="formData.username"
              :placeholder="t('email.chPlUsername')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('email.password')" prop="password">
            <el-input
              v-model="formData.password"
              type="password"
              show-password
              :placeholder="
                isEdit ? t('email.keepBlank') : t('email.chPlPassword')
              "
              style="width: 90%"
            />
          </el-form-item>
        </template>
        <el-form-item :label="t('email.setDefault')" prop="is_default">
          <el-switch
            v-model="formData.is_default"
            active-value="Y"
            inactive-value="N"
            inline-prompt
            :active-text="t('email.yes')"
            :inactive-text="t('email.no')"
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
            :placeholder="t('email.plRemark')"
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
.from-name {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.preset-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 18px;
  color: var(--el-text-color-secondary);
}

.preset-hint-strong {
  color: var(--el-color-primary);
}

.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}
</style>
