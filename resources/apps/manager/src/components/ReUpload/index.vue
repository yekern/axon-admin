<script setup lang="ts">
import { ref, computed, watch, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, UploadFilled, Delete, Picture } from "@element-plus/icons-vue";
import {
  uploadFile,
  getFileInfo,
  getUploadConfig,
  uploadErrorMessage,
  bytesToMb
} from "@/api/upload";
import type { UploadProps, UploadUserFile, UploadFile } from "element-plus";

defineOptions({
  name: "ReUpload"
});

const { t } = useI18n();

/** props.maxSize 默认值:未传或显式传该值时,大小上限改用服务端配置的 max_size */
const DEFAULT_MAX_SIZE_MB = 10;

interface Props {
  /** v-model 绑定的文件ID（单个）或文件ID数组（多个） */
  modelValue?: number | string | Array<number | string>;
  /** 上传类型：'image' 图片 | 'file' 文件 */
  type?: "image" | "file";
  /** 是否支持多选 */
  multiple?: boolean;
  /** 最大上传数量 */
  limit?: number;
  /** 文件大小限制（单位：MB） */
  maxSize?: number;
  /** 是否显示文件列表 */
  showFileList?: boolean;
  /** 文件列表类型 */
  listType?: "text" | "picture" | "picture-card";
  /** 是否禁用 */
  disabled?: boolean;
  /** 是否自动上传 */
  autoUpload?: boolean;
  /** 是否支持拖拽上传 */
  drag?: boolean;
  /** 接受的文件类型 */
  accept?: string;
  /** 提示文字 */
  tip?: string;
  /** 上传接口地址（可选，默认使用公共上传接口） */
  action?: string;
  /** 业务模块目录（如 user/avatar），后端按 module/年月日/文件名 存储；空走默认目录 */
  module?: string;
  /** 预览图大小（当 showFileList 为 false 且 type 为 image 时生效，单位：px，可以是数字或字符串，如：100 或 '100px'） */
  previewSize?: number | string;
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: undefined,
  type: "file",
  multiple: false,
  limit: 1,
  maxSize: 10, // 与 DEFAULT_MAX_SIZE_MB 一致
  showFileList: true,
  listType: "text",
  disabled: false,
  autoUpload: true,
  drag: false,
  accept: "",
  tip: "",
  action: "",
  module: "",
  previewSize: 148
});

const emit = defineEmits<{
  "update:modelValue": [
    value: number | string | Array<number | string> | undefined
  ];
  change: [value: number | string | Array<number | string> | undefined];
  success: [file: UploadFile, response: any];
  error: [error: Error, file: UploadFile];
  remove: [file: UploadFile];
}>();

// 文件列表
const fileList = ref<UploadUserFile[]>([]);

// 当前上传进度(Element Plus 文件列表在头像/隐藏列表模式下看不到进度,这里统一展示)
const uploading = ref(false);
const uploadPercent = ref(0);

// 文件ID映射表：uid -> fileId
const fileIdMap = ref<Map<number, number | string>>(new Map());

// 预览图片URL（用于showFileList为false时的预览）
const previewImageUrl = ref<string>("");

// 根据type设置默认的accept
const defaultAccept = computed(() => {
  if (props.accept) return props.accept;
  if (props.type === "image") {
    return "image/*";
  }
  return "";
});

// 根据type设置默认的listType
const defaultListType = computed(() => {
  if (props.listType !== "text") return props.listType;
  return props.type === "image" ? "picture-card" : "text";
});

// 服务端上传策略的单文件上限(MB);加载前用 props 默认值兜底
const serverMaxMb = ref<number | null>(null);

onMounted(async () => {
  const config = await getUploadConfig();
  serverMaxMb.value = bytesToMb(config.max_size);
});

// 生效的大小上限(MB):调用方显式传非默认 maxSize 时优先,否则用服务端 max_size
const effectiveMaxMb = computed(() =>
  props.maxSize !== DEFAULT_MAX_SIZE_MB
    ? props.maxSize
    : (serverMaxMb.value ?? props.maxSize)
);

