<script setup lang="ts">
import { ref, watch, computed } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { createDictItem, updateDictItem } from "@/api/dict";
import { errText, errorMessage, isOk } from "@/utils/result";
import { SUPPORT_LOCALES, LOCALE_NAMES } from "@/locales";

defineOptions({ name: "DictItemForm" });

const { t } = useI18n();

/** 补充语言(zh 外;表单按语言列表动态渲染输入行,加语言零表单改动) */
const extraLangs = SUPPORT_LOCALES.filter(l => l !== "zh");

interface Props {
  rowData?: any;
  /** 当前选中类型(新增时写入 dict_type) */
  dictTypeKey?: string;
  dictTypeName?: string;
  onSubmit?: (handler: () => Promise<boolean>) => void;
}

const props = withDefaults(defineProps<Props>(), {
  rowData: null,
  dictTypeKey: "",
  dictTypeName: "",
  onSubmit: null
});

const formData = ref({
  id: null as string | null,
  dict_type: "",
  label: "",
  /** 各补充语言文案(zh 走 label 字段) */
  translations: {} as Record<string, string>,
  item_value: "",
  sort: 0,
  status: "Y",
  remark: ""
});

const rules = computed(() => ({
  label: [
    { required: true, message: t("system.ruleLabelReq"), trigger: "blur" }
  ],
  item_value: [
    { required: true, message: t("system.ruleValueReq"), trigger: "blur" }
  ]
}));

const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;
  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          const labelI18n: Record<string, string> = {};
          extraLangs.forEach(lang => {
            const v = formData.value.translations[lang]?.trim();
            if (v) labelI18n[lang] = v;
          });
          const payload: any = {
            ...formData.value,
            translations: undefined,
            label_i18n: labelI18n
          };
          const res: any = props.rowData?.id
            ? await updateDictItem(payload)
            : await createDictItem(payload);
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

const fillTranslations = (row: any) => {
  const translations: Record<string, string> = {};
  extraLangs.forEach(lang => {
    translations[lang] = row?.label_i18n?.[lang] || "";
  });
  return translations;
};

watch(
  () => props.rowData,
  rowData => {
    if (rowData) {
      formData.value = {
        ...rowData,
        translations: fillTranslations(rowData as any)
      };
    }
  },
  { immediate: true }
);

watch(
  [() => props.dictTypeKey, () => props.rowData],
  ([dictTypeKey]) => {
    if (!props.rowData?.id) {
      formData.value.dict_type = dictTypeKey || "";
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
    <el-form-item :label="t('system.dictType')">
      <el-input v-if="formData.id" :model-value="formData.dict_type" disabled />
      <el-input
        v-else
        :model-value="dictTypeName || formData.dict_type"
        disabled
      />
    </el-form-item>
    <el-form-item :label="t('system.label')" prop="label">
      <el-input
        v-model="formData.label"
        :placeholder="t('system.plLabel')"
        maxlength="64"
      />
    </el-form-item>
    <!-- 补充语言输入:由 SUPPORT_LOCALES 驱动,新增语言自动出现输入行;
         留空 = 该语言界面回退中文 -->
    <el-form-item
      v-for="lang in extraLangs"
      :key="lang"
      :label="LOCALE_NAMES[lang]"
    >
      <el-input
        v-model="formData.translations[lang]"
        :placeholder="t('common.i18nExtraHint')"
        maxlength="128"
      />
    </el-form-item>
    <el-form-item :label="t('system.itemValue')" prop="item_value">
      <el-input
        v-model="formData.item_value"
        :placeholder="t('system.plValue')"
        maxlength="64"
      />
      <div class="field-tip">{{ t("system.tipValueUnique") }}</div>
    </el-form-item>
    <el-form-item :label="t('system.sort')">
      <el-input-number v-model="formData.sort" :min="0" :max="99999" />
      <span class="sort-tip">{{ t("system.tipSort") }}</span>
    </el-form-item>
    <el-form-item :label="t('common.status')">
      <el-radio-group v-model="formData.status">
        <el-radio value="Y">{{ t("common.enabled") }}</el-radio>
        <el-radio value="N">{{ t("common.disabled") }}</el-radio>
      </el-radio-group>
    </el-form-item>
    <el-form-item :label="t('common.remark')">
      <el-input
        v-model="formData.remark"
        type="textarea"
        :rows="2"
        maxlength="255"
        :placeholder="t('system.plRemark')"
      />
    </el-form-item>
  </el-form>
</template>

<style scoped>
.field-tip {
  width: 100%;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}

.sort-tip {
  margin-left: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
