<script setup lang="ts">
import { ref, watch, computed } from "vue";
import { ElMessage } from "element-plus";
import { createDept, updateDept } from "@/api/dept";
import { getUserList } from "@/api/user";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({ name: "OrgDeptForm" });

const { t } = useI18n();

type DeptFormMode = "create" | "rename" | "leader";

interface Props {
  rowData?: any;
  parentId?: string;
  /** 用途:create=新建子部门(预设 parentId);rename=仅修改名称;leader=仅设置负责人 */
  mode?: DeptFormMode;
  onSubmit?: (handler: () => Promise<boolean>) => void;
}

const props = withDefaults(defineProps<Props>(), {
  rowData: null,
  parentId: "",
  mode: "create",
  onSubmit: null
});

const formData = ref({
  id: null as string | null,
  parent_id: "",
  name: "",
  leader_id: "",
  sort: 0,
  status: "Y"
});

const leaderOptions = ref<any[]>([]);
const leaderSearching = ref(false);
const searchLeaders = async (kw: string) => {
  leaderSearching.value = true;
  try {
    const res: any = await getUserList({
      page: 1,
      page_size: 20,
      keyword: (kw || "").trim()
    });
    if (isOk(res)) {
      leaderOptions.value = res.data?.items || [];
    } else {
      leaderOptions.value = [];
    }
  } finally {
    leaderSearching.value = false;
  }
};
// 编辑回显:已选负责人不在候选时补一个伪选项用于显示
const ensureLeaderShown = () => {
  const { rowData } = props;
  if (!rowData?.leader_id || !rowData.leader_name) return;
  if (!leaderOptions.value.some((o: any) => o.id === rowData.leader_id)) {
    leaderOptions.value = [
      { id: rowData.leader_id, username: rowData.leader_name },
      ...leaderOptions.value
    ];
  }
};

// 校验 rules 用 computed(语言可切换);负责人模式不展示名称,无需必填
const rules = computed(() => ({
  name:
    props.mode === "leader"
      ? []
      : [
          {
            required: true,
            message: t("permission.deptPlName"),
            trigger: "blur"
          }
        ]
}));

const statusOptions = computed(() => [
  { label: t("common.enabled"), value: "Y" },
  { label: t("common.disabled"), value: "N" }
]);

// 父部门字段展示文案
const parentDisplay = computed(() =>
  formData.value.parent_id
    ? t("permission.deptParentSub")
    : t("permission.deptParentTop")
);

// 按用途组装提交载荷。
// 注意:后端 org/dept/update 是**整体覆盖**(name 必填、sort 无条件写入),因此改名/设负责人
// 也必须带上当前行的 name/sort/status/leader_id —— 只传改动字段会被判「Name不能为空」或把排序清 0。
const buildPayload = (): any => {
  const base = {
    id: props.rowData?.id,
    name: props.rowData?.name,
    leader_id: props.rowData?.leader_id || "",
    sort: props.rowData?.sort ?? 0,
    status: props.rowData?.status || "Y"
  };
  if (props.mode === "rename") {
    return { ...base, name: formData.value.name };
  }
  if (props.mode === "leader") {
    return { ...base, leader_id: formData.value.leader_id };
  }
  return {
    id: props.rowData?.id,
    parent_id: formData.value.parent_id,
    name: formData.value.name,
    leader_id: formData.value.leader_id,
    sort: formData.value.sort,
    status: formData.value.status
  };
};

const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;
  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          const payload = buildPayload();
          const res: any = props.rowData?.id
            ? await updateDept(payload)
            : await createDept(payload);
          if (isOk(res)) {
            ElMessage.success(
              props.rowData?.id
                ? t("common.saveSuccess")
                : t("common.createSuccess")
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

const formRef = ref();

watch(
  () => props.rowData,
  rowData => {
    if (rowData) {
      formData.value = {
        id: rowData.id,
        parent_id: rowData.parent_id || "",
        name: rowData.name,
        leader_id: rowData.leader_id || "",
        sort: rowData.sort,
        status: rowData.status
      };
      searchLeaders("");
      ensureLeaderShown();
    }
  },
  { immediate: true }
);

watch(
  () => props.parentId,
  parentId => {
    if (!props.rowData?.id) {
      formData.value.parent_id = parentId || "";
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
</script>

<template>
  <el-form ref="formRef" :model="formData" :rules="rules" label-width="auto">
    <el-form-item
      v-if="mode === 'create'"
      :label="t('permission.deptFormParent')"
    >
      <el-input :model-value="parentDisplay" disabled />
    </el-form-item>
    <el-form-item
      v-if="mode !== 'leader'"
      :label="t('permission.deptName')"
      prop="name"
    >
      <el-input
        v-model="formData.name"
        maxlength="64"
        :placeholder="t('permission.deptNameExample')"
      />
    </el-form-item>
    <el-form-item v-if="mode !== 'rename'" :label="t('permission.deptLeader')">
      <el-select
        v-model="formData.leader_id"
        remote
        filterable
        clearable
        :remote-method="searchLeaders"
        :loading="leaderSearching"
        :placeholder="t('permission.deptPlLeader')"
        style="width: 100%"
      >
        <el-option
          v-for="u in leaderOptions"
          :key="u.id"
          :value="u.id"
          :label="
            u.nickname && u.nickname !== u.username
              ? `${u.username}（${u.nickname}）`
              : u.username
          "
        />
      </el-select>
    </el-form-item>
    <template v-if="mode === 'create'">
      <el-form-item :label="t('permission.deptSort')">
        <el-input-number v-model="formData.sort" :min="0" :max="9999" />
      </el-form-item>
      <el-form-item :label="t('common.status')">
        <el-radio-group v-model="formData.status">
          <el-radio
            v-for="option in statusOptions"
            :key="option.value"
            :value="option.value"
            >{{ option.label }}</el-radio
          >
        </el-radio-group>
      </el-form-item>
    </template>
  </el-form>
</template>