// 根据type设置默认的tip
const defaultTip = computed(() => {
  if (props.tip) return props.tip;
  if (props.type === "image") {
    return t("reUpload.tipImage", { maxSize: effectiveMaxMb.value });
  }
  return t("reUpload.tipFile", { maxSize: effectiveMaxMb.value });
});

// 根据ID获取文件信息
const fetchFileInfo = async (id: number | string) => {
  try {
    const res = await getFileInfo(id);
    if (res.success && res.data) {
      return res.data;
    }
    return null;
  } catch (error) {
    console.error("获取文件信息失败:", error);
    return null;
  }
};

// 判断值是否为空（0、null、undefined、空字符串都视为空）
const isEmptyValue = (value: any): boolean => {
  if (value === null || value === undefined || value === "") {
    return true;
  }
  // 数字0也视为空（表示没有文件）
  if (typeof value === "number" && value === 0) {
    return true;
  }
  // 空数组视为空
  if (Array.isArray(value) && value.length === 0) {
    return true;
  }
  // 字符串0也视为空
  if (typeof value === "string" && value === "0") {
    return true;
  }
  return false;
};

// 归一化 modelValue 为附件ID数组（空值/0 忽略）
const normalizeIds = (value: any): Array<number | string> => {
  if (Array.isArray(value)) {
    return value.filter(v => !isEmptyValue(v));
  }
  return isEmptyValue(value) ? [] : [value];
};

// 当前已回显的附件ID集合（来自 fileIdMap）
const shownIds = (): Set<string> => {
  const set = new Set<string>();
  fileIdMap.value.forEach(id => set.add(String(id)));
  return set;
};

// 回显拉取序号：防止连续切换编辑对象时旧请求结果覆盖新值
let syncSeq = 0;

// 根据 modelValue 同步文件列表。
// 上传成功/移除时回调先改 fileIdMap 再 emit modelValue，此处集合已一致直接跳过，
// 避免重建列表打断正在上传的其它文件；仅当外部（切换编辑对象/重置表单）改动集合时才全量拉取。
const syncFromModel = async (value: any) => {
  const ids = normalizeIds(value);
  if (ids.length === 0) {
    fileList.value = [];
    fileIdMap.value.clear();
    previewImageUrl.value = "";
    return;
  }
  const shown = shownIds();
  if (shown.size === ids.length && ids.every(id => shown.has(String(id)))) {
    return;
  }
  const seq = ++syncSeq;
  const infos = await Promise.all(
    ids.map(async id => ({ id, info: await fetchFileInfo(id) }))
  );
  const files: UploadUserFile[] = [];
  const map = new Map<number, number | string>();
  // 预览显示优先用 preview 变体(服务端无变体的老数据/小图自动回退原图 url)
  let previewUrl = "";
  infos.forEach(({ id, info }, index) => {
    if (!info?.url) return; // 单条失败跳过，不影响其它文件回显
    const uid = Date.now() + index;
    map.set(uid, id);
    files.push({
      name:
        info.url.split("/").pop() ||
        t("reUpload.fileFallback", { index: index + 1 }),
      url: info.url,
      uid
    });
    if (!previewUrl) previewUrl = info.preview_url || info.url;
  });
  if (seq !== syncSeq) return; // 已有更新的同步，丢弃本次结果
  fileIdMap.value = map;
  fileList.value = files;
  if (props.type === "image" && !props.showFileList) {
    previewImageUrl.value = previewUrl;
  }
};

// 监听modelValue变化
watch(
  () => props.modelValue,
  value => {
    void syncFromModel(value);
  },
  { immediate: true }
);

