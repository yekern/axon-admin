<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from "vue";
import { useI18n } from "vue-i18n";
import {
  Download,
  RefreshLeft,
  TopRight,
  ZoomIn,
  ZoomOut
} from "@element-plus/icons-vue";
import type { AttachmentPreviewFile } from "./types";

defineOptions({ name: "AttachmentPreview" });

const { t } = useI18n();

type PreviewKind =
  | "image"
  | "video"
  | "audio"
  | "pdf"
  | "docx"
  | "excel"
  | "pptx"
  | "text"
  | "unsupported";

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
const AUDIO_EXTS = [
  ".mp3",
  ".wav",
  ".ogg",
  ".oga",
  ".m4a",
  ".aac",
  ".flac",
  ".opus"
];
const TEXT_EXTS = [
  ".txt",
  ".md",
  ".markdown",
  ".json",
  ".xml",
  ".csv",
  ".log",
  ".yaml",
  ".yml",
  ".toml",
  ".ini",
  ".conf",
  ".sql",
  ".js",
  ".ts",
  ".tsx",
  ".jsx",
  ".css",
  ".scss",
  ".less",
  ".html",
  ".htm",
  ".sh",
  ".py",
  ".go",
  ".java",
  ".php",
  ".rb",
  ".c",
  ".h",
  ".cpp",
  ".rs"
];

const MIME_EXT: Record<string, string> = {
  "application/pdf": ".pdf",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
    ".docx",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": ".xlsx",
  "application/vnd.ms-excel": ".xls",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation":
    ".pptx",
  "image/jpeg": ".jpg",
  "image/png": ".png",
  "image/gif": ".gif",
  "image/webp": ".webp",
  "video/mp4": ".mp4",
  "audio/mpeg": ".mp3"
};

const MAX_TEXT_BYTES = 2 * 1024 * 1024;
/** 浏览器内解析 PDF/DOCX/XLSX/PPTX 的内存/耗时上限;超过走下载 */
const MAX_OFFICE_BYTES = 50 * 1024 * 1024;
const MIN_ZOOM = 0.5;
const MAX_ZOOM = 3;
const ZOOM_STEP = 0.1;

const visible = ref(false);
const current = ref<AttachmentPreviewFile | null>(null);
const kind = ref<PreviewKind>("unsupported");
const loading = ref(false);
const error = ref("");
const textContent = ref("");
const zoom = ref(1);
let textAbort: AbortController | null = null;

const OfficeDocx = defineAsyncComponent(async () => {
  await import("@vue-office/docx/lib/index.css");
  const mod: any = await import("@vue-office/docx");
  return mod.default ?? mod;
});
const OfficeExcel = defineAsyncComponent(async () => {
  await import("@vue-office/excel/lib/index.css");
  const mod: any = await import("@vue-office/excel");
  return mod.default ?? mod;
});
const OfficePdf = defineAsyncComponent(async () => {
  const mod: any = await import("@vue-office/pdf");
  return mod.default ?? mod;
});
const OfficePptx = defineAsyncComponent(async () => {
  const mod: any = await import("@vue-office/pptx");
  return mod.default ?? mod;
});

const officeComponent = computed(() => {
  switch (kind.value) {
    case "pdf":
      return OfficePdf;
    case "docx":
      return OfficeDocx;
    case "excel":
      return OfficeExcel;
    case "pptx":
      return OfficePptx;
    default:
      return null;
  }
});

const isOffice = computed(() => officeComponent.value !== null);
const canZoom = computed(() =>
  ["image", "pdf", "docx", "excel", "pptx", "text"].includes(kind.value)
);
const title = computed(
  () => current.value?.name || t("attachmentPreview.title")
);
const downloadUrl = computed(
  () => current.value?.downloadUrl || current.value?.url || ""
);

