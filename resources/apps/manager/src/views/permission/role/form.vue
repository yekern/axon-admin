<script setup lang="ts">
import { ref, watch, onMounted, computed } from "vue";
import { ElMessage } from "element-plus";
import { createRole, updateRole, getDeptIDs } from "@/api/role";
import { deptTree } from "@/api/dept";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({
  name: "RoleForm"
});

const { t } = useI18n();

interface Props {
  rowData?: any;
  onSubmit?: (handler: () => Promise<boolean>) => void;
}

const props = withDefaults(defineProps<Props>(), {
  rowData: null,
  onSubmit: null
});

const emit = defineEmits<{
  success: [];
}>();

const formData = ref({
  id: null as string | null,
  name: "",
  key: "",
  remark: "",
  status: "Y",
  data_scope: "all",
  dept_ids: [] as string[]
});

// 校验 rules 用 computed(语言可切换)
const rules = computed(() => ({
  name: [
    { required: true, message: t("permission.rolePlName"), trigger: "blur" }
  ],
  key: [{ required: true, message: t("permission.rolePlKey"), trigger: "blur" }]
}));

// label/desc 存 i18n key,渲染处用 t()(语言切换即时生效)
const statusOptions = [
  { label: "common.enabled", value: "Y" },
  { label: "common.disabled", value: "N" }
];

const scopeOptions = [
  {
    label: "permission.roleScopeAll",
    value: "all",
    desc: "permission.roleScopeAllDesc"
  },
  {
    label: "permission.roleScopeDeptChildren",
    value: "dept_children",
    desc: "permission.roleScopeDeptChildrenDesc"
  },
  {
    label: "permission.roleScopeDept",
    value: "dept",
    desc: "permission.roleScopeDeptDesc"
  },
  {
    label: "permission.roleScopeSelf",
    value: "self",
    desc: "permission.roleScopeSelfDesc"
  },
  {
    label: "permission.roleScopeCustom",
    value: "custom",
    desc: "permission.roleScopeCustomDesc"
  }
];

const deptOptions = ref<any[]>([]);

const loadDeptTree = async () => {
  const res: any = await deptTree();
  if (isOk(res)) {
    deptOptions.value = res.data || [];
  }
};

const loadScopeDepts = async () => {
  if (!props.rowData?.id || props.rowData.data_scope !== "custom") return;
  const res: any = await getDeptIDs(props.rowData.id);
  if (isOk(res)) {
    formData.value.dept_ids = res.data || [];
  }
};

const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;
  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          if (formData.value.data_scope !== "custom") {
            formData.value.dept_ids = [];
          }
          const res: any = props.rowData?.id
            ? await updateRole(formData.value)
            : await createRole(formData.value);
          if (isOk(res)) {
            ElMessage.success(
              props.rowData?.id
                ? t("common.saveSuccess")
                : t("permission.roleCreateOk")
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

// 当前选中数据范围的说明文案
const currentScopeDesc = computed(() => {
  const hit = scopeOptions.find(o => o.value === formData.value.data_scope);
  return hit?.desc ? t(hit.desc) : "";
});

watch(
  () => props.rowData,
  rowData => {
    if (rowData) {
      formData.value = {
        ...rowData,
        data_scope: rowData.data_scope || "all",
        dept_ids: []
      };
      loadScopeDepts();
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

onMounted(loadDeptTree);
</script>
<template>
  <div class="role-form">
    <el-form ref="formRef" :model="formData" :rules="rules" label-width="auto">
      <el-form-item :label="t('permission.roleName')" prop="name">
        <el-input
          v-model="formData.name"
          :placeholder="t('permission.rolePlName')"
          style="width: 90%"
        />
      </el-form-item>
      <el-form-item :label="t('permission.roleKey')" prop="key">
        <el-input
          v-model="formData.key"
          :placeholder="t('permission.rolePlKey')"
          style="width: 90%"
        />
      </el-form-item>
      <el-form-item :label="t('permission.roleDesc')" prop="remark">
        <el-input
          v-model="formData.remark"
          :placeholder="t('permission.rolePlDesc')"
          style="width: 90%"
        />
      </el-form-item>
      <el-form-item :label="t('permission.roleStatus')" prop="status">
        <el-radio-group v-model="formData.status">
          <el-radio-button
            v-for="option in statusOptions"
            :key="option.value"
            :value="option.value"
          >
            {{ t(option.label) }}
          </el-radio-button>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="t('permission.roleDataScope')">
        <div class="scope-box">
          <el-select v-model="formData.data_scope" class="scope-select">
            <el-option
              v-for="option in scopeOptions"
              :key="option.value"
              :label="t(option.label)"
              :value="option.value"
            />
          </el-select>
          <div class="scope-desc">{{ currentScopeDesc }}</div>
          <el-tree-select
            v-if="formData.data_scope === 'custom'"
            v-model="formData.dept_ids"
            :data="deptOptions"
            :props="{ label: 'name', children: 'children' }"
            node-key="id"
            multiple
            check-strictly
            collapse-tags
            collapse-tags-tooltip
            :placeholder="t('permission.roleScopeDeptPl')"
            style="width: 100%"
          />
        </div>
      </el-form-item>
    </el-form>
  </div>
</template>

<style scoped>
.scope-box {
  width: 100%;
}

.scope-select {
  width: 100%;
}

.scope-desc {
  margin: 6px 0 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}
</style>