// 上传前的校验:大小上限以服务端配置为准(显式 maxSize 覆盖优先)
const beforeUpload: UploadProps["beforeUpload"] = async rawFile => {
  const config = await getUploadConfig();
  const maxBytes =
    props.maxSize !== DEFAULT_MAX_SIZE_MB
      ? props.maxSize * 1024 * 1024
      : config.max_size;
  if (rawFile.size > maxBytes) {
    ElMessage.error(
      t("reUpload.sizeTooLarge", { maxSize: bytesToMb(maxBytes) })
    );
    return false;
  }

  // 图片类型校验
  if (props.type === "image") {
    if (!rawFile.type.startsWith("image/")) {
      ElMessage.error(t("reUpload.onlyImage"));
      return false;
    }
  }

  // 服务端扩展名白名单校验(空数组=不限制)
  if (config.allowed_types.length > 0) {
    const name = rawFile.name.toLowerCase();
    if (!config.allowed_types.some(ext => name.endsWith(ext.toLowerCase()))) {
      ElMessage.error(
        t("reUpload.typeNotAllowed", { types: config.allowed_types.join(", ") })
      );
      return false;
    }
  }

  return true;
};

// 自定义上传方法
const httpRequest: UploadProps["httpRequest"] = async options => {
  const { file, onSuccess, onError, onProgress } = options;

  try {
    // 显示上传进度(哈希→直传/代理上传→完成,uploadFile 内按阶段折算 0-100)
    uploading.value = true;
    uploadPercent.value = 0;
    onProgress({ percent: 0 } as any);

    // 调用上传接口(内部自动选择秒传/直传/单文件/分片,并回报真实进度)
    const res = await uploadFile(
      file as File,
      props.type,
      props.module || undefined,
      percent => {
        uploadPercent.value = percent;
        onProgress?.({ percent } as any);
      }
    );

    if (res.success && res.data) {
      const fileUid = (file as any).uid;

      // 保存文件ID映射
      fileIdMap.value.set(fileUid, res.data.id);

      // 更新文件列表中的文件信息
      const uploadFile = fileList.value.find(f => f.uid === fileUid);
      if (uploadFile) {
        uploadFile.url = res.data.url;
        uploadFile.name = file.name;
      }

      // 如果是图片类型且不显示文件列表，更新预览URL
      if (props.type === "image" && !props.showFileList) {
        previewImageUrl.value = res.data.url;
      }

      // 更新modelValue
      updateModelValue(res.data.id);

      // 触发成功回调
      onSuccess(res.data as any);

      // 触发success事件
      emit("success", file as any, res.data);

      onProgress({ percent: 100 } as any);
    } else {
      // uploadFile 契约上失败即抛错,此处防御异常形状
      throw new Error(t("reUpload.uploadFailRetry"));
    }
  } catch (error: any) {
    console.error("上传失败:", error);
    onError(error);
    emit("error", error, file as any);
    ElMessage.error(uploadErrorMessage(error, t("reUpload.uploadFailRetry")));
  } finally {
    uploading.value = false;
  }
};

// 更新modelValue
const updateModelValue = (fileId: number | string) => {
  if (props.multiple) {
    // 多选模式：返回数组
    const currentIds = Array.isArray(props.modelValue)
      ? [...props.modelValue]
      : [];
    if (!currentIds.includes(fileId)) {
      currentIds.push(fileId);
      emit("update:modelValue", currentIds);
      emit("change", currentIds);
    }
  } else {
    // 单选模式：返回单个ID
    emit("update:modelValue", fileId);
    emit("change", fileId);
  }
};

// 文件列表变化
const handleChange: UploadProps["onChange"] = (uploadFile, uploadFiles) => {
  fileList.value = uploadFiles;
};

// 移除文件
const handleRemove: UploadProps["onRemove"] = (uploadFile, uploadFiles) => {
  const removedFileId = fileIdMap.value.get(uploadFile.uid);

  // 从映射表中移除
  fileIdMap.value.delete(uploadFile.uid);

  fileList.value = uploadFiles;

  // 更新modelValue
  if (props.multiple) {
    // 多选模式：从数组中移除对应的ID
    const currentIds = Array.isArray(props.modelValue)
      ? [...props.modelValue]
      : [];
    const newIds = currentIds.filter(id => id !== removedFileId);
    emit("update:modelValue", newIds);
    emit("change", newIds);
  } else {
    // 单选模式：清空
    emit("update:modelValue", undefined);
    emit("change", undefined);
    // 清空预览
    if (props.type === "image" && !props.showFileList) {
      previewImageUrl.value = "";
    }
  }

  emit("remove", uploadFile);
};

