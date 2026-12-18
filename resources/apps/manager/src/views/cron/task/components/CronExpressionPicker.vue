<script setup lang="ts">
import { ref, watch } from "vue";
import { useI18n } from "vue-i18n";

defineOptions({ name: "CronExpressionPicker" });

const { t } = useI18n();

/**
 * cron 表达式快捷选择器:常用周期档位一键生成 6 段表达式(含秒),
 * 支持每天/每周/每月的时间点细化与高级自定义。
 * 外部只需 v-model 绑定表达式字符串,组件负责档位↔表达式互转回显。
 */
const props = defineProps<{
  /** 6 段 cron 表达式(5 段会在保存时由后端补秒 0;此处仅回显) */
  modelValue: string;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: string): void;
}>();

type PresetValue =
  | "second"
  | "s5"
  | "s10"
  | "s30"
  | "minute"
  | "m5"
  | "m15"
  | "m30"
  | "hour"
  | "daily"
  | "weekly"
  | "monthly"
  | "custom";

const presetOptions: { value: PresetValue; labelKey: string }[] = [
  { value: "second", labelKey: "cron.exprPresetSecond" },
  { value: "s5", labelKey: "cron.exprPresetS5" },
  { value: "s10", labelKey: "cron.exprPresetS10" },
  { value: "s30", labelKey: "cron.exprPresetS30" },
  { value: "minute", labelKey: "cron.exprPresetMinute" },
  { value: "m5", labelKey: "cron.exprPresetM5" },
  { value: "m15", labelKey: "cron.exprPresetM15" },
  { value: "m30", labelKey: "cron.exprPresetM30" },
  { value: "hour", labelKey: "cron.exprPresetHour" },
  { value: "daily", labelKey: "cron.exprPresetDaily" },
  { value: "weekly", labelKey: "cron.exprPresetWeekly" },
  { value: "monthly", labelKey: "cron.exprPresetMonthly" },
  { value: "custom", labelKey: "cron.exprPresetCustom" }
];

const weekOptions = [
  { labelKey: "cron.exprMon", value: 1 },
  { labelKey: "cron.exprTue", value: 2 },
  { labelKey: "cron.exprWed", value: 3 },
  { labelKey: "cron.exprThu", value: 4 },
  { labelKey: "cron.exprFri", value: 5 },
  { labelKey: "cron.exprSat", value: 6 },
  { labelKey: "cron.exprSun", value: 7 }
];

const preset = ref<PresetValue>("minute");
/** 每天/每周/每月的时刻(HH:mm) */
const clockTime = ref("02:00");
/** 每周的执行日 1=周一…7=周日 */
const weekDay = ref(1);
/** 每月的执行日 1-31 */
const monthDay = ref(1);
const customExpr = ref("");

/** 本地最后 emit 的表达式:watch props 时跳过自身回写 */
let lastEmitted = "";

const pad2 = (n: number) => String(n).padStart(2, "0");

/** 由当前档位生成 6 段表达式(含秒);自定义档位直接返回输入 */
const buildExpression = (): string => {
  const [hour, minute] = clockTime.value
    .split(":")
    .map(part => parseInt(part, 10) || 0);
  switch (preset.value) {
    case "second":
      return "* * * * * *";
    case "s5":
      return "*/5 * * * * *";
    case "s10":
      return "*/10 * * * * *";
    case "s30":
      return "*/30 * * * * *";
    case "minute":
      return "0 * * * * *";
    case "m5":
      return "0 */5 * * * *";
    case "m15":
      return "0 */15 * * * *";
    case "m30":
      return "0 */30 * * * *";
    case "hour":
      return "0 0 * * * *";
    case "daily":
      return `0 ${minute} ${hour} * * *`;
    case "weekly":
      return `0 ${minute} ${hour} * * ${weekDay.value}`;
    case "monthly":
      return `0 ${minute} ${hour} ${monthDay.value} * *`;
    default:
      return customExpr.value.trim();
  }
};

/** 档位/时间点变化 → 向外输出表达式 */
watch(
  [preset, clockTime, weekDay, monthDay, customExpr],
  () => {
    const expression = buildExpression();
    if (!expression || expression === lastEmitted) return;
    lastEmitted = expression;
    emit("update:modelValue", expression);
  },
  { immediate: false }
);

