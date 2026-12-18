<script setup lang="ts">
import { ref, onMounted, watch, computed } from "vue";
import { ElMessage } from "element-plus";
import { createUser, updateUser } from "@/api/user";
import { all } from "@/api/role";
import { deptTree } from "@/api/dept";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";
defineOptions({
  name: "OrgMemberForm"
});

const { t } = useI18n();

interface Props {
  rowData?: any;
  /** 新增时预设的任职部门(组织架构页选中树节点) */
  presetDeptId?: string;
  onSubmit?: (handler: () => Promise<boolean>) => void;
}

const props = withDefaults(defineProps<Props>(), {
  rowData: null,
  presetDeptId: "",
  onSubmit: null
});

const emit = defineEmits<{
  close: [args?: any];
  success: [];
}>();

const formData = ref({
  id: null as string | null,
  username: "",
  password: "",
  nickname: "",
  email: "",
  mobile: "",
  status: "Y",
  dept_id: "",
  dept_ids: [] as string[],
  post_ids: [] as string[],
  roles_id: [] as number[] | null | string[],
  /** 日期选择器值(毫秒时间戳;提交时换算为秒;null=未选) */
  expires_at: null as number | string | null
});

const accountType = ref<"permanent" | "temporary">("permanent");
/** 编辑时的原始到期时间(毫秒):允许已过期账号保留原值保存 */
const originalExpiresMs = ref<number | null>(null);

const deptOptions = ref<any[]>([]);
const postOptions = ref<any[]>([]);

const fetchPosts = async () => {
  const { postList } = await import("@/api/post");
  const res: any = await postList({ page: 1, page_size: 100 });
  if (isOk(res)) {
    // 全量加载(含停用):编辑时停用岗位需回显名称;停用项在选项中禁用选择
    postOptions.value = res.data?.items || [];
  }
};
const fetchDeptTree = async () => {
  const res: any = await deptTree();
  if (isOk(res)) {
    deptOptions.value = res.data || [];
  }
};
onMounted(() => {
  fetchDeptTree();
  fetchPosts();
});

// 校验 rules 用 computed(语言可切换)
const rules = computed(() => ({
  username: [
    { required: true, message: t("permission.userPlUsername"), trigger: "blur" }
  ],
  // 这里如果是新建的话 必填,更新可以不填写的,因为更新的时候密码不会修改
  password: [
    props.rowData?.id
      ? {
          required: false,
          message: t("permission.userPlPassword"),
          trigger: "blur"
        }
      : {
          required: true,
          message: t("permission.userPlPassword"),
          trigger: "blur"
        }
  ],
  status: [
    {
      required: true,
      message: t("permission.userRuleStatus"),
      trigger: "change"
    }
  ],
  expires_at: [
    {
      validator: (_rule, value, callback) => {
        if (accountType.value !== "temporary") {
          callback();
          return;
        }
        const ms = Number(value);
        if (!value || !Number.isFinite(ms) || ms <= 0) {
          callback(new Error(t("permission.userValidUntilRequired")));
          return;
        }
        if (ms <= Date.now() && ms !== originalExpiresMs.value) {
          callback(new Error(t("permission.userValidUntilFuture")));
          return;
        }
        callback();
      },
      trigger: "change"
    }
  ],
  email: [
    {
      type: "email" as const,
      message: t("permission.userEmailRule"),
      trigger: "blur"
    }
  ],
  mobile: [
    {
      pattern: /^1[3-9]\d{9}$/,
      message: t("permission.userMobileRule"),
      trigger: "blur"
    }
  ]
}));

const roleOptions = ref([]);

const fetchRoleOptions = async () => {
  const res: any = await all();
  if (isOk(res)) {
    roleOptions.value = res.data;
  }
};

const formRef = ref();

const statusOptions = computed(() => [
  { label: t("common.enabled"), value: "Y" },
  { label: t("common.disabled"), value: "N" }
]);

// 岗位选项 label:停用岗位名称后追加禁用标记
const postOptionLabel = (option: any) =>
  option.status === "N"
    ? `${option.name}${t("permission.postDisabledMark")}`
    : option.name;

/** 永久/临时切换:临时默认 1 天,永久清空日期 */
function handleAccountTypeChange(value: string | number | boolean) {
  if (value === "temporary") {
    if (!formData.value.expires_at) {
      formData.value.expires_at = Date.now() + 24 * 60 * 60 * 1000;
    }
  } else {
    formData.value.expires_at = null;
  }
  formRef.value?.clearValidate?.("expires_at");
}

/** 只禁用今天之前的日期;今天更早的时分由校验拦下 */
function disablePastDate(date: Date) {
  const start = new Date();
  start.setHours(0, 0, 0, 0);
  return date.getTime() < start.getTime();
}

const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;
  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          if (props.rowData?.id) {
            formData.value.id = props.rowData.id;
          }
          // 主部门 = 第一任职部门(多部门可跨部门任职,数据范围按全部任职部门计算)
          const expiresAt =
            accountType.value === "temporary" && formData.value.expires_at
              ? Math.floor(Number(formData.value.expires_at) / 1000)
              : 0;
          const payload: any = {
            ...formData.value,
            dept_id: formData.value.dept_ids?.[0] || "",
            expires_at: expiresAt
          };
          const res: any = props.rowData?.id
            ? await updateUser(payload)
            : await createUser(payload);
          if (isOk(res)) {
            ElMessage.success(
              props.rowData?.id
                ? t("permission.userEditOk")
                : t("permission.userCreateOk")
            );

            resolve(true);
          } else {
            ElMessage.error(errText(res, t("common.opFail")));
            resolve(false);
          }
        } catch (error) {
          ElMessage.error(errorMessage(error, t("common.opFail")));
          resolve(false);
        }
      } else {
        resolve(false);
      }
    });
  });
};