// 删除前确认
const beforeRemove: UploadProps["beforeRemove"] = (uploadFile, uploadFiles) => {
  return ElMessageBox.confirm(
    t("reUpload.removeConfirm", { name: uploadFile.name })
  ).then(
    () => true,
    () => false
  );
};

// 超出限制
const handleExceed: UploadProps["onExceed"] = (files, uploadFiles) => {
  ElMessage.warning(
    t("reUpload.exceedLimit", {
      limit: props.limit,
      selected: files.length,
      total: files.length + uploadFiles.length
    })
  );
};

// 大图查看器状态（图片上传点击预览时展示,支持多图左右切换）
const previewVisible = ref(false);
const previewIndex = ref(0);
const previewUrlList = computed(() =>
  fileList.value.filter(f => f.url).map(f => f.url as string)
);

// 预览：图片走内置大图查看器；文件新窗口打开
const handlePreview: UploadProps["onPreview"] = uploadFile => {
  if (!uploadFile.url) return;
  if (props.type === "image") {
    const index = previewUrlList.value.indexOf(uploadFile.url);
    if (index < 0) return;
    previewIndex.value = index;
    previewVisible.value = true;
    return;
  }
  window.open(uploadFile.url, "_blank", "noopener,noreferrer");
};

// 移除预览图片
const handleRemovePreview = () => {
  previewImageUrl.value = "";
  fileList.value = [];
  fileIdMap.value.clear();
  emit("update:modelValue", undefined);
  emit("change", undefined);
};
</script>

<template>
  <div class="re-upload">
    <!-- 头像上传模式：预览图替换上传按钮 -->
    <template v-if="type === 'image' && !showFileList">
      <!-- 预览图模式 -->
      <div
        v-if="previewImageUrl"
        class="avatar-preview"
        :style="{
          width:
            typeof previewSize === 'number' ? `${previewSize}px` : previewSize,
          height:
            typeof previewSize === 'number' ? `${previewSize}px` : previewSize
        }"
      >
        <el-image
          :src="previewImageUrl"
          fit="cover"
          class="avatar-image"
          :preview-src-list="[previewImageUrl]"
          preview-teleported
        >
          <template #error>
            <div class="image-slot">
              <el-icon><Picture /></el-icon>
            </div>
          </template>
        </el-image>
        <div v-if="!disabled" class="avatar-actions">
          <el-button
            type="danger"
            :icon="Delete"
            circle
            size="small"
            class="avatar-delete-btn"
            @click="handleRemovePreview"
          />
        </div>
      </div>

      <!-- 上传按钮模式 -->
      <el-upload
        v-else
        v-model:file-list="fileList"
        :action="action || undefined"
        :http-request="httpRequest"
        :multiple="multiple"
        :limit="limit"
        :accept="defaultAccept"
        :show-file-list="false"
        :list-type="'picture-card'"
        :disabled="disabled"
        :auto-upload="autoUpload"
        :drag="drag"
        :before-upload="beforeUpload"
        :on-change="handleChange"
        :on-remove="handleRemove"
        :before-remove="beforeRemove"
        :on-exceed="handleExceed"
        :on-preview="handlePreview"
        class="upload-component avatar-upload"
        :style="{
          '--preview-size':
            typeof previewSize === 'number' ? `${previewSize}px` : previewSize
        }"
      >
        <el-icon><Plus /></el-icon>

        <!-- 提示文字 -->
        <template v-if="tip || defaultTip" #tip>
          <div class="el-upload__tip">
            {{ tip || defaultTip }}
          </div>
        </template>
      </el-upload>
    </template>

    <!-- 普通上传模式（显示文件列表） -->
    <el-upload
      v-else
      v-model:file-list="fileList"
      :action="action || undefined"
      :http-request="httpRequest"
      :multiple="multiple"
      :limit="limit"
      :accept="defaultAccept"
      :show-file-list="showFileList"
      :list-type="defaultListType"
      :disabled="disabled"
      :auto-upload="autoUpload"
      :drag="drag"
      :before-upload="beforeUpload"
      :on-change="handleChange"
      :on-remove="handleRemove"
      :before-remove="beforeRemove"
      :on-exceed="handleExceed"
      :on-preview="handlePreview"
      class="upload-component"
    >
      <!-- 拖拽上传 -->
      <template v-if="drag">
        <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
        <div class="el-upload__text">
          {{ $t("reUpload.dragHint")
          }}<em>{{ $t("reUpload.clickToUpload") }}</em>
        </div>
      </template>

      <!-- 图片上传：使用picture-card样式 -->
      <template
        v-else-if="type === 'image' && defaultListType === 'picture-card'"
      >
        <el-icon><Plus /></el-icon>
      </template>

      <!-- 文件上传：使用按钮 -->
      <template v-else>
        <el-button type="primary">
          <el-icon><Plus /></el-icon>
          {{ $t("reUpload.clickToUpload") }}
        </el-button>
      </template>

      <!-- 提示文字 -->
      <template v-if="tip || defaultTip" #tip>
        <div class="el-upload__tip">
          {{ tip || defaultTip }}
        </div>
      </template>
    </el-upload>

    <!-- 上传进度(头像模式/隐藏文件列表时 Element Plus 不显示进度条) -->
    <div v-if="uploading" class="upload-progress">
      <el-progress
        :percentage="uploadPercent"
        :stroke-width="4"
        :show-text="false"
      />
      <span class="upload-progress-text">
        {{ t("reUpload.uploading") }} {{ uploadPercent }}%
      </span>
    </div>

    <!-- 图片大图查看器（预览多图/单图） -->
    <el-image-viewer
      v-if="previewVisible"
      :url-list="previewUrlList"
      :initial-index="previewIndex"
      @close="previewVisible = false"
    />
  </div>
