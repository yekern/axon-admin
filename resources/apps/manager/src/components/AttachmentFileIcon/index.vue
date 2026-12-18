<script setup lang="ts">
import { computed } from "vue";
import {
  DataLine,
  Document,
  Files,
  Headset,
  Monitor,
  Picture,
  VideoCamera
} from "@element-plus/icons-vue";

defineOptions({ name: "AttachmentFileIcon" });

const props = withDefaults(
  defineProps<{
    name?: string;
    mime_type?: string;
    size?: number;
    /** 是否显示类型文字(PDF/DOC/XLS...) */
    showLabel?: boolean;
  }>(),
  { name: "", mime_type: "", size: 44, showLabel: true }
);

const MIME_EXT: Record<string, string> = {
  "application/pdf": ".pdf",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
    ".docx",
  "application/msword": ".doc",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": ".xlsx",
  "application/vnd.ms-excel": ".xls",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation":
    ".pptx",
  "application/vnd.ms-powerpoint": ".ppt",
  "application/zip": ".zip",
  "image/jpeg": ".jpg",
  "image/png": ".png",
  "image/gif": ".gif",
  "image/webp": ".webp",
  "video/mp4": ".mp4",
  "audio/mpeg": ".mp3"
};

function extOf(name?: string, mime?: string): string {
  const base = decodeURIComponent((name || "").split("?")[0].split("#")[0]);
  const dot = base.lastIndexOf(".");
  if (dot >= 0) return base.slice(dot).toLowerCase();
  const m = (mime || "").toLowerCase();
  if (m.startsWith(".")) return m;
  return MIME_EXT[m] || "";
}

type IconMeta = {
  label: string;
  icon: any;
  color: string;
};

const meta = computed<IconMeta>(() => {
  const ext = extOf(props.name, props.mime_type);
  if (ext === ".pdf")
    return { label: "PDF", icon: Document, color: "var(--axon-danger)" };
  if ([".doc", ".docx", ".rtf", ".odt"].includes(ext))
    return { label: "DOC", icon: Document, color: "var(--c1)" };
  if ([".xls", ".xlsx", ".csv", ".ods"].includes(ext))
    return { label: "XLS", icon: DataLine, color: "var(--axon-success)" };
  if ([".ppt", ".pptx", ".odp"].includes(ext))
    return { label: "PPT", icon: Monitor, color: "var(--c4)" };
  if ([".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz"].includes(ext))
    return { label: "ZIP", icon: Files, color: "var(--c3)" };
  if ([".mp4", ".mov", ".avi", ".mkv", ".webm", ".flv", ".m4v"].includes(ext))
    return { label: "VID", icon: VideoCamera, color: "var(--c6)" };
  if ([".mp3", ".wav", ".ogg", ".m4a", ".aac", ".flac", ".opus"].includes(ext))
    return { label: "AUD", icon: Headset, color: "var(--c2)" };
  if (
    [".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".ico"].includes(
      ext
    )
  )
    return { label: "IMG", icon: Picture, color: "var(--c2)" };
  if (
    [
      ".txt",
      ".md",
      ".markdown",
      ".json",
      ".xml",
      ".log",
      ".yaml",
      ".yml",
      ".toml",
      ".ini",
      ".conf",
      ".sql",
      ".js",
      ".ts",
      ".css",
      ".html",
      ".htm",
      ".sh",
      ".py",
      ".go",
      ".java",
      ".php"
    ].includes(ext)
  )
    return {
      label: "TXT",
      icon: Document,
      color: "var(--axon-text-secondary)"
    };
  return { label: "FILE", icon: Document, color: "var(--axon-text-tertiary)" };
});
</script>

<template>
  <div
    class="file-type-icon"
    :style="{
      '--icon-color': meta.color,
      '--icon-size': `${size}px`
    }"
    :title="name || meta.label"
  >
    <el-icon><component :is="meta.icon" /></el-icon>
    <span v-if="showLabel" class="file-type-label">{{ meta.label }}</span>
  </div>
</template>

<style scoped>
.file-type-icon {
  display: inline-flex;
  flex: none;
  flex-direction: column;
  gap: 1px;
  align-items: center;
  justify-content: center;
  width: var(--icon-size);
  height: var(--icon-size);
  color: var(--icon-color);
  background: color-mix(in srgb, var(--icon-color) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--icon-color) 28%, transparent);
  border-radius: var(--axon-radius-xs, 6px);
}

.file-type-icon .el-icon {
  font-size: calc(var(--icon-size) * 0.46);
}

.file-type-label {
  font-size: calc(var(--icon-size) * 0.22);
  font-weight: 600;
  line-height: 1;
}
</style>
