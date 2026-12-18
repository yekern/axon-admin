<script setup lang="ts">
import { computed, ref, watch, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  Delete,
  Document,
  FolderOpened,
  Picture,
  Plus,
  UploadFilled,
  VideoCamera,
  ZoomIn
} from "@element-plus/icons-vue";
import {
  getFileInfo,
  uploadFile,
  getUploadConfig,
  uploadErrorMessage,
  bytesToMb
} from "@/api/upload";
import { AttachmentFileIcon } from "@/components/AttachmentFileIcon";
import { AttachmentPreview } from "@/components/AttachmentPreview";
import { RePagination } from "@/components/RePagination";
import { formatFileSize } from "@/utils/formatSize";
import {
  attachmentDelete,
  attachmentModules,
  attachmentPage,
  type AttachmentItem,
  type MediaType
} from "@/api/attachment";

defineOptions({ name: "ReAssetPicker" });

const { t } = useI18n();

/** props.maxSize 默认值:未传或显式传该值时,大小上限改用服务端配置的 max_size */
const DEFAULT_MAX_SIZE_MB = 20;

/** 图片/视频扩展名(素材类型归类,与后端 media_type 集合一致) */
const IMAGE_EXTS = [
  ".jpg",
  ".jpeg",
  ".png",
  ".gif",
  ".webp",
  ".svg",
  ".bmp",
  ".ico"
];
const VIDEO_EXTS = [".mp4", ".mov", ".avi", ".mkv", ".webm", ".flv", ".m4v"];

const MEDIA_TABS = computed<Array<{ value: MediaType; label: string }>>(() => [
  { value: "", label: t("reAssetPicker.all") },
  { value: "image", label: t("reAssetPicker.image") },
  { value: "video", label: t("reAssetPicker.video") },
  { value: "file", label: t("reAssetPicker.file") },
  { value: "archive", label: t("reAssetPicker.archive") }
]);

interface Props {
  /** v-model 附件ID(单选 string,多选 string[]) */
  modelValue?: string | Array<string>;
  /** 素材类型限定:image/video/file/archive;空=全部(弹窗内可切换类型) */
  type?: MediaType;
  /** 是否多选 */
  multiple?: boolean;
  /** 最大可选数量 */
  limit?: number;
  /** 新上传素材归属的业务模块(user/avatar 等;空走后端默认目录) */
  module?: string;
  /** 新上传文件大小限制(MB) */
  maxSize?: number;
  /** 上传 accept(仅类型 file 生效,默认不过滤) */
  accept?: string;
  /** 弹窗标题 */
  title?: string;
  /** 触发按钮文案 */
  buttonText?: string;
  /** 是否禁用 */
  disabled?: boolean;
  /**
   * 触发区图片墙/占位卡片宽高(px,仅 type="image" 生效):
   * 单选=占位预览框,多选=照片墙磁贴。默认 148×148。
   */
  width?: number;
  height?: number;
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: undefined,
  type: "",
  multiple: false,
  limit: 1,
  module: "",
  maxSize: 20, // 与 DEFAULT_MAX_SIZE_MB 一致
  accept: "",
  title: "",
  buttonText: "",
  disabled: false,
  width: 148,
  height: 148
});

const emit = defineEmits<{
  "update:modelValue": [value: string | Array<string> | undefined];
  change: [value: string | Array<string> | undefined];
  success: [response: any];
  error: [error: Error];
}>();

/** 服务端上传策略的单文件上限(MB);加载前用 props 默认值兜底 */
const serverMaxMb = ref<number | null>(null);

onMounted(async () => {
  const config = await getUploadConfig();
  serverMaxMb.value = bytesToMb(config.max_size);
});

/** 生效的大小上限(MB):调用方显式传非默认 maxSize 时优先,否则用服务端 max_size */
const effectiveMaxMb = computed(() =>
  props.maxSize !== DEFAULT_MAX_SIZE_MB
    ? props.maxSize
    : (serverMaxMb.value ?? props.maxSize)
);

/** 触发区形态随 type 自适应:image/video 走媒体墙(占位/磁贴),file/全类型走按钮+文件列表 */
const wallMode = computed(
  () => props.type === "image" || props.type === "video"
);
const isImageMode = computed(() => props.type === "image");
/** 媒体墙磁贴尺寸(px,内联样式) */
const cardStyle = computed(() => ({
  width: `${props.width}px`,
  height: `${props.height}px`
}));

