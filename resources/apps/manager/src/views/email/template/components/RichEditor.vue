<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage, ElMessageBox } from "element-plus";
import { useEditor, EditorContent } from "@tiptap/vue-3";
import StarterKit from "@tiptap/starter-kit";
import Image from "@tiptap/extension-image";
import TextAlign from "@tiptap/extension-text-align";
import Placeholder from "@tiptap/extension-placeholder";
import { ReAssetPicker } from "@/components/ReAssetPicker";
import { getFileInfo } from "@/api/upload";
import { errorMessage } from "@/utils/result";
import {
  ChatLineSquare,
  Delete,
  Link as LinkIcon,
  List,
  Minus,
  Picture,
  RefreshLeft,
  RefreshRight
} from "@element-plus/icons-vue";

defineOptions({ name: "EmailRichEditor" });

const props = defineProps<{
  modelValue: string;
  params?: string[];
}>();

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const { t } = useI18n();

/** 工具栏高亮依赖编辑器事务；Tiptap 实例本身不是响应式的，用 revision 触发重渲染 */
const revision = ref(0);
const sourceMode = ref(false);
const sourceText = ref("");

const editor = useEditor({
  content: props.modelValue || "<p></p>",
  extensions: [
    // Tiptap 3 的 StarterKit 已内置 Link/Underline，避免重复注册
    StarterKit.configure({
      link: {
        openOnClick: false,
        autolink: true,
        linkOnPaste: true,
        HTMLAttributes: { rel: "noopener noreferrer", target: "_blank" }
      }
    }),
    Image.configure({ inline: false, allowBase64: false }),
    TextAlign.configure({ types: ["heading", "paragraph"] }),
    Placeholder.configure({ placeholder: t("email.editorPlaceholder") })
  ],
  editorProps: {
    attributes: {
      class: "email-editor-content",
      spellcheck: "true"
    }
  },
  onUpdate: ({ editor: instance }) => {
    emit("update:modelValue", instance.getHTML());
  },
  onTransaction: () => {
    revision.value += 1;
  }
});

const currentBlock = computed(() => {
  revision.value;
  if (!editor.value) return "paragraph";
  for (const level of [1, 2, 3]) {
    if (editor.value.isActive("heading", { level })) return String(level);
  }
  return "paragraph";
});

const isActive = (name: string, attrs?: Record<string, unknown>) => {
  revision.value;
  return editor.value?.isActive(name, attrs) ?? false;
};

const isAlign = (align: "left" | "center" | "right") => {
  revision.value;
  return editor.value?.isActive({ textAlign: align }) ?? false;
};

const setBlock = (value: string) => {
  if (!editor.value) return;
  if (value === "paragraph") {
    editor.value.chain().focus().setParagraph().run();
    return;
  }
  const level = Number(value) as 1 | 2 | 3;
  editor.value.chain().focus().setHeading({ level }).run();
};

const variableParams = computed(() => props.params ?? []);
/** 变量写法示例（避免模板里直接写双花括号导致 Vue 解析错误） */
const variableExample = "{{name}}";

/** 在光标处插入 {{key}}；变量名规则与后端/前端提取器一致 */
const insertVariable = (key: string) => {
  const name = key.trim();
  if (!/^[A-Za-z0-9_]{1,64}$/.test(name)) {
    ElMessage.error(t("email.editorVariableInvalid"));
    return;
  }
  editor.value?.chain().focus().insertContent(`{{${name}}}`).run();
};

const insertCustomVariable = async () => {
  try {
    const { value } = await ElMessageBox.prompt(
      t("email.editorVariablePrompt"),
      t("email.editorVariableTitle"),
      {
        inputPlaceholder: "name",
        confirmButtonText: t("email.ok"),
        cancelButtonText: t("common.cancel")
      }
    );
    insertVariable(String(value ?? ""));
  } catch {
    // 用户取消
  }
};

const handleVariableCommand = (command: string) => {
  if (command === "__custom__") {
    insertCustomVariable();
    return;
  }
  insertVariable(command);
};

const setLink = async () => {
  if (!editor.value) return;
  const previous = editor.value.getAttributes("link").href ?? "";
  try {
    const { value } = await ElMessageBox.prompt(
      t("email.editorLinkPrompt"),
      t("email.editorLink"),
      {
        inputValue: previous,
        inputPlaceholder: "https://example.com",
        confirmButtonText: t("email.ok"),
        cancelButtonText: t("common.cancel")
      }
    );
    const url = String(value ?? "").trim();
    if (!url) {
      editor.value.chain().focus().extendMarkRange("link").unsetLink().run();
      return;
    }
    if (!/^(https?:\/\/|mailto:|tel:)/i.test(url)) {
      ElMessage.error(t("email.editorLinkInvalid"));
      return;
    }
    editor.value
      .chain()
      .focus()
      .extendMarkRange("link")
      .setLink({ href: url })
      .run();
  } catch {
    // 用户取消
  }
};

const assetPickerRef = ref<InstanceType<typeof ReAssetPicker>>();
const pickedImageId = ref<string | undefined>(undefined);