</template>

<style lang="scss" scoped>
.re-upload {
  width: 100%;

  .upload-component {
    width: 100%;
  }

  :deep(.el-upload) {
    width: 100%;
  }

  :deep(.el-upload--picture-card) {
    width: 148px;
    height: 148px;
  }

  :deep(.el-upload-list--picture-card) {
    .el-upload-list__item {
      width: 148px;
      height: 148px;
    }
  }

  // 头像上传模式样式
  .avatar-preview {
    position: relative;
    display: inline-block;
    overflow: hidden;
    border: 1px dashed var(--el-border-color);
    border-radius: var(--axon-radius-xs, 6px);
    transition: border-color 0.3s;

    &:hover {
      border-color: var(--el-color-primary);
    }

    .avatar-image {
      display: block;
      width: 100%;
      height: 100%;
    }

    .image-slot {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 100%;
      height: 100%;
      font-size: 30px;
      color: var(--el-text-color-placeholder);
      background: var(--el-fill-color-light);
    }

    .avatar-actions {
      position: absolute;
      inset: 0;
      display: flex;
      align-items: center;
      justify-content: center;
      background: rgb(0 0 0 / 45%);
      border-radius: inherit;
      opacity: 0;
      transition: opacity 0.3s;
    }

    &:hover .avatar-actions {
      opacity: 1;
    }

    .avatar-delete-btn {
      width: 36px;
      height: 36px;
      color: var(--el-color-white);
      background: rgb(255 255 255 / 20%);
      border: none;

      &:hover {
        background: var(--el-color-danger);
        border: none;
      }
    }
  }

  .avatar-upload {
    :deep(.el-upload) {
      position: relative;
      display: flex;
      align-items: center;
      justify-content: center;
      width: var(--preview-size, 148px);
      height: var(--preview-size, 148px);
      overflow: hidden;
      cursor: pointer;
      border: 1px dashed var(--el-border-color);
      border-radius: var(--axon-radius-xs, 6px);
      transition: var(--el-transition-duration-fast);

      &:hover {
        border-color: var(--el-color-primary);
      }
    }

    :deep(.el-upload .el-icon) {
      font-size: 28px;
      color: var(--el-text-color-placeholder);
    }
  }
}
.upload-progress {
  margin-top: 8px;

  .upload-progress-text {
    display: block;
    margin-top: 2px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}
</style>
