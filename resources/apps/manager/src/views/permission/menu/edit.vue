<script setup lang="ts">
import { ref, watch, computed } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { createMenu, updateMenu } from "@/api/menu";
import { errText, errorMessage, isOk } from "@/utils/result";
import { i18nText } from "@/utils/i18nText";
import { SUPPORT_LOCALES, LOCALE_NAMES } from "@/locales";
import IconSelecter from "@/components/IconSelecter/index.vue";
import { disableTreeNode } from "@/utils/tree";

defineOptions({
  name: "MenuEdit"
});

const { t } = useI18n();

/** 补充语言(zh 外;表单按语言列表动态渲染输入行,加语言零表单改动) */
const extraLangs = SUPPORT_LOCALES.filter(l => l !== "zh");

interface Props {
  rowData?: any; // 编辑时的行数据
  menuOptions?: any[]; // 菜单选项
  pid?: string | "0"; // 父级菜单ID（新增时使用）
  onSubmit?: (handler: () => Promise<boolean>) => void; // 注册提交处理函数
}

const props = withDefaults(defineProps<Props>(), {
  rowData: null,
  menuOptions: () => [],
  pid: () => "0"
});

const emit = defineEmits<{
  close: [args?: any];
  success: [];
}>();

// DB 菜单标题按当前语言展示:递归将 tree 的 title 换为 i18nText 取值
const localizeTreeTitles = (nodes: any[] = []): any[] =>
  nodes.map(node => ({
    ...node,
    title: i18nText(node.title_i18n, node.title),
    children: node.children?.length
      ? localizeTreeTitles(node.children)
      : node.children
  }));

// 父级菜单选项:根节点「顶级菜单」为词表文案,其余来自菜单树(已本地化)
const treeMenuOptions = computed(() => [
  { title: t("permission.menuTopLevel"), id: "0", pid: "0" },
  ...localizeTreeTitles(props.menuOptions)
]);

// 计算禁用后的菜单选项
const filteredTreeMenuOptions = computed(() => {
  const currentId = props.rowData?.id || formData.value.id;

  if (!currentId) {
    // 新增模式，不需要禁用
    return treeMenuOptions.value;
  }

  // 编辑模式，禁用当前菜单及其所有子项
  return disableTreeNode(treeMenuOptions.value, currentId);
});

// 表单数据
const formData = ref({
  id: null as string | null,
  name: "",
  title: "",
  /** 各补充语言标题(zh 走 title 字段) */
  translations: {} as Record<string, string>,
  type: 0, // 0:目录, 1:菜单, 2:按钮
  icon: "",
  path: "",
  component: "",
  sort: 0,
  is_visible: "Y", // Y:是, N:否
  status: "Y", // Y:启用, N:停用
  pid: "0",
  permission: ""
});

// 表单引用
const formRef = ref();

// 表单验证规则(computed + t,语言切换后消息即时跟随)
const rules = computed(() => ({
  name: [
    { required: true, message: t("permission.menuPlName"), trigger: "blur" }
  ],
  title: [
    { required: true, message: t("permission.menuPlTitle"), trigger: "blur" }
  ],
  type: [
    {
      required: true,
      message: t("permission.menuRuleTypeReq"),
      trigger: "change"
    }
  ],
  path: [
    {
      required: true,
      message: t("permission.menuRulePathReq"),
      trigger: "blur"
    }
  ],
  permission: [
    {
      required: true,
      message: t("permission.menuRulePermissionReq"),
      trigger: "blur"
    }
  ]
}));

// 菜单类型选项(label 存 i18n key,模板 t 渲染)
const typeOptions = [
  { label: "permission.menuTypeDir", value: 0 },
  { label: "permission.menuTypeItem", value: 1 },
  { label: "permission.menuTypeBtn", value: 2 }
];

// 是否可见选项
const visibleOptions = [
  { label: "permission.menuYes", value: "Y" },
  { label: "permission.menuNo", value: "N" }
];

// 是否启用选项
const statusOptions = [
  { label: "common.enabled", value: "Y" },
  { label: "common.disabled", value: "N" }
];