function extOf(file: AttachmentPreviewFile): string {
  const raw = file.name || file.url.split("?")[0].split("#")[0];
  const base = decodeURIComponent(raw.split("/").pop() || "");
  const dot = base.lastIndexOf(".");
  if (dot >= 0) return base.slice(dot).toLowerCase();
  const mime = (file.mime_type || "").toLowerCase();
  if (mime.startsWith(".")) return mime;
  return MIME_EXT[mime] || "";
}

function kindOf(ext: string): PreviewKind {
  if (IMAGE_EXTS.includes(ext)) return "image";
  if (VIDEO_EXTS.includes(ext)) return "video";
  if (AUDIO_EXTS.includes(ext)) return "audio";
  if (ext === ".pdf") return "pdf";
  if (ext === ".docx") return "docx";
  if (ext === ".xlsx" || ext === ".xls") return "excel";
  if (ext === ".pptx") return "pptx";
  if (TEXT_EXTS.includes(ext)) return "text";
  return "unsupported";
}

function reset() {
  textAbort?.abort();
  textAbort = null;
  current.value = null;
  kind.value = "unsupported";
  loading.value = false;
  error.value = "";
  textContent.value = "";
  zoom.value = 1;
}

async function loadText(file: AttachmentPreviewFile) {
  if (file.size && file.size > MAX_TEXT_BYTES) {
    error.value = t("attachmentPreview.tooLarge");
    loading.value = false;
    return;
  }
  textAbort?.abort();
  const controller = new AbortController();
  textAbort = controller;
  try {
    const res = await fetch(file.url, {
      credentials: "same-origin",
      signal: controller.signal
    });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const text = await res.text();
    if (text.length > MAX_TEXT_BYTES) {
      error.value = t("attachmentPreview.tooLarge");
    } else {
      textContent.value = text;
    }
  } catch (e: any) {
    if (e?.name !== "AbortError") {
      error.value = t("attachmentPreview.loadFail");
    }
  } finally {
    if (textAbort === controller) textAbort = null;
    loading.value = false;
  }
}

/** 打开预览:按扩展名选择图片/音视频/PDF/DOCX/XLSX/PPTX/文本/兜底 */
function open(file: AttachmentPreviewFile) {
  if (!file?.url) return;
  reset();
  current.value = {
    ...file,
    name: file.name || decodeURIComponent(file.url.split("/").pop() || "")
  };
  kind.value = kindOf(extOf(current.value));
  visible.value = true;

  if (kind.value === "unsupported") {
    error.value = t("attachmentPreview.unsupported");
    return;
  }
  if (kind.value === "text") {
    loading.value = true;
    void loadText(current.value);
    return;
  }
  if (isOffice.value) {
    if (current.value.size && current.value.size > MAX_OFFICE_BYTES) {
      error.value = t("attachmentPreview.tooLarge");
      return;
    }
    loading.value = true;
  }
}

function onRendered() {
  loading.value = false;
}

function zoomIn() {
  zoom.value = Math.min(MAX_ZOOM, +(zoom.value + ZOOM_STEP).toFixed(2));
}

function zoomOut() {
  zoom.value = Math.max(MIN_ZOOM, +(zoom.value - ZOOM_STEP).toFixed(2));
}

function resetZoom() {
  zoom.value = 1;
}

function onOfficeError() {
  loading.value = false;
  error.value = t("attachmentPreview.loadFail");
}

function onMediaError(type: "image" | "video" | "audio") {
  loading.value = false;
  error.value = t(
    type === "image"
      ? "attachmentPreview.imageLoadFail"
      : type === "video"
        ? "attachmentPreview.videoLoadFail"
        : "attachmentPreview.audioLoadFail"
  );
}

function download() {
  if (!downloadUrl.value) return;
  const a = document.createElement("a");
  a.href = downloadUrl.value;
  a.download = current.value?.name || "";
  a.target = "_blank";
  a.rel = "noopener noreferrer";
  a.click();
}