watch(
  () => props.rowData,
  rowData => {
    if (rowData) {
      const expiresMs = rowData.expires_at
        ? Number(rowData.expires_at) * 1000
        : null;
      formData.value = { ...rowData, expires_at: expiresMs };
      accountType.value = expiresMs ? "temporary" : "permanent";
      originalExpiresMs.value = expiresMs;
    } else {
      formData.value.expires_at = null;
      accountType.value = "permanent";
      originalExpiresMs.value = null;
    }
  },
  { immediate: true }
);

// 新增时预设当前选中的树节点部门(编辑态不覆盖既有任职部门)
watch(
  () => props.presetDeptId,
  id => {
    if (!props.rowData?.id && id) {
      formData.value.dept_ids = [id];
    }
  },
  { immediate: true }
);

watch(
  () => props.onSubmit,
  onSubmit => {
    if (onSubmit) {
      onSubmit(handleSubmit);
    }
  },
  { immediate: true }
);

onMounted(async () => {
  await fetchRoleOptions();
});
</script>

<template>
  <el-form ref="formRef" :model="formData" :rules="rules" label-width="auto">
    <el-form-item :label="t('permission.userUsername')" prop="username">
      <el-input
        v-model="formData.username"
        :placeholder="t('permission.userPlUsername')"
        style="width: 90%"
      />
    </el-form-item>
    <el-form-item :label="t('permission.userNickname')" prop="nickname">
      <el-input
        v-model="formData.nickname"
        maxlength="32"
        :placeholder="t('permission.userPlNickname')"
        style="width: 90%"
      />
    </el-form-item>
    <el-form-item :label="t('permission.userFormPassword')" prop="password">
      <el-input
        v-model="formData.password"
        type="password"
        show-password
        autocomplete="new-password"
        :placeholder="t('permission.userPlPassword')"
        style="width: 90%"
      />
    </el-form-item>
    <el-form-item :label="t('common.status')" prop="status">
      <el-radio-group v-model="formData.status">
        <el-radio-button
          v-for="option in statusOptions"
          :key="option.value"
          :value="option.value"
        >
          {{ option.label }}
        </el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item :label="t('permission.userAccountType')">
      <el-radio-group v-model="accountType" @change="handleAccountTypeChange">
        <el-radio-button value="permanent">{{
          t("permission.userPermanent")
        }}</el-radio-button>
        <el-radio-button value="temporary">{{
          t("permission.userTemporary")
        }}</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item
      v-if="accountType === 'temporary'"
      :label="t('permission.userValidUntil')"
      prop="expires_at"
    >
      <el-date-picker
        v-model="formData.expires_at"
        type="datetime"
        value-format="x"
        format="YYYY-MM-DD HH:mm"
        :placeholder="t('permission.userValidUntilPl')"
        :disabled-date="disablePastDate"
        style="width: 90%"
      />
      <div class="expiry-hint">
        {{ t("permission.userValidUntilHint") }}
      </div>
    </el-form-item>
    <el-form-item :label="t('permission.userEmail')" prop="email">
      <el-input
        v-model="formData.email"
        :placeholder="t('permission.userPlEmail')"
        style="width: 90%"
      />
    </el-form-item>
    <el-form-item :label="t('permission.userMobile')" prop="mobile">
      <el-input
        v-model="formData.mobile"
        :placeholder="t('permission.userPlMobile')"
        style="width: 90%"
      />
    </el-form-item>
    <el-form-item :label="t('permission.userDepartments')">
      <el-tree-select
        v-model="formData.dept_ids"
        :data="deptOptions"
        :props="{ label: 'name', children: 'children' }"
        node-key="id"
        multiple
        check-strictly
        collapse-tags
        collapse-tags-tooltip
        clearable
        :placeholder="t('permission.userDeptPlaceholder')"
        style="width: 90%"
      />
    </el-form-item>
    <el-form-item :label="t('permission.userPosts')">
      <el-select
        v-model="formData.post_ids"
        multiple
        filterable
        clearable
        collapse-tags
        collapse-tags-tooltip
        :placeholder="t('permission.userPostPlaceholder')"
        style="width: 90%"
      >
        <el-option
          v-for="option in postOptions"
          :key="option.id"
          :label="postOptionLabel(option)"
          :value="option.id"
          :disabled="option.status === 'N'"
        />
      </el-select>
    </el-form-item>
    <el-form-item :label="t('permission.userRole')" prop="roles_id">
      <el-select
        v-model="formData.roles_id"
        :placeholder="t('permission.userPlRole')"
        multiple
        style="width: 90%"
        clearable
        filterable
      >
        <el-option
          v-for="option in roleOptions"
          :key="option.id"
          :label="option.name"
          :value="option.id"
        />
      </el-select>
    </el-form-item>
  </el-form>
</template>

<style scoped>
.expiry-hint {
  width: 100%;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}
</style>
