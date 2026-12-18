<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";
import {
  cronActionList,
  cronTaskCreate,
  cronTaskUpdate,
  type CronActionItem,
  type CronTaskItem
} from "@/api/cron";
import CronExpressionPicker from "./CronExpressionPicker.vue";

defineOptions({ name: "TaskFormDialog" });

const { t } = useI18n();

/**
 * 任务新增/编辑弹窗:表单校验 + 执行器配置(http/内置动作) + 周期档位选择。
 * 保存成功后 emit("success"),由列表页刷新。
 */
const props = defineProps<{
  /** 弹窗可见性 */
  modelValue: boolean;
  /** 编辑对象;null/undefined 表示新增 */
  task?: CronTaskItem | null;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "success"): void;
}>();

interface TaskForm {
  id: string | null;
  name: string;
  /** 6 段 cron 表达式(与 CronExpressionPicker 双向绑定) */
  expression: string;
  executor: string;
  action: string;
  target_url: string;
  method: string;
  headers: string;
  body: string;
  timeout: number;
  status: string;
  remark: string;
}

const defaultForm = (): TaskForm => ({
  id: null,
  name: "",
  expression: "0 * * * * *", // 每分钟(档位组件据此还原到「每分钟」档)
  executor: "http",
  action: "",
  target_url: "",
  method: "GET",
  headers: "",
  body: "",
  timeout: 30,
  status: "Y",
  remark: ""
});

const dialogLoading = ref(false);
const formRef = ref<FormInstance>();
const isEdit = ref(false);
const formData = ref<TaskForm>(defaultForm());

const actionOptions = ref<CronActionItem[]>([]);
const selectedAction = computed(() =>
  actionOptions.value.find(item => item.name === formData.value.action)
);

/** 表单校验规则：http 型必填 URL,internal 型必选动作 */
const rules = computed<FormRules>(() => {
  const next: FormRules = {
    name: [{ required: true, message: t("cron.taskRuleName"), trigger: "blur" }]
  };
  if (formData.value.executor === "http") {
    next.target_url = [
      { required: true, message: t("cron.taskRuleUrl"), trigger: "blur" }
    ];
  } else {
    next.action = [
      { required: true, message: t("cron.taskRuleAction"), trigger: "change" }
    ];
  }
  return next;
});

const fetchActions = async () => {
  const res = await cronActionList();
  if (isOk(res)) {
    actionOptions.value = (res.data as CronActionItem[]) || [];
  }
};

/** 打开弹窗时按新增/编辑初始化表单 */
watch(
  () => props.modelValue,
  visible => {
    if (!visible) return;
    formData.value = defaultForm();
    if (props.task) {
      isEdit.value = true;
      const row = props.task;
      formData.value = {
        id: row.id,
        name: row.name,
        expression: row.expression,
        executor: row.executor,
        action: row.action,
        target_url: row.target_url,
        method: row.method || "GET",
        headers: row.headers || "",
        body: row.body || "",
        timeout: row.timeout,
        status: row.status,
        remark: row.remark
      };
    } else {
      isEdit.value = false;
    }
    fetchActions();
  }
);

const close = () => emit("update:modelValue", false);

const handleSubmit = async () => {
  if (!formData.value.expression.trim()) {
    ElMessage.error(t("cron.taskExprRequired"));
    return;
  }
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  dialogLoading.value = true;
  try {
    const payload = {
      id: formData.value.id || undefined,
      name: formData.value.name,
      expression: formData.value.expression.trim(),
      executor: formData.value.executor,
      action: formData.value.action,
      target_url: formData.value.target_url,
      method: formData.value.method,
      headers: formData.value.headers,
      body: formData.value.body,
      timeout: formData.value.timeout,
      status: formData.value.status,
      remark: formData.value.remark
    };
    const res = isEdit.value
      ? await cronTaskUpdate(payload)
      : await cronTaskCreate(payload);
    if (isOk(res)) {
      ElMessage.success(
        isEdit.value ? t("common.saveSuccess") : t("common.createSuccess")
      );
      close();
      emit("success");
    } else {
      ElMessage.error(
        errText(
          res,
          isEdit.value ? t("cron.taskSaveFail") : t("cron.taskCreateFail")
        )
      );
    }
  } catch (error: unknown) {
    ElMessage.error(
      errorMessage(
        error,
        isEdit.value ? t("cron.taskSaveFail") : t("cron.taskCreateFail")
      )
    );
  } finally {
    dialogLoading.value = false;
  }
};

onMounted(fetchActions);
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? t('cron.taskEdit') : t('cron.taskAdd')"
    width="680px"
    :close-on-click-modal="false"
    destroy-on-close
    @update:model-value="close"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="auto"
      @submit.prevent
    >
      <el-form-item :label="t('cron.taskName')" prop="name">
        <el-input
          v-model="formData.name"
          :placeholder="t('cron.taskPlNameEx')"
          maxlength="64"
        />
      </el-form-item>

      <el-form-item :label="t('cron.taskExecutorLabel')" prop="executor">
        <el-radio-group v-model="formData.executor">
          <el-radio value="http">{{ t("cron.executorHttp") }}</el-radio>
          <el-radio value="internal">{{ t("cron.executorInternal") }}</el-radio>
        </el-radio-group>
      </el-form-item>

      <!-- http 型配置 -->
      <template v-if="formData.executor === 'http'">
        <el-form-item :label="t('cron.taskUrl')" prop="target_url">
          <el-input
            v-model="formData.target_url"
            :placeholder="t('cron.taskPlUrl')"
            maxlength="500"
          />
        </el-form-item>
        <el-form-item :label="t('cron.taskMethod')">
          <el-select v-model="formData.method" style="width: 140px">
            <el-option
              v-for="m in ['GET', 'POST', 'PUT', 'DELETE', 'PATCH']"
              :key="m"
              :label="m"
              :value="m"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('cron.taskHeaders')">
          <el-input
            v-model="formData.headers"
            type="textarea"
            :rows="2"
            :placeholder="t('cron.taskPlHeaders')"
          />
          <div class="field-hint">{{ t("cron.taskHeadersHint") }}</div>
        </el-form-item>
        <el-form-item :label="t('cron.taskBody')">
          <el-input
            v-model="formData.body"
            type="textarea"
            :rows="2"
            :placeholder="t('cron.taskPlBody')"
          />
        </el-form-item>
      </template>

      <!-- internal 型配置 -->
      <template v-else>
        <el-form-item :label="t('cron.executorInternal')" prop="action">
          <el-select
            v-model="formData.action"
            :placeholder="t('cron.taskPlAction')"
            style="width: 100%"
          >
            <el-option
              v-for="option in actionOptions"
              :key="option.name"
              :label="option.name"
              :value="option.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item v-if="selectedAction">
          <el-alert
            :title="selectedAction.desc"
            type="info"
            :closable="false"
            show-icon
          />
        </el-form-item>
      </template>

      <!-- 周期档位 -->
      <el-form-item :label="t('cron.taskCycle')">
        <CronExpressionPicker v-model="formData.expression" />
      </el-form-item>

      <el-form-item :label="t('cron.taskTimeout')">
        <el-input-number
          v-model="formData.timeout"
          :min="1"
          :max="600"
          style="width: 160px"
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
          :rows="2"
          :placeholder="t('cron.taskPlRemark')"
          maxlength="255"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="close">{{ t("common.cancel") }}</el-button>
        <el-button
          type="primary"
          :loading="dialogLoading"
          @click="handleSubmit"
        >
          {{ isEdit ? t("common.save") : t("cron.taskCreate") }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<style scoped>
.field-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}
.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}
</style>