/** 打开媒体管理器（附件库）选图；确认后按附件 URL 插入正文 */
const pickImage = async () => {
  if (!editor.value) return;
  pickedImageId.value = undefined;
  await nextTick();
  await assetPickerRef.value?.openDialog();
};

const handleImagePicked = async (value: string | Array<string> | undefined) => {
  const id = Array.isArray(value) ? value[0] : value;
  pickedImageId.value = undefined;
  if (!id) return;
  try {
    const res = await getFileInfo(id);
    if (!res?.success || !res.data?.url) {
      ElMessage.error(t("email.editorImageInvalid"));
      return;
    }
    editor.value
      ?.chain()
      .focus()
      .setImage({ src: res.data.url, alt: "" })
      .run();
  } catch (error) {
    ElMessage.error(errorMessage(error, t("email.editorImageInvalid")));
  }
};

/** 源码模式与可视化模式切换 */
const toggleSource = () => {
  if (!editor.value) return;
  if (sourceMode.value) {
    editor.value.commands.setContent(sourceText.value, {
      emitUpdate: false
    });
    emit("update:modelValue", editor.value.getHTML());
    sourceMode.value = false;
    return;
  }
  sourceText.value = editor.value.getHTML();
  sourceMode.value = true;
};

watch(sourceText, value => {
  if (sourceMode.value) emit("update:modelValue", value);
});

watch(
  () => props.modelValue,
  value => {
    if (!editor.value || sourceMode.value) return;
    if (value !== editor.value.getHTML()) {
      editor.value.commands.setContent(value || "<p></p>", {
        emitUpdate: false
      });
    }
  }
);

onBeforeUnmount(() => {
  editor.value?.destroy();
});
</script>

