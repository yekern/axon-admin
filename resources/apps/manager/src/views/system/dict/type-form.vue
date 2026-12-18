<script setup lang="ts">
import { ref, watch, computed } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { createDictType, updateDictType } from "@/api/dict";
import { errText, errorMessage, isOk } from "@/utils/result";
import { SUPPORT_LOCALES, LOCALE_NAMES } from "@/locales";

defineOptions({ name: "DictTypeForm" });

const { t } = useI18n();

/** 补充语言(zh 外的语言,表单按语言列表动态渲染输入行,加语言零表单改动) */
const extraLangs = SUPPORT_LOCALES.filter(l => l !== "zh");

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
  type_key: "",
  name: "",
  /** 各补充语言文案:语言键 -> 文本(en/ko/…;zh 走 name 字段) */
  translations: {} as Record<string, string>,
  remark: "",
  status: "Y"
});

const rules = computed(() => ({
  name: [
    { required: true, message: t("system.ruleTypeNameReq"), trigger: "blur" }
  ],
  type_key: [
    { required: true, message: t("system.ruleTypeKeyReq"), trigger: "blur" },
    {
      pattern: /^[a-z][a-z0-9_]{0,63}$/,
      message: t("system.ruleTypeKeyPattern"),
      trigger: "blur"
    }
  ]
}));

const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;
  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          // 三语提交:zh 走 name;补充语言组 name_i18n(空值剔除;编辑时全量覆盖)
          const nameI18n: Record<string, string> = {};
          extraLangs.forEach(lang => {
            const v = formData.value.translations[lang]?.trim();
            if (v) nameI18n[lang] = v;
          });
          const payload: any = {
            ...formData.value,
            translations: undefined,
            name_i18n: nameI18n
          };
          const res: any = props.rowData?.id
            ? await updateDictType(payload)
            : await createDictType(payload);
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

/** 行数据回显:补充语言翻译从 row.name_i18n(map)取(排除 zh) */
const fillTranslations = (row: any) => {
  const translations: Record<string, string> = {};
  extraLangs.forEach(lang => {
    translations[lang] = row?.name_i18n?.[lang] || "";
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
    <el-form-item :label="t('system.typeKey')" prop="type_key">
      <el-input
        v-model="formData.type_key"
        :disabled="!!formData.id"
        :placeholder="t('system.plTypeKey')"
      />
      <div v-if="formData.id" class="field-tip">
        {{ t("system.tipTypeKeyFixed") }}
      </div>
    </el-form-item>
    <el-form-item :label="t('system.typeName')" prop="name">
      <el-input
        v-model="formData.name"
        :placeholder="t('system.plTypeName')"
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
        :rows="3"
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
</style>
