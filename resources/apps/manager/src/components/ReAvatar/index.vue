<script setup lang="ts">
import { ref, watch, onMounted, computed } from "vue";
import { getFileInfo } from "@/api/upload";
import { User } from "@element-plus/icons-vue";

defineOptions({
  name: "ReAvatar"
});

interface Props {
  /** 头像ID */
  id?: number | string | null;
  /** 头像URL（如果提供了URL，则直接使用，不通过ID获取） */
  url?: string;
  /** 头像大小 */
  size?: number | "large" | "default" | "small";
  /** 头像形状 */
  shape?: "circle" | "square";
  /** 头像图标（当没有图片时显示） */
  icon?: any;
  /** 头像文字（当没有图片时显示） */
  text?: string;
  /** 头像加载失败时的回调 */
  onError?: () => void;
  /** 头像加载成功时的回调 */
  onLoad?: () => void;
}

const props = withDefaults(defineProps<Props>(), {
  id: undefined,
  url: undefined,
  size: "default",
  shape: "circle",
  icon: undefined,
  text: undefined,
  onError: undefined,
  onLoad: undefined
});

// 头像URL
const avatarUrl = ref<string>("");

// 判断值是否为空
const isEmptyValue = (value: any): boolean => {
  if (value === null || value === undefined || value === "") {
    return true;
  }
  if (typeof value === "number" && value === 0) {
    return true;
  }
  if (typeof value === "string" && value === "0") {
    return true;
  }
  return false;
};

// 根据ID获取头像URL
const fetchAvatarUrl = async (id: number | string) => {
  try {
    const res = await getFileInfo(id);
    if (res.success && res.data?.url) {
      return res.data.url;
    }
    return "";
  } catch (error) {
    console.error("获取头像信息失败:", error);
    return "";
  }
};

// 初始化头像URL
const initAvatarUrl = async () => {
  // 如果提供了URL，直接使用
  if (props.url) {
    avatarUrl.value = props.url;
    return;
  }

  // 如果没有ID或ID为空，清空URL
  if (isEmptyValue(props.id)) {
    avatarUrl.value = "";
    return;
  }

  // 根据ID获取URL
  const url = await fetchAvatarUrl(props.id!);
  avatarUrl.value = url;
};

// 监听ID和URL变化
watch(
  [() => props.id, () => props.url],
  () => {
    initAvatarUrl();
  },
  { immediate: true }
);

onMounted(() => {
  initAvatarUrl();
});

// 计算头像样式
const avatarStyle = computed(() => {
  const style: Record<string, any> = {};
  if (typeof props.size === "number") {
    style.width = `${props.size}px`;
    style.height = `${props.size}px`;
    style.fontSize = `${props.size / 2}px`;
  }
  return style;
});

// 显示文字（取第一个字符）
const displayText = computed(() => {
  if (props.text) {
    return props.text.charAt(0).toUpperCase();
  }
  return "";
});
</script>

<template>
  <el-avatar
    v-if="avatarUrl"
    :src="avatarUrl"
    :size="size"
    :shape="shape"
    :style="avatarStyle"
    @error="onError"
    @load="onLoad"
  >
    <template #default>
      <el-icon v-if="icon || (!text && !icon)"
        ><component :is="icon || User"
      /></el-icon>
      <span v-else>{{ displayText }}</span>
    </template>
  </el-avatar>
  <el-avatar v-else :size="size" :shape="shape" :style="avatarStyle">
    <el-icon v-if="icon || (!text && !icon)"
      ><component :is="icon || User"
    /></el-icon>
    <span v-else>{{ displayText }}</span>
  </el-avatar>
</template>