<template>
  <div class="rich-editor">
    <div class="editor-toolbar">
      <template v-if="!sourceMode">
        <el-button
          text
          size="small"
          :title="t('email.editorUndo')"
          :disabled="!editor?.can().undo()"
          @click="editor?.chain().focus().undo().run()"
        >
          <el-icon><RefreshLeft /></el-icon>
        </el-button>
        <el-button
          text
          size="small"
          :title="t('email.editorRedo')"
          :disabled="!editor?.can().redo()"
          @click="editor?.chain().focus().redo().run()"
        >
          <el-icon><RefreshRight /></el-icon>
        </el-button>
        <span class="toolbar-divider" />
        <el-select
          :model-value="currentBlock"
          size="small"
          class="block-select"
          @change="setBlock"
        >
          <el-option :label="t('email.editorParagraph')" value="paragraph" />
          <el-option :label="t('email.editorHeading1')" value="1" />
          <el-option :label="t('email.editorHeading2')" value="2" />
          <el-option :label="t('email.editorHeading3')" value="3" />
        </el-select>
        <span class="toolbar-divider" />
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('bold') }"
          :title="t('email.editorBold')"
          @click="editor?.chain().focus().toggleBold().run()"
        >
          <strong>B</strong>
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('italic') }"
          :title="t('email.editorItalic')"
          @click="editor?.chain().focus().toggleItalic().run()"
        >
          <em>I</em>
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('underline') }"
          :title="t('email.editorUnderline')"
          @click="editor?.chain().focus().toggleUnderline().run()"
        >
          <u>U</u>
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('strike') }"
          :title="t('email.editorStrike')"
          @click="editor?.chain().focus().toggleStrike().run()"
        >
          <s>S</s>
        </el-button>
        <span class="toolbar-divider" />
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('bulletList') }"
          :title="t('email.editorBulletList')"
          @click="editor?.chain().focus().toggleBulletList().run()"
        >
          <el-icon><List /></el-icon>
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('orderedList') }"
          :title="t('email.editorOrderedList')"
          @click="editor?.chain().focus().toggleOrderedList().run()"
        >
          1.
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('blockquote') }"
          :title="t('email.editorQuote')"
          @click="editor?.chain().focus().toggleBlockquote().run()"
        >
          <el-icon><ChatLineSquare /></el-icon>
        </el-button>
        <el-button
          text
          size="small"
          :title="t('email.editorDivider')"
          @click="editor?.chain().focus().setHorizontalRule().run()"
        >
          <el-icon><Minus /></el-icon>
        </el-button>
        <span class="toolbar-divider" />
        <el-button
          text
          size="small"
          :class="{ 'is-active': isAlign('left') }"
          :title="t('email.editorAlignLeft')"
          @click="editor?.chain().focus().setTextAlign('left').run()"
        >
          ⇤
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isAlign('center') }"
          :title="t('email.editorAlignCenter')"
          @click="editor?.chain().focus().setTextAlign('center').run()"
        >
          ↔
        </el-button>
        <el-button
          text
          size="small"
          :class="{ 'is-active': isAlign('right') }"
          :title="t('email.editorAlignRight')"
          @click="editor?.chain().focus().setTextAlign('right').run()"
        >
          ⇥
        </el-button>
        <span class="toolbar-divider" />
        <el-button
          text
          size="small"
          :class="{ 'is-active': isActive('link') }"
          :title="t('email.editorLink')"
          @click="setLink"
        >
          <el-icon><LinkIcon /></el-icon>
        </el-button>
        <!-- 素材库是跨页共享能力:attachment:view 的菜单父级在附件页,
             页面级 meta.auths 不包含它,必须用 v-perms(登录载荷全局权限) -->
        <el-button
          v-perms="'attachment:view'"
          text
          size="small"
          :title="t('email.editorImage')"
          @click="pickImage"
        >
          <el-icon><Picture /></el-icon>
        </el-button>
        <el-button
          text
          size="small"
          :title="t('email.editorClear')"
          @click="editor?.chain().focus().unsetAllMarks().clearNodes().run()"
        >
          <el-icon><Delete /></el-icon>
        </el-button>
        <span class="toolbar-divider" />
        <el-dropdown trigger="click" @command="handleVariableCommand">
          <el-button text size="small" :title="t('email.editorVariable')">
            <span class="var-glyph">{ }</span>
            <span class="var-label">{{ t("email.editorVariableShort") }}</span>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item
                v-for="param in variableParams"
                :key="param"
                :command="param"
              >
                {{ param }}
              </el-dropdown-item>
              <el-dropdown-item v-if="!variableParams.length" disabled>
                {{ t("email.editorVariableEmpty") }}
              </el-dropdown-item>
              <el-dropdown-item divided command="__custom__">
                {{ t("email.editorVariableCustom") }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </template>
    </div>

    <div class="var-hint">
      <span>{{ t("email.editorVarHint") }}</span>
      <code class="var-example">{{ variableExample }}</code>
      <span>{{ t("email.editorVarHintTail") }}</span>
      <el-button text size="small" class="source-toggle" @click="toggleSource">
        {{ sourceMode ? t("email.editorVisual") : t("email.editorSource") }}
      </el-button>
    </div>

    <div v-show="!sourceMode" class="editor-surface">
      <EditorContent v-if="editor" :editor="editor" />
    </div>
    <el-input
      v-if="sourceMode"
      v-model="sourceText"
      type="textarea"
      :rows="20"
      class="source-input"
      spellcheck="false"
    />

    <!-- 复用素材库：隐藏触发区，点工具栏图片按钮时由 openDialog 打开 -->
    <ReAssetPicker
      ref="assetPickerRef"
      v-model="pickedImageId"
      type="image"
      module="email"
      :limit="1"
      @change="handleImagePicked"
    >
      <template #trigger>
        <span class="hidden-trigger" />
      </template>
    </ReAssetPicker>
  </div>
</template>

<style scoped>
.rich-editor {
  overflow: hidden;
  border: 1px solid var(--el-border-color);
  border-radius: var(--axon-radius-xs, 6px);
}

.hidden-trigger {
  display: none;
}

.var-glyph {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-weight: 600;
}

.var-label {
  margin-left: 2px;
}

.var-hint {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  padding: 6px 10px;
  font-size: 12px;
  line-height: 18px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.var-example {
  padding: 0 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
  border-radius: 3px;
}

.editor-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
  align-items: center;
  padding: 4px 6px;
  background: var(--el-fill-color-lighter);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.toolbar-divider {
  width: 1px;
  height: 18px;
  margin: 0 4px;
  background: var(--el-border-color);
}

.source-toggle {
  margin-left: auto;
}

.block-select {
  width: 96px;
}

.editor-toolbar :deep(.el-button.is-active) {
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}

.editor-surface {
  height: 420px;
  overflow: auto;
}

.source-input :deep(textarea) {
  height: 420px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
  border: 0;
  border-radius: 0;
}

:deep(.email-editor-content) {
  min-height: 420px;
  padding: 12px 16px;
  font-size: 14px;
  line-height: 1.6;
  color: var(--el-text-color-primary);
  outline: none;
}

:deep(.email-editor-content p) {
  margin: 0 0 8px;
}

:deep(.email-editor-content h1) {
  margin: 8px 0;
  font-size: 24px;
}

:deep(.email-editor-content h2) {
  margin: 8px 0;
  font-size: 20px;
}

:deep(.email-editor-content h3) {
  margin: 8px 0;
  font-size: 16px;
}

:deep(.email-editor-content ul),
:deep(.email-editor-content ol) {
  padding-left: 24px;
  margin: 8px 0;
}

:deep(.email-editor-content blockquote) {
  padding-left: 12px;
  margin: 8px 0;
  color: var(--el-text-color-secondary);
  border-left: 3px solid var(--el-border-color);
}

:deep(.email-editor-content img) {
  max-width: 100%;
  height: auto;
}

:deep(.email-editor-content a) {
  color: var(--el-color-primary);
}

:deep(.email-editor-content hr) {
  margin: 12px 0;
  border: 0;
  border-top: 1px solid var(--el-border-color);
}

:deep(.email-editor-content p.is-editor-empty:first-child::before) {
  float: left;
  height: 0;
  color: var(--el-text-color-placeholder);
  pointer-events: none;
  content: attr(data-placeholder);
}
</style>