/** 已选素材(触发区展示 + 弹窗打开时的初始勾选) */
interface Picked {
  id: string;
  /** 原图 URL(回显/回退基准;复制链接与提交的仍是 id) */
  url: string;
  name: string;
  /** 缩略图变体 URL(自动出现的网格缩略;空=回退 url) */
  thumb_url?: string;
  /** 预览图变体 URL(点开查看大图;空=回退 url) */
  preview_url?: string;
}
const picked = ref<Picked[]>([]);
/** 弹窗内临时选择(确定才回填) */
const pending = ref<Picked[]>([]);
const dialogVisible = ref(false);

const PAGE_SIZE = 12;
const list = ref<AttachmentItem[]>([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const gridKeyword = ref("");
const gridModule = ref("");
/** 弹窗内当前类型(受 type prop 约束) */
const tabActive = ref<MediaType>(props.type);
/** 可切换的类型页签 */
const tabs = computed(() =>
  props.type
    ? MEDIA_TABS.value.filter(t => t.value === props.type)
    : MEDIA_TABS.value
);
const moduleOptions = ref<string[]>([]);
const paginationRef = ref();

/** 上传 accept(类型 file 时用自定义 accept) */
const uploadAccept = computed(() => {
  if (props.type === "image") return "image/*";
  if (props.type === "video") return "video/*";
  return props.accept || "";
});

const extOf = (url: string) => {
  const name = decodeURIComponent(url.split("/").pop() || "");
  const dot = name.lastIndexOf(".");
  return dot >= 0 ? name.slice(dot).toLowerCase() : "";
};
const isImageUrl = (url: string) => IMAGE_EXTS.includes(extOf(url));
const isVideoUrl = (url: string) => VIDEO_EXTS.includes(extOf(url));
const fileNameOf = (url: string) =>
  decodeURIComponent(url.split("/").pop() || "") ||
  t("reAssetPicker.fallbackName");

/** modelValue 归一为 ID 数组 */
const normalizeIds = (value: any): string[] => {
  if (Array.isArray(value)) return value.filter(Boolean).map(String);
  return value ? [String(value)] : [];
};

/** 按 ID 拉取详情(url/name 从 url 派生) */
const fetchPicked = async (ids: string[]): Promise<Picked[]> => {
  const results = await Promise.all(
    ids.map(async id => {
      try {
        const res: any = await getFileInfo(id);
        if (res?.success && res.data?.url) {
          return {
            id,
            url: res.data.url,
            name: fileNameOf(res.data.url),
            thumb_url: res.data.thumb_url,
            preview_url: res.data.preview_url
          };
        }
      } catch {
        // 单个失败跳过(已删除等)
      }
      return null;
    })
  );
  return results.filter(Boolean) as Picked[];
};

/** 触发区已选与 modelValue 同步(含 0/清空) */
watch(
  () => props.modelValue,
  async value => {
    const ids = normalizeIds(value);
    picked.value = ids.length ? await fetchPicked(ids) : [];
    // 契约强制:单选模式(multiple=false)v-model 只允许单值 string|undefined——
    // 外部误传数组时仅保留首条并回写单值;多选模式回 string[],由父组件按 multiple 传参
    if (!props.multiple && ids.length > 1) {
      picked.value = picked.value.slice(0, 1);
      const single = picked.value[0]?.id;
      emit("update:modelValue", single);
      emit("change", single);
    }
  },
  { immediate: true }
);

/** 弹窗打开:同步临时选择并拉素材列表 */
const openDialog = async () => {
  if (props.disabled) return;
  const ids = normalizeIds(props.modelValue);
  picked.value = ids.length ? await fetchPicked(ids) : [];
  pending.value = picked.value.map(p => ({ ...p }));
  dialogVisible.value = true;
  gridKeyword.value = "";
  gridModule.value = "";
  tabActive.value = props.type || "";
  await Promise.all([loadModules(), fetchAssets(1)]);
};

const closeDialog = () => {
  dialogVisible.value = false;
};

/** 确定:回填 modelValue(契约:multiple=false 单选回 string|undefined,
 *  multiple=true 多选回 string[];与 v-model 绑定形态一一对应) */
const confirmPick = () => {
  const value = props.multiple
    ? pending.value.map(p => p.id)
    : pending.value[0]?.id;
  picked.value = pending.value.map(p => ({ ...p }));
  emit("update:modelValue", value);
  emit("change", value);
  dialogVisible.value = false;
};

/** 切换选中(单选互斥,多选 toggle;超过 limit 提示) */
const toggleAsset = (asset: AttachmentItem) => {
  const index = pending.value.findIndex(p => p.id === asset.id);
  if (index >= 0) {
    pending.value.splice(index, 1);
    return;
  }
  if (!props.multiple && pending.value.length > 0) {
    pending.value = [];
  }
  if (pending.value.length >= props.limit) {
    ElMessage.warning(t("reAssetPicker.maxLimitWarn", { limit: props.limit }));
    return;
  }
  pending.value.push({
    id: asset.id,
    url: asset.url,
    name: asset.name || fileNameOf(asset.url),
    thumb_url: asset.thumb_url,
    preview_url: asset.preview_url
  });
};

const removePending = (id: string) => {
  pending.value = pending.value.filter(p => p.id !== id);
};

const orderOf = (id: string) =>
  props.multiple ? pending.value.findIndex(p => p.id === id) + 1 : 0;

/** 触发区移除(直接回填;单选移除空=undefined,多选回剩余数组) */
const removePicked = (id: string) => {
  picked.value = picked.value.filter(p => p.id !== id);
  const ids = picked.value.map(p => p.id);
  const value = props.multiple ? ids : ids[0];
  emit("update:modelValue", value);
  emit("change", value);
};

/** 素材库查询 */
const fetchAssets = async (pageNum: number) => {
  loading.value = true;
  try {
    const res: any = await attachmentPage({
      page: pageNum,
      page_size: PAGE_SIZE,
      keyword: gridKeyword.value || undefined,
      module: gridModule.value || undefined,
      media_type: (props.type || tabActive.value) as MediaType
    });
    if (res?.success) {
      list.value = res.data?.items || [];
      total.value = res.data?.total || 0;
      page.value = pageNum;
      return { items: list.value, total: total.value };
    }
    ElMessage.error(res?.message || t("reAssetPicker.loadFail"));
  } finally {
    loading.value = false;
  }
  return null;
};

const handleTabChange = () => fetchAssets(1);
const handleSearch = () => fetchAssets(1);

const loadModules = async () => {
  const res: any = await attachmentModules();
  if (res?.success && Array.isArray(res.data)) {
    moduleOptions.value = res.data;
  }
};

/** 上传计数:在途/成功;全部结束后素材库回第 1 页重拉(列表按创建倒序,新素材在首页;保留筛选条件) */
let uploadInFlight = 0;
let uploadSucceeded = 0;
// 上传区隐藏了 el-upload 文件列表,进度条要自己画(多文件并发时展示最近一次进度)
const uploading = ref(false);
const uploadPercent = ref(0);
const refreshGridAfterUpload = () => {
  const pg = paginationRef.value;
  if (pg && pg.currentPage !== 1) {
    // RePagination 翻页回 1 会经其 watch 自动 fetch-data
    pg.currentPage = 1;
    return;
  }
  fetchAssets(1);
};

/** 上传(自动入素材库;成功追加到临时选择,全部上传结束后刷新素材库网格) */
const uploadRequest = async (options: any) => {
  const { file, onSuccess, onError, onProgress } = options;
  uploadInFlight++;
  uploading.value = true;
  uploadPercent.value = 0;
  try {
    const res: any = await uploadFile(
      file as File,
      (props.type || "file") as "image" | "file",
      props.module || undefined,
      percent => {
        uploadPercent.value = percent;
        onProgress?.({ percent });
      }
    );
    if (res?.success && res.data) {
      const item = {
        id: res.data.id,
        url: res.data.url,
        name: (file as File).name || fileNameOf(res.data.url)
      };
      const added = addToPending(item);
      if (!added) {
        ElMessage.warning(
          t("reAssetPicker.uploadReachLimit", { limit: props.limit })
        );
      } else {
        ElMessage.success(
          t("reAssetPicker.uploadedSelected", { name: item.name })
        );
      }
      uploadSucceeded++;
      onSuccess(res.data);
      emit("success", res.data);
    } else {
      throw new Error(res?.message || t("reAssetPicker.uploadFail"));
    }
  } catch (error: any) {
    console.error("素材上传失败:", error);
    onError(error);
    emit("error", error);
    ElMessage.error(
      uploadErrorMessage(error, t("reAssetPicker.uploadFailRetry"))
    );
  } finally {
    uploadInFlight--;
    if (uploadInFlight === 0) {
      uploading.value = false;
    }
    if (uploadInFlight === 0 && uploadSucceeded > 0) {
      uploadSucceeded = 0;
      refreshGridAfterUpload();
    }
  }
};

const addToPending = (item: Picked): boolean => {
  if (pending.value.some(p => p.id === item.id)) return true;
  if (!props.multiple && pending.value.length > 0) {
    pending.value = [];
  }
  if (pending.value.length >= props.limit) return false;
  pending.value.push(item);
  return true;
};

const beforeUpload = async (rawFile: File) => {
  const config = await getUploadConfig();
  const maxBytes =
    props.maxSize !== DEFAULT_MAX_SIZE_MB
      ? props.maxSize * 1024 * 1024
      : config.max_size;
  if (rawFile.size > maxBytes) {
    ElMessage.error(
      t("reAssetPicker.sizeTooLarge", { maxSize: bytesToMb(maxBytes) })
    );
    return false;
  }
  if (props.type === "image" && !rawFile.type.startsWith("image/")) {
    ElMessage.error(t("reAssetPicker.onlyImage"));
    return false;
  }
  if (props.type === "video" && !rawFile.type.startsWith("video/")) {
    ElMessage.error(t("reAssetPicker.onlyVideo"));
    return false;
  }
  // 服务端扩展名白名单校验(空数组=不限制)
  if (config.allowed_types.length > 0) {
    const name = rawFile.name.toLowerCase();
    if (!config.allowed_types.some(ext => name.endsWith(ext.toLowerCase()))) {
      ElMessage.error(
        t("reAssetPicker.typeNotAllowed", {
          types: config.allowed_types.join(", ")
        })
      );
      return false;
    }
  }
  return true;
};

/** 统一附件预览器:图片/音视频/PDF/Office/文本;与点选互不冲突 */
const previewRef = ref<InstanceType<typeof AttachmentPreview>>();

const previewAsset = (asset: AttachmentItem) => {
  previewRef.value?.open({
    url: asset.preview_url || asset.url,
    downloadUrl: asset.url,
    name: asset.name,
    mime_type: asset.mime_type,
    size: asset.size
  });
};

const previewPicked = (item: Picked) => {
  previewRef.value?.open({
    url: item.preview_url || item.url,
    downloadUrl: item.url,
    name: item.name
  });
};

/** 素材卡操作:复制访问链接到剪贴板 */
const copyAssetUrl = async (asset: AttachmentItem) => {
  try {
    await navigator.clipboard.writeText(asset.url);
    ElMessage.success(t("reAssetPicker.linkCopied"));
  } catch {
    // 剪贴板权限不可用(非 https/localhost)时降级提示
    ElMessage.warning(t("reAssetPicker.copyFail"));
  }
};

/** 素材卡操作:删除素材(引用方自行维护;成功后同步清理本地选择与列表) */
const deleteAsset = async (asset: AttachmentItem) => {
  try {
    await ElMessageBox.confirm(
      t("reAssetPicker.deleteConfirmMsg", { name: asset.name }),
      t("reAssetPicker.deleteTitle"),
      {
        type: "warning",
        confirmButtonText: t("reAssetPicker.deleteConfirm"),
        cancelButtonText: t("reAssetPicker.deleteCancel")
      }
    );
  } catch {
    return; // 用户取消
  }
  try {
    const res: any = await attachmentDelete([asset.id]);
    if (!res?.success) {
      ElMessage.error(res?.message || t("reAssetPicker.deleteFail"));
      return;
    }
    list.value = list.value.filter(a => a.id !== asset.id);
    pending.value = pending.value.filter(p => p.id !== asset.id);
    if (picked.value.some(p => p.id === asset.id)) {
      removePicked(asset.id); // 已确认回填的同步移除并回写父组件
    }
    ElMessage.success(t("reAssetPicker.deleted"));
  } catch (error: any) {
    ElMessage.error(error?.message || t("reAssetPicker.deleteFail"));
  }
};

defineExpose({ openDialog });
</script>

<template>
  <div class="re-asset-picker">
    <!-- 触发区:默认按钮+已选预览;可用 #trigger 插槽完全自定义 -->
    <slot name="trigger" :open="openDialog" :picked="picked">
      <!-- 媒体墙模式(触发形态随 type 与 multiple 自适应):
           单选 image/video=单张占位预览(有图覆盖占位,无图虚线占位);
           多选 image/video=照片墙磁贴;file/全类型=按钮+已选文件列表 -->
      <template v-if="wallMode && !multiple">
        <!-- 单张占位:整个占位框点击打开选择器,悬停查看大图/移除 -->
        <div
          class="wall-card"
          :class="{ 'wall-empty': !picked.length }"
          :style="cardStyle"
          @click="openDialog"
        >
          <template v-if="picked.length">
            <template v-if="isImageMode">
              <el-image
                :src="picked[0].thumb_url || picked[0].url"
                fit="cover"
                class="wall-img"
              />
              <div class="wall-mask">
                <el-icon
                  :title="$t('reAssetPicker.viewLarge')"
                  @click.stop="previewPicked(picked[0])"
                >
                  <ZoomIn />
                </el-icon>
                <el-icon
                  v-if="!disabled"
                  class="wall-remove"
                  :title="$t('reAssetPicker.remove')"
                  @click.stop="removePicked(picked[0].id)"
                >
                  <Delete />
                </el-icon>
              </div>
            </template>
            <template v-else>
              <el-icon
                class="wall-file-icon"
                :title="$t('reAssetPicker.play')"
                @click.stop="previewPicked(picked[0])"
              >
                <VideoCamera />
              </el-icon>
              <span class="wall-file-name" :title="picked[0].name">{{
                picked[0].name
              }}</span>
            </template>
          </template>
          <template v-else>
            <el-icon class="wall-add-icon">
              <Picture v-if="isImageMode" />
              <VideoCamera v-else />
            </el-icon>
            <span class="wall-add-text">{{
              buttonText || $t("reAssetPicker.chooseTitle")
            }}</span>
          </template>
        </div>
      </template>
      <template v-else-if="wallMode">
        <!-- 多选照片墙:磁贴流 + 末尾追加磁贴 -->
        <div class="picker-wall" @click="openDialog">
          <div
            v-for="item in picked"
            :key="item.id"
            class="wall-card"
            :style="cardStyle"
          >
            <template v-if="isImageMode">
              <el-image
                :src="item.thumb_url || item.url"
                fit="cover"
                class="wall-img"
              />
              <div class="wall-mask">
                <el-icon
                  :title="$t('reAssetPicker.viewLarge')"
                  @click.stop="previewPicked(item)"
                >
                  <ZoomIn />
                </el-icon>
                <el-icon
                  v-if="!disabled"
                  class="wall-remove"
                  :title="$t('reAssetPicker.remove')"
                  @click.stop="removePicked(item.id)"
                >
                  <Delete />
                </el-icon>
              </div>
            </template>
            <template v-else>
              <el-icon
                class="wall-file-icon"
                :title="$t('reAssetPicker.play')"
                @click.stop="previewPicked(item)"
              >
                <VideoCamera />
              </el-icon>
              <span class="wall-file-name" :title="item.name">{{
                item.name
              }}</span>
              <el-icon
                v-if="!disabled"
                class="wall-file-remove"
                :title="$t('reAssetPicker.remove')"
                @click.stop="removePicked(item.id)"
              >
                <Delete />
              </el-icon>
            </template>
          </div>
          <div
            v-if="!disabled && picked.length < limit"
            class="wall-card wall-empty"
            :style="cardStyle"
          >
            <el-icon class="wall-add-icon">
              <Picture v-if="isImageMode" />
              <VideoCamera v-else />
            </el-icon>
            <span class="wall-add-text">{{
              buttonText || $t("reAssetPicker.chooseTitle")
            }}</span>
          </div>
        </div>
      </template>
      <template v-else>
        <div class="picker-bar">
          <el-button
            type="primary"
            plain
            :icon="FolderOpened"
            :disabled="disabled"
            @click="openDialog"
          >
            {{ buttonText || $t("reAssetPicker.chooseTitle") }}
          </el-button>
          <div v-if="picked.length" class="picked-list">
            <div
              v-for="item in picked"
              :key="item.id"
              class="picked-item"
              :class="{ 'is-video': isVideoUrl(item.url) }"
            >
              <template v-if="isImageUrl(item.url)">
                <el-image
                  :src="item.thumb_url || item.url"
                  fit="cover"
                  class="picked-thumb"
                />
              </template>
              <template v-else>
                <el-icon class="picked-icon">
                  <VideoCamera v-if="isVideoUrl(item.url)" />
                  <Document v-else />
                </el-icon>
                <span class="picked-name" :title="item.name">{{
                  item.name
                }}</span>
              </template>
              <el-icon
                v-if="!disabled"
                class="picked-remove"
                @click.stop="removePicked(item.id)"
              >
                <Delete />
              </el-icon>
            </div>
          </div>
          <span v-else class="picker-hint">{{
            $t("reAssetPicker.pickerHint")
          }}</span>
        </div>
      </template>
    </slot>

    <!-- 素材选择弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="title || $t('reAssetPicker.chooseTitle')"
      width="960px"
      class="asset-dialog"
      append-to-body
    >
      <!-- 上传区 -->
      <div class="upload-zone">
        <el-upload
          drag
          multiple
          :accept="uploadAccept"
          :http-request="uploadRequest"
          :before-upload="beforeUpload"
          :show-file-list="false"
          :disabled="disabled"
        >
          <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
          <div class="el-upload__text">
            {{ $t("reAssetPicker.uploadDrag")
            }}<em>{{ $t("reAssetPicker.clickUpload") }}</em>
          </div>
          <template #tip>
            <div class="el-upload__tip">
              {{ $t("reAssetPicker.uploadTip", { maxSize: effectiveMaxMb }) }}
            </div>
          </template>
        </el-upload>
        <div v-if="uploading" class="asset-upload-progress">
          <el-progress
            :percentage="uploadPercent"
            :stroke-width="4"
            :show-text="false"
          />
          <span class="asset-upload-progress-text">
            {{ t("reAssetPicker.uploading") }} {{ uploadPercent }}%
          </span>
        </div>
      </div>

      <!-- 筛选区 -->
      <div class="asset-filter">
        <el-radio-group
          v-if="tabs.length > 1"
          v-model="tabActive"
          size="default"
          @change="handleTabChange"
        >
          <el-radio-button v-for="t in tabs" :key="t.value" :value="t.value">
            {{ t.label }}
          </el-radio-button>
        </el-radio-group>
        <span v-else class="asset-type-label">
          {{ tabs[0]?.label }}
        </span>
        <el-input
          v-model="gridKeyword"
          :placeholder="$t('reAssetPicker.searchPlaceholder')"
          clearable
          class="asset-keyword"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <el-select
          v-model="gridModule"
          :placeholder="$t('reAssetPicker.modulePlaceholder')"
          clearable
          filterable
          class="asset-module"
          @change="handleSearch"
        >
          <el-option
            v-for="m in moduleOptions"
            :key="m"
            :label="m"
            :value="m"
          />
        </el-select>
      </div>

      <!-- 素材网格 -->
      <div v-loading="loading" class="asset-grid-wrap">
        <div v-if="!loading && list.length === 0" class="asset-empty">
          {{ $t("reAssetPicker.noAsset") }}
        </div>
        <div v-else class="asset-grid">
          <div
            v-for="asset in list"
            :key="asset.id"
            class="asset-card"
            :class="{ 'is-active': pending.some(p => p.id === asset.id) }"
            @click="toggleAsset(asset)"
          >
            <div class="asset-thumb">
              <el-image
                v-if="isImageUrl(asset.url)"
                :src="asset.thumb_url || asset.url"
                fit="cover"
                class="asset-image"
              />
              <video
                v-else-if="isVideoUrl(asset.url)"
                :src="asset.url"
                preload="metadata"
                muted
                playsinline
                class="asset-video"
              />
              <div v-else class="asset-file">
                <AttachmentFileIcon
                  :name="asset.name"
                  :mime_type="asset.mime_type"
                  :size="48"
                />
              </div>
              <span v-if="isVideoUrl(asset.url)" class="asset-video-tag">
                {{ $t("reAssetPicker.video") }}
              </span>
              <!-- 选中态(点击整卡=选择/取消,与下方操作互不冲突) -->
              <div
                v-if="pending.some(p => p.id === asset.id)"
                class="asset-check"
              >
                <el-icon><Picture /></el-icon>
              </div>
              <span v-if="orderOf(asset.id) > 0" class="asset-order">
                {{ orderOf(asset.id) }}
              </span>
            </div>
            <div class="asset-meta">
              <span class="asset-name" :title="asset.name">{{
                asset.name
              }}</span>
              <span class="asset-size">{{ formatFileSize(asset.size) }}</span>
            </div>
            <!-- 素材操作条:预览/复制链接/删除(点击不触发选中) -->
            <div class="asset-actions" @click.stop>
              <el-link
                underline="never"
                class="asset-act"
                @click="previewAsset(asset)"
              >
                {{ $t("reAssetPicker.preview") }}
              </el-link>
              <el-link
                underline="never"
                class="asset-act"
                @click="copyAssetUrl(asset)"
              >
                {{ $t("reAssetPicker.copy") }}
              </el-link>
              <el-link
                v-if="!disabled"
                underline="never"
                class="asset-act is-danger"
                @click="deleteAsset(asset)"
              >
                {{ $t("reAssetPicker.delete") }}
              </el-link>
            </div>
          </div>
        </div>
      </div>

      <div style="display: flex; justify-content: flex-end; margin-top: 12px">
        <RePagination
          ref="paginationRef"
          :total="total"
          :fetch-data="(p: any) => fetchAssets(p.page)"
        />
      </div>

      <!-- 底部:已选汇总 -->
      <template #footer>
        <div class="asset-footer">
          <div class="asset-footer-left">
            <span class="asset-footer-label">
              {{ $t("reAssetPicker.selectedCount", { count: pending.length })
              }}<template v-if="multiple">{{
                $t("reAssetPicker.selectedLimit", { limit })
              }}</template>
            </span>
            <div v-if="pending.length" class="pending-list">
              <div v-for="item in pending" :key="item.id" class="pending-item">
                <el-image
                  v-if="isImageUrl(item.url)"
                  :src="item.thumb_url || item.url"
                  fit="cover"
                  class="pending-thumb"
                />
                <el-icon v-else class="pending-icon">
                  <VideoCamera v-if="isVideoUrl(item.url)" />
                  <Document v-else />
                </el-icon>
                <span class="pending-name" :title="item.name">
                  {{ item.name }}
                </span>
                <el-icon
                  class="pending-remove"
                  @click.stop="removePending(item.id)"
                >
                  <Delete />
                </el-icon>
              </div>
            </div>
          </div>
          <div class="asset-footer-right">
            <el-button @click="closeDialog">{{
              $t("reAssetPicker.cancel")
            }}</el-button>
            <el-button
              type="primary"
              :disabled="!pending.length"
              @click="confirmPick"
            >
              {{
                $t("reAssetPicker.confirm") +
                (pending.length ? `(${pending.length})` : "")
              }}
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>

    <!-- 统一附件预览器 -->
    <AttachmentPreview ref="previewRef" />
  </div>
</template>

<style lang="scss" scoped>
.re-asset-picker {
  width: 100%;
}

.picker-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.picker-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.picked-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}

.picked-item {
  position: relative;
  display: flex;
  gap: 4px;
  align-items: center;
  max-width: 220px;
  padding: 2px 6px 2px 2px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);

  &:hover .picked-remove {
    opacity: 1;
  }

  &.is-video {
    border-color: var(--el-color-primary-light-5);
  }
}