function openNewWindow() {
  if (!downloadUrl.value) return;
  window.open(downloadUrl.value, "_blank", "noopener,noreferrer");
}

defineExpose({ open });
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="title"
    width="86%"
    top="4vh"
    append-to-body
    destroy-on-close
    class="attachment-preview-dialog"
    @closed="reset"
  >
    <div class="preview-stage">
      <div v-if="canZoom && !error" class="preview-toolbar">
        <el-button-group size="small">
          <el-button
            :icon="ZoomOut"
            :title="t('attachmentPreview.zoomOut')"
            :disabled="zoom <= MIN_ZOOM"
            @click="zoomOut"
          />
          <el-button class="zoom-value" @click="resetZoom">
            {{ Math.round(zoom * 100) }}%
          </el-button>
          <el-button
            :icon="ZoomIn"
            :title="t('attachmentPreview.zoomIn')"
            :disabled="zoom >= MAX_ZOOM"
            @click="zoomIn"
          />
        </el-button-group>
        <el-button size="small" :icon="RefreshLeft" @click="resetZoom">
          {{ t("attachmentPreview.fitWindow") }}
        </el-button>
      </div>

      <div
        v-loading="loading"
        class="attachment-preview-body"
        :class="{
          'is-document': isOffice,
          'has-toolbar': canZoom && !error
        }"
      >
        <div
          v-if="!error"
          class="preview-zoom"
          :class="{ 'is-zoomed': zoom !== 1 }"
          :style="{ zoom, '--preview-zoom': zoom }"
        >
          <template v-if="current && !error">
            <img
              v-if="kind === 'image'"
              :src="current.url"
              :alt="current.name"
              class="preview-image"
              @error="onMediaError('image')"
            />
            <video
              v-else-if="kind === 'video'"
              :src="current.url"
              controls
              class="preview-video"
              @error="onMediaError('video')"
            />
            <audio
              v-else-if="kind === 'audio'"
              :src="current.url"
              controls
              class="preview-audio"
              @error="onMediaError('audio')"
            />
            <component
              :is="officeComponent"
              v-else-if="isOffice"
              :src="current.url"
              class="preview-office"
              @rendered="onRendered"
              @error="onOfficeError"
            />
            <pre v-else-if="kind === 'text'" class="preview-text">{{
              textContent
            }}</pre>
          </template>
        </div>
        <el-empty v-if="error" :description="error" />
      </div>
    </div>

    <template #footer>
      <el-button :icon="Download" @click="download">
        {{ t("attachmentPreview.download") }}
      </el-button>
      <el-button :icon="TopRight" @click="openNewWindow">
        {{ t("attachmentPreview.openNew") }}
      </el-button>
      <el-button type="primary" @click="visible = false">
        {{ t("attachmentPreview.close") }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
:global(.el-dialog.attachment-preview-dialog) {
  display: flex;
  flex-direction: column;
  height: 88vh;
  padding-bottom: 0;
  margin-top: 4vh;
}

:global(.el-dialog.attachment-preview-dialog .el-dialog__header) {
  flex-shrink: 0;
}

:global(.el-dialog.attachment-preview-dialog .el-dialog__body) {
  flex: 1;
  min-height: 0;
  max-height: none;
  overflow: hidden;
}

:global(.el-dialog.attachment-preview-dialog .el-dialog__footer) {
  flex-shrink: 0;
}

.preview-stage {
  position: relative;
  height: 100%;
}

.preview-toolbar {
  position: absolute;
  top: 8px;
  left: 50%;
  z-index: 20;
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 5px 10px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
  box-shadow: var(--el-box-shadow-light);
  transform: translateX(-50%);
}

.preview-toolbar .el-button {
  font-size: 12px;
}

.zoom-value {
  min-width: 52px;
  font-variant-numeric: tabular-nums;
}

.attachment-preview-body {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  min-height: 0;
  overflow: auto;
  scrollbar-color: var(--el-border-color-darker) var(--el-fill-color-lighter);
  scrollbar-width: thin;
}

.attachment-preview-body.has-toolbar {
  padding-top: 48px;
}

.attachment-preview-body::-webkit-scrollbar {
  width: 12px;
  height: 12px;
}

.attachment-preview-body::-webkit-scrollbar-thumb {
  background: var(--el-border-color-darker);
  border: 3px solid var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
}

.attachment-preview-body::-webkit-scrollbar-track {
  background: var(--el-fill-color-lighter);
}

.attachment-preview-body.is-document {
  display: block;
  overflow: hidden;
}

.preview-zoom {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-width: 100%;
  height: 100%;
  min-height: 100%;
}

.preview-zoom.is-zoomed {
  align-items: flex-start;
  justify-content: safe center;
}

.preview-image {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
}

.preview-zoom.is-zoomed .preview-image {
  max-width: calc(100% * var(--preview-zoom, 1));
  max-height: calc(100% * var(--preview-zoom, 1));
}

.preview-video {
  max-width: 100%;
  max-height: 100%;
}

.preview-audio {
  width: min(520px, 100%);
}

.preview-office {
  width: 100%;
  height: 100%;
  overflow: auto;
  scrollbar-color: var(--el-border-color-darker) var(--el-fill-color-lighter);
  scrollbar-width: thin;
}

/* 始终显示可见滚动条(系统默认 overlay 滚动条在长 PDF/DOCX 上容易“看不见”) */
.preview-office::-webkit-scrollbar {
  width: 12px;
  height: 12px;
}

.preview-office::-webkit-scrollbar-thumb {
  background: var(--el-border-color-darker);
  border: 3px solid var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
}

.preview-office::-webkit-scrollbar-track {
  background: var(--el-fill-color-lighter);
}

/* Excel(x-spreadsheet)自带滚动条只有 1px,覆盖成可拖拽的 12px 轨 */
.preview-office :deep(.x-spreadsheet-scrollbar.vertical) {
  width: 12px;
  overflow-y: scroll;
  scrollbar-color: var(--el-border-color-darker) var(--el-fill-color-lighter);
  scrollbar-width: thin;
  background: var(--el-fill-color-lighter);
}

.preview-office :deep(.x-spreadsheet-scrollbar.vertical > div) {
  width: 0;
  background: transparent;
}

.preview-office :deep(.x-spreadsheet-scrollbar.vertical::-webkit-scrollbar) {
  width: 12px;
}

.preview-office
  :deep(.x-spreadsheet-scrollbar.vertical::-webkit-scrollbar-thumb) {
  background: var(--el-border-color-darker);
  border: 3px solid var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
}

.preview-office
  :deep(.x-spreadsheet-scrollbar.vertical::-webkit-scrollbar-track) {
  background: var(--el-fill-color-lighter);
}

.preview-office :deep(.x-spreadsheet-scrollbar.horizontal) {
  height: 12px;
  overflow-x: scroll;
  background: var(--el-fill-color-lighter);
}

.preview-office :deep(.x-spreadsheet-scrollbar.horizontal > div) {
  height: 0;
  background: transparent;
}

.preview-office :deep(.x-spreadsheet-scrollbar.horizontal::-webkit-scrollbar) {
  height: 12px;
}

.preview-office
  :deep(.x-spreadsheet-scrollbar.horizontal::-webkit-scrollbar-thumb) {
  background: var(--el-border-color-darker);
  border: 3px solid var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
}

.preview-office
  :deep(.x-spreadsheet-scrollbar.horizontal::-webkit-scrollbar-track) {
  background: var(--el-fill-color-lighter);
}

.preview-text {
  width: 100%;
  height: auto;
  min-height: 100%;
  padding: 16px;
  margin: 0;
  overflow: visible;
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-primary);
  word-break: break-word;
  white-space: pre-wrap;
  background: var(--el-fill-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}
</style>
