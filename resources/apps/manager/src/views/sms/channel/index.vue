<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useI18n } from "vue-i18n";
import { Plus } from "@element-plus/icons-vue";
import { type TableColumns } from "@pureadmin/table";
import PureDataTable from "@/components/PureDataTable/index.vue";
import { formatDateTime } from "@/utils/formatTime";
import { errText, isOk } from "@/utils/result";
import { type ColumnItem } from "@/types/table";
import {
  channelCreate,
  channelDelete,
  channelList,
  channelSetDefault,
  channelUpdate
} from "@/api/sms";

defineOptions({ name: "SmsChannelPage" });

const { t, locale } = useI18n();

const tableData = ref<any[]>([]);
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
    label: "sms.provider",
    prop: "provider_name",
    width: 100,
    align: "center",
    hide: false
  },
  {
    label: "sms.signName",
    prop: "sign_name",
    width: 170,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "sms.appId",
    prop: "app_id",
    minWidth: 150,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "sms.accessKey",
    prop: "access_key",
    minWidth: 200,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "sms.secretKey",
    prop: "secret_key",
    width: 160,
    hide: false,
    showOverflowTooltip: true
  },
  {
    label: "sms.defaultChannel",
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
  { label: "common.createTime", prop: "created_at", width: 180, hide: false },
  { label: "common.updateTime", prop: "updated_at", width: 180, hide: false },
  {
    label: "common.action",
    prop: "action",
    minWidth: 170,
    fixed: "right",
    hide: false
  }
]);

// PureTable 试点：配置式列 + 列显隐；其余列表仍走 DataTable（见 frontend.md §2.5）
const customSlots = new Set([
  "provider_name",
  "is_default",
  "status",
  "action"
]);

const columnFormatters: Record<string, (row: any) => string> = {
  app_id: row => row.app_id || "-",
  secret_key: row => row.secret_key || "-",
  created_at: row => formatDateTime(row.created_at),
  updated_at: row => formatDateTime(row.updated_at)
};

const tableColumns = computed<TableColumns[]>(() =>
  columns.value
    .filter(col => !col.hide)
    .map(col => ({
      ...col,
      label: t(col.label),
      fixed: col.fixed === false ? undefined : col.fixed,
      slot: customSlots.has(col.prop) ? col.prop : undefined,
      formatter: columnFormatters[col.prop]
    }))
);

const fetchChannelList = async () => {
  loading.value = true;
  try {
    const res: any = await channelList();
    if (isOk(res)) {
      tableData.value = res.data || [];
    } else {
      ElMessage.error(errText(res, t("sms.chLoadFail")));
    }
  } catch (error: any) {
    ElMessage.error(error?.message || t("sms.chLoadFail"));
  } finally {
    loading.value = false;
  }
};

// ==================== 新增 / 编辑 ====================

const providerOptions = ref([
  { labelKey: "sms.providerAliyun", value: "aliyun" },
  { labelKey: "sms.providerTencent", value: "tencent" },
  { labelKey: "sms.providerMock", value: "mock" }
]);

const dialogVisible = ref(false);
const dialogLoading = ref(false);
const formRef = ref();
const isEdit = ref(false);

const formData = ref({
  id: null as string | null,
  name: "",
  provider: "aliyun",
  app_id: "",
  access_key: "",
  secret_key: "",
  sign_name: "",
  is_default: "N",
  status: "Y",
  remark: ""
});

/** 校验规则随厂商变化：mock 驱动无需凭据(开发测试) */
const rules = computed<any>(() => {
  const next: Record<string, any[]> = {
    name: [{ required: true, message: t("sms.chPlName"), trigger: "blur" }],
    provider: [
      { required: true, message: t("sms.plProvider"), trigger: "change" }
    ]
  };
  if (formData.value.provider !== "mock") {
    next.access_key = [
      { required: true, message: t("sms.plAccessKey"), trigger: "blur" }
    ];
    next.sign_name = [
      { required: true, message: t("sms.plSignName"), trigger: "blur" }
    ];
    if (!isEdit.value) {
      next.secret_key = [
        { required: true, message: t("sms.plSecretKey"), trigger: "blur" }
      ];
    }
  }
  return next;
});

const openCreateDialog = () => {
  isEdit.value = false;
  formData.value = {
    id: null,
    name: "",
    provider: "aliyun",
    app_id: "",
    access_key: "",
    secret_key: "",
    sign_name: "",
    is_default: "N",
    status: "Y",
    remark: ""
  };
  rules.value.secret_key = [
    { required: true, message: t("sms.plSecretKey"), trigger: "blur" }
  ];
  dialogVisible.value = true;
};

const openEditDialog = (row: any) => {
  isEdit.value = true;
  // 编辑时密钥回显为空，留空表示不修改，避免把脱敏值当作真实密钥提交
  formData.value = {
    id: row.id,
    name: row.name,
    provider: row.provider,
    app_id: row.app_id,
    access_key: row.access_key,
    secret_key: "",
    sign_name: row.sign_name,
    is_default: row.is_default,
    status: row.status,
    remark: row.remark
  };
  delete rules.value.secret_key;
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
    const res: any = isEdit.value
      ? await channelUpdate(formData.value)
      : await channelCreate(formData.value);
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("sms.editSuccess") : t("common.createSuccess")
      );
      dialogVisible.value = false;
      fetchChannelList();
    } else {
      ElMessage.error(errText(res, t("sms.saveFail")));
    }
  } catch (error: any) {
    ElMessage.error(error?.message || t("sms.saveFail"));
  } finally {
    dialogLoading.value = false;
  }
};