/** 6 段表达式反向匹配到档位;无法匹配则落到自定义 */
const presetFromExpression = (expression: string) => {
  const fields = expression.trim().split(/\s+/);
  if (fields.length === 5) {
    // 5 段(分时日月周):由后端补秒 0,编辑态按自定义回显
    customExpr.value = expression.trim();
    preset.value = "custom";
    return;
  }
  const matchTime = (list: string[]) => {
    const hour = parseInt(list[2], 10);
    const minute = parseInt(list[1], 10);
    if (Number.isNaN(hour) || Number.isNaN(minute)) return "";
    return `${pad2(hour)}:${pad2(minute)}`;
  };
  const expr = expression.trim();
  if (/^\* \* \* \* \* \*$/.test(expr)) preset.value = "second";
  else if (/^\*\/5 \* \* \* \* \*$/.test(expr)) preset.value = "s5";
  else if (/^\*\/10 \* \* \* \* \*$/.test(expr)) preset.value = "s10";
  else if (/^\*\/30 \* \* \* \* \*$/.test(expr)) preset.value = "s30";
  else if (/^0 \* \* \* \* \*$/.test(expr)) preset.value = "minute";
  else if (/^0 \*\/5 \* \* \* \*$/.test(expr)) preset.value = "m5";
  else if (/^0 \*\/15 \* \* \* \*$/.test(expr)) preset.value = "m15";
  else if (/^0 \*\/30 \* \* \* \*$/.test(expr)) preset.value = "m30";
  else if (/^0 0 \* \* \* \*$/.test(expr)) preset.value = "hour";
  else if (/^0 \d{1,2} \d{1,2} \* \* \*$/.test(expr)) {
    preset.value = "daily";
    clockTime.value = matchTime(fields) || clockTime.value;
  } else if (/^0 \d{1,2} \d{1,2} \* \* [1-7]$/.test(expr)) {
    preset.value = "weekly";
    clockTime.value = matchTime(fields) || clockTime.value;
    weekDay.value = parseInt(fields[5], 10);
  } else if (/^0 \d{1,2} \d{1,2} \d{1,2} \* \*$/.test(expr)) {
    preset.value = "monthly";
    clockTime.value = matchTime(fields) || clockTime.value;
    monthDay.value = parseInt(fields[3], 10);
  } else {
    preset.value = "custom";
    customExpr.value = expr;
  }
};

/** 外部传入的表达式(打开编辑时回显)→ 还原档位状态;跳过自身 emit 回写 */
watch(
  () => props.modelValue,
  value => {
    const expression = (value ?? "").trim();
    if (!expression || expression === lastEmitted) return;
    lastEmitted = "";
    presetFromExpression(expression);
  }
);

// 初始值(新增场景父组件给定默认档位表达式)同样做一次档位还原
const initial = (props.modelValue ?? "").trim();
if (initial && initial !== lastEmitted) {
  presetFromExpression(initial);
}
</script>

<template>
  <div class="preset-wrap">
    <el-radio-group v-model="preset" class="preset-group">
      <el-radio-button
        v-for="option in presetOptions"
        :key="option.value"
        :value="option.value"
        >{{ t(option.labelKey) }}</el-radio-button
      >
    </el-radio-group>

    <div v-if="preset === 'daily'" class="preset-extras">
      {{ t("cron.exprPreDay") }}
      <el-time-picker
        v-model="clockTime"
        format="HH:mm"
        value-format="HH:mm"
        :placeholder="t('cron.exprPlTime')"
        style="width: 120px"
      />
      {{ t("cron.exprRun") }}
    </div>
    <div v-else-if="preset === 'weekly'" class="preset-extras">
      {{ t("cron.exprPreWeek") }}
      <el-select v-model="weekDay" style="width: 90px">
        <el-option
          v-for="option in weekOptions"
          :key="option.value"
          :label="t(option.labelKey)"
          :value="option.value"
        />
      </el-select>
      <el-time-picker
        v-model="clockTime"
        format="HH:mm"
        value-format="HH:mm"
        :placeholder="t('cron.exprPlTime')"
        style="width: 120px"
      />
      {{ t("cron.exprRun") }}
    </div>
    <div v-else-if="preset === 'monthly'" class="preset-extras">
      {{ t("cron.exprPreMonth") }}
      <el-input-number
        v-model="monthDay"
        :min="1"
        :max="31"
        size="small"
        style="width: 110px"
      />
      {{ t("cron.exprMidMonthDay") }}
      <el-time-picker
        v-model="clockTime"
        format="HH:mm"
        value-format="HH:mm"
        :placeholder="t('cron.exprPlTime')"
        style="width: 120px"
      />
      {{ t("cron.exprRun") }}
    </div>
    <div v-else-if="preset === 'custom'" class="preset-extras">
      <el-input
        v-model="customExpr"
        :placeholder="t('cron.exprPlCustom')"
        style="width: 100%"
      />
    </div>
    <div v-else class="preset-extras">
      {{ t("cron.exprCurrent")
      }}<code class="expr-text">{{ buildExpression() }}</code>
    </div>
  </div>
</template>

<style scoped>
.preset-wrap {
  width: 100%;
}

.preset-group {
  flex-wrap: wrap;
  row-gap: 8px;
  margin-bottom: 8px;
}

.preset-extras {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-top: 4px;
}

.expr-text {
  padding: 2px 6px;
  font-family: Menlo, Consolas, monospace;
  font-size: 12px;
  background: var(--el-fill-color-light);
  border-radius: var(--axon-radius-xs, 6px);
}
</style>
