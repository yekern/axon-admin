<script setup lang="ts">
import { ref, watch, computed } from "vue";
import { ElMessage } from "element-plus";
import { createPost, updatePost } from "@/api/post";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({ name: "PostForm" });

const { t } = useI18n();

interface Props {
  rowData?: any;
  onSubmit?: (handler: () => Promise<boolean>) => void;
}

const props = withDefaults(defineProps<Props>(), {
  rowData: null,
  onSubmit: null
});

const formData = ref({
  id: null as string | null,
  code: "",
  name: "",
  sort: 0,
  status: "Y",
  remark: ""
});

// 校验 rules 用 computed(语言可切换)
const rules = computed(() => ({
  code: [
    { required: true, message: t("permission.postPlCode"), trigger: "blur" }
  ],
  name: [
    { required: true, message: t("permission.postPlName"), trigger: "blur" }
  ]
}));

const statusOptions = computed(() => [
  { label: t("common.enabled"), value: "Y" },
  { label: t("common.disabled"), value: "N" }
]);

const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;
  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          const res: any = props.rowData?.id
            ? await updatePost(formData.value)
            : await createPost(formData.value);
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
      formData.value = { ...rowData };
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
    <el-form-item :label="t('permission.postCode')" prop="code">
      <el-input
        v-model="formData.code"
        :placeholder="t('permission.postCodeExample')"
        maxlength="64"
      />
    </el-form-item>
    <el-form-item :label="t('permission.postName')" prop="name">
      <el-input
        v-model="formData.name"
        :placeholder="t('permission.postNameExample')"
        maxlength="64"
      />
    </el-form-item>
    <el-form-item :label="t('permission.postSort')">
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
    <el-form-item :label="t('common.remark')">
      <el-input
        v-model="formData.remark"
        type="textarea"
        :rows="2"
        maxlength="255"
      />
    </el-form-item>
  </el-form>
</template>