// ==================== 行内操作 ====================

const handleSetDefault = (row: any) => {
  ElMessageBox.confirm(
    t("sms.chConfirmSetDefault", { name: row.name }),
    t("common.hint"),
    {
      confirmButtonText: t("sms.ok"),
      cancelButtonText: t("common.cancel")
    }
  )
    .then(async () => {
      const res: any = await channelSetDefault({ id: row.id });
      if (isOk(res)) {
        ElMessage.success(t("sms.chSetDefaultSuc"));
        fetchChannelList();
      } else {
        ElMessage.error(errText(res, t("sms.chSetDefaultFail")));
      }
    })
    .catch(() => {});
};

/** 行内启停用：secret_key 必须置空，避免把脱敏密钥提交回后端覆盖真实密钥 */
const handleStatusChange = async (row: any) => {
  // PureTable 首次挂载可能触发 change；只接受用户点击前的 before-change 标记
  if (!statusUserChange.value) return;
  statusUserChange.value = false;
  if (statusSwitching.value) return;
  statusSwitching.value = true;
  try {
    const res: any = await channelUpdate({
      ...row,
      secret_key: "",
      status: row.status
    });
    if (isOk(res)) {
      ElMessage.success(
        row.status === "Y" ? t("sms.enabledDone") : t("sms.disabledDone")
      );
      fetchChannelList();
    } else {
      row.status = row.status === "Y" ? "N" : "Y";
      ElMessage.error(errText(res, t("sms.chToggleFail")));
    }
  } catch (error: any) {
    row.status = row.status === "Y" ? "N" : "Y";
    ElMessage.error(error?.message || t("sms.chToggleFail"));
  } finally {
    statusSwitching.value = false;
  }
};
const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    t("sms.chConfirmDelete", { name: row.name }),
    t("common.hint"),
    { confirmButtonText: t("sms.ok"), cancelButtonText: t("common.cancel") }
  )
    .then(async () => {
      const res: any = await channelDelete(row.id);
      if (isOk(res)) {
        ElMessage.success(t("common.deleteSuccess"));
        fetchChannelList();
      } else {
        ElMessage.error(errText(res, t("common.deleteFail")));
      }
    })
    .catch(() => {});
};

onMounted(fetchChannelList);
</script>

<template>
  <PageLayout :title="t('sms.chPageTitle')" :desc="t('sms.chPageDesc')">
    <PureDataTable
      :key="locale"
      :title="t('sms.chListTitle')"
      :columns="tableColumns"
      :data="tableData"
      :loading="loading"
      @refresh="fetchChannelList"
    >
      <template #buttons>
        <el-button
          v-auth="'sms:channel:add'"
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
      <template #is_default="{ row }">
        <el-tag v-if="row.is_default === 'Y'" effect="dark" type="success">
          {{ t("sms.default") }}
        </el-tag>
        <el-link
          v-else-if="row.status === 'Y'"
          v-auth="'sms:channel:setDefault'"
          type="primary"
          underline="never"
          @click="handleSetDefault(row)"
        >
          {{ t("sms.setDefault") }}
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
          :active-text="t('sms.chOn')"
          :inactive-text="t('sms.chOff')"
          :disabled="statusSwitching"
          :style="{ width: '52px' }"
          :before-change="markStatusUserChange"
          @change="handleStatusChange(row)"
        />
        <span v-else>-</span>
      </template>
      <template #action="{ row }">
        <el-link
          v-auth="'sms:channel:edit'"
          type="primary"
          underline="never"
          @click="openEditDialog(row)"
        >
          {{ t("common.edit") }}
        </el-link>
        <el-divider direction="vertical" />
        <el-link
          v-auth="'sms:channel:delete'"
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

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? t('sms.chEditDialog') : t('sms.chAddDialog')"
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
        <el-form-item :label="t('sms.chName')" prop="name">
          <el-input
            v-model="formData.name"
            :placeholder="t('sms.chPlName')"
            style="width: 90%"
          />
        </el-form-item>
        <el-form-item :label="t('sms.provider')" prop="provider">
          <el-select
            v-model="formData.provider"
            :placeholder="t('sms.plProvider')"
            style="width: 90%"
          >
            <el-option
              v-for="option in providerOptions"
              :key="option.value"
              :label="t(option.labelKey)"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
        <template v-if="formData.provider !== 'mock'">
          <el-form-item label="AppID" prop="app_id">
            <el-input
              v-model="formData.app_id"
              :placeholder="t('sms.plAppId')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item label="AccessKey" prop="access_key">
            <el-input
              v-model="formData.access_key"
              :placeholder="t('sms.plAccessKey')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item label="SecretKey" prop="secret_key">
            <el-input
              v-model="formData.secret_key"
              type="password"
              show-password
              :placeholder="isEdit ? t('sms.keepBlank') : t('sms.plSecretKey')"
              style="width: 90%"
            />
          </el-form-item>
          <el-form-item :label="t('sms.signName')" prop="sign_name">
            <el-input
              v-model="formData.sign_name"
              :placeholder="t('sms.plSignName')"
              style="width: 90%"
            />
          </el-form-item>
        </template>
        <el-form-item :label="t('sms.setDefault')" prop="is_default">
          <el-switch
            v-model="formData.is_default"
            active-value="Y"
            inactive-value="N"
            inline-prompt
            :active-text="t('sms.yes')"
            :inactive-text="t('sms.no')"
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
  </PageLayout>
</template>

<style scoped>
.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}
</style>