.picked-thumb {
  width: 32px;
  height: 32px;
  border-radius: 3px;
}

.picked-icon {
  font-size: 20px;
  color: var(--el-color-primary);
}

.picked-name {
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 12px;
  white-space: nowrap;
}

.picked-remove {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s;

  &:hover {
    color: var(--el-color-danger);
  }
}

/* 媒体墙触发区(image 占位/照片墙,video 磁贴) */
.picker-wall {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.wall-card {
  position: relative;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: 4px;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  cursor: pointer;
  background: var(--el-fill-color-blank);
  border: 1px solid var(--el-border-color);
  border-radius: var(--axon-radius-xs, 6px);
}

.wall-img {
  display: block;
  width: 100%;
  height: 100%;
}

.wall-mask {
  position: absolute;
  inset: 0;
  display: flex;
  gap: 16px;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  color: white;
  background: rgb(0 0 0 / 45%);
  opacity: 0;
  transition: opacity 0.2s;
}

.wall-card:hover .wall-mask {
  opacity: 1;
}

.wall-remove:hover {
  color: var(--el-color-danger);
}

/* 视频磁贴内容(无缩略,图标+文件名) */
.wall-file-icon {
  font-size: 28px;
  color: var(--el-color-primary);
}

.wall-file-name {
  max-width: calc(100% - 12px);
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 11px;
  white-space: nowrap;
}

.wall-file-remove {
  position: absolute;
  top: 4px;
  right: 4px;
  padding: 2px;
  font-size: 14px;
  color: white;
  background: rgb(0 0 0 / 45%);
  border-radius: 50%;
}

/* 空占位/追加磁贴(单选无图占位、多选尾部追加) */
.wall-empty {
  gap: 6px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
  border-style: dashed;
}

.wall-empty:hover {
  color: var(--el-color-primary);
  border-color: var(--el-color-primary);
}

.wall-add-icon {
  font-size: 22px;
}

.wall-add-text {
  font-size: 12px;
}

.upload-zone {
  margin-bottom: 12px;
}

.asset-filter {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-bottom: 12px;
}

.asset-type-label {
  min-width: 48px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.asset-keyword {
  width: 220px;
}

.asset-module {
  width: 170px;
}

.asset-grid-wrap {
  min-height: 260px;
}

.asset-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 10px;
}

.asset-empty {
  padding: 60px 0;
  color: var(--el-text-color-secondary);
  text-align: center;
}

.asset-card {
  overflow: hidden;
  cursor: pointer;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
  transition: border-color 0.2s;

  &:hover {
    border-color: var(--el-color-primary);
  }

  &.is-active {
    border-color: var(--el-color-primary);

    .asset-meta {
      background: var(--el-color-primary-light-9);
    }
  }
}

// 组件内 el-image 缩略图统一裁剪(内层 img 需显式约束,否则按原图尺寸渲染)
:deep(.el-image__inner) {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.asset-thumb {
  position: relative;
  width: 100%;
  height: 88px;
  background: var(--el-fill-color-light);
}

.asset-image,
.asset-video {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.asset-file {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-size: 34px;
  color: var(--el-text-color-placeholder);
}

.asset-video-tag {
  position: absolute;
  top: 4px;
  left: 4px;
  padding: 0 4px;
  font-size: 10px;
  line-height: 16px;
  color: white;
  background: rgb(0 0 0 / 55%);
  border-radius: 3px;
}

.asset-check {
  position: absolute;
  top: 4px;
  right: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  font-size: 12px;
  color: var(--axon-on-primary);
  background: var(--el-color-primary);
  border-radius: 50%;
}

.asset-order {
  position: absolute;
  top: 4px;
  left: 4px;
  min-width: 18px;
  padding: 0 4px;
  font-size: 12px;
  line-height: 18px;
  color: var(--axon-on-primary);
  text-align: center;
  background: var(--el-color-primary);
  border-radius: var(--axon-radius-sm, 8px);
}

.asset-meta {
  display: flex;
  gap: 4px;
  align-items: center;
  justify-content: space-between;
  padding: 5px 6px;
  transition: background 0.2s;
}

.asset-name {
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 12px;
  white-space: nowrap;
}

.asset-size {
  flex-shrink: 0;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

/* 素材卡底部操作条(预览/复制/删除,与点选互不冲突) */
.asset-actions {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  padding: 3px 2px 5px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.asset-act {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;

  &:hover {
    color: var(--el-color-primary);
  }

  &.is-danger:hover {
    color: var(--el-color-danger);
  }
}

.asset-footer {
  display: flex;
  gap: 16px;
  align-items: center;
  justify-content: space-between;
}

.asset-footer-left {
  display: flex;
  gap: 8px;
  align-items: center;
  min-width: 0;
}

.asset-footer-label {
  flex-shrink: 0;
  font-size: 13px;
  color: var(--el-text-color-primary);
}

.pending-list {
  display: flex;
  gap: 4px;
  align-items: center;
  overflow-x: auto;
}

.pending-item {
  position: relative;
  display: flex;
  gap: 2px;
  align-items: center;
  padding: 1px 4px 1px 1px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);

  &:hover .pending-remove {
    opacity: 1;
  }
}

.pending-thumb {
  width: 26px;
  height: 26px;
  border-radius: 3px;
}

.pending-icon {
  font-size: 16px;
  color: var(--el-color-primary);
}

.pending-name {
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 12px;
  white-space: nowrap;
}

.pending-remove {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s;

  &:hover {
    color: var(--el-color-danger);
  }
}

// 弹窗内容限高滚动,footer(已选汇总+确定)常驻视口
:deep(.asset-dialog .el-dialog__body) {
  max-height: calc(100vh - 250px);
  overflow-y: auto;
}

.asset-upload-progress {
  margin-top: 8px;

  .asset-upload-progress-text {
    display: block;
    margin-top: 2px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}
</style>