// 提交表单
const handleSubmit = async (): Promise<boolean> => {
  if (!formRef.value) return false;

  return new Promise(resolve => {
    formRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          // 三语提交:zh 走 title;补充语言组 title_i18n(空值剔除;编辑时全量覆盖)
          const titleI18n: Record<string, string> = {};
          extraLangs.forEach(lang => {
            const v = formData.value.translations[lang]?.trim();
            if (v) titleI18n[lang] = v;
          });
          const payload: any = {
            ...formData.value,
            translations: undefined,
            title_i18n: titleI18n
          };
          const res: any = formData.value.id
            ? await updateMenu(payload)
            : await createMenu(payload);
          if (isOk(res)) {
            ElMessage.success(
              formData.value.id
                ? t("common.saveSuccess")
                : t("common.createSuccess")
            );
            emit("success");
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
      const row = rowData as any;
      const translations: Record<string, string> = {};
      extraLangs.forEach(lang => {
        translations[lang] = row.title_i18n?.[lang] || "";
      });
      formData.value = {
        ...rowData,
        pid: rowData.pid ?? "0",
        translations
      };
    }
  },
  { immediate: true }
);

// 注册提交处理函数（需要在 handleSubmit 定义之后）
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
  <div class="menu-edit">
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="auto"
      label-position="right"
    >
      <el-form-item :label="t('permission.menuType')" prop="type">
        <el-radio-group v-model="formData.type">
          <el-radio-button
            v-for="option in typeOptions"
            :key="option.value"
            :value="option.value"
          >
            {{ t(option.label) }}
          </el-radio-button>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="t('permission.menuParent')" prop="pid">
        <el-cascader
          v-model="formData.pid"
          :options="filteredTreeMenuOptions"
          :props="{
            checkStrictly: true,
            emitPath: false,
            label: 'title',
            value: 'id',
            children: 'children'
          }"
          filterable
          :placeholder="t('permission.menuPlParent')"
          clearable
          style="width: 100%"
        />
      </el-form-item>
      <el-form-item :label="t('permission.menuTitle')" prop="title">
        <el-input
          v-model="formData.title"
          :placeholder="t('permission.menuPlTitle')"
          clearable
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

      <el-form-item :label="t('permission.menuName')" prop="name">
        <el-input
          v-model="formData.name"
          :placeholder="t('permission.menuPlName')"
          clearable
        />
      </el-form-item>

      <el-form-item
        v-if="formData.type !== 2"
        :label="t('permission.menuIcon')"
        prop="icon"
      >
        <IconSelecter
          v-model="formData.icon"
          :placeholder="t('permission.menuPlIcon')"
        />
      </el-form-item>

      <el-form-item
        v-if="formData.type !== 2"
        :label="t('permission.menuPath')"
        prop="path"
      >
        <el-input
          v-model="formData.path"
          :placeholder="t('permission.menuPlPath')"
          clearable
        />
      </el-form-item>

      <el-form-item
        v-if="formData.type === 1"
        :label="t('permission.menuComponent')"
        prop="component"
      >
        <el-input
          v-model="formData.component"
          :placeholder="t('permission.menuPlComponent')"
          clearable
        />
      </el-form-item>
      <el-form-item
        v-if="formData.type === 2"
        :label="t('permission.menuPermission')"
        prop="permission"
      >
        <!-- 权限码的"真身"在代码里(后端 PermRoute 路由声明 + 前端 v-auth 字面量),
             菜单只是可授予的名字:改名请先改代码声明再改这里(后端只拦"仍被接口声明引用"的码) -->
        <el-input
          v-model="formData.permission"
          :placeholder="t('permission.menuPlPermission')"
          clearable
        />
        <span class="form-hint">{{ t("permission.menuPermissionHint") }}</span>
      </el-form-item>

      <el-form-item :label="t('permission.menuSort')" prop="sort">
        <el-input-number
          v-model="formData.sort"
          :min="0"
          :max="999"
          :placeholder="t('permission.menuPlSort')"
        />
      </el-form-item>

      <el-form-item :label="t('permission.menuVisible')" prop="is_visible">
        <el-radio-group v-model="formData.is_visible">
          <el-radio-button
            v-for="option in visibleOptions"
            :key="option.value"
            :value="option.value"
          >
            {{ t(option.label) }}
          </el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="t('permission.menuEnabled')" prop="status">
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
    </el-form>
  </div>
</template>

<style lang="scss" scoped>
.menu-edit {
  padding: 20px;
}

.form-hint {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}
</style>
