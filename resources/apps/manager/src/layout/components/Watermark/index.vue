<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useUserStoreHook } from "@/store/modules/user";

/**
 * 页面水印:固定铺满视口的低透明度文字(用户名 + 昵称 + 时间),
 * 不拦截鼠标事件。开关在「系统设置 → 界面显示 → 页面水印」。
 *
 * 用 canvas 画一小块 tile 作为 background-image,避免几十个 DOM 节点;
 * 时间只精确到分钟,页面长时间不刷新也不会永久停在旧时间(每分钟重画一次)。
 */
const userStore = useUserStoreHook();
const dataUrl = ref("");
let timer: ReturnType<typeof setInterval> | null = null;

const label = computed(
  () => userStore.nickname || userStore.username || "Axon"
);
const account = computed(() => userStore.username || "");

function draw() {
  const tileW = 280;
  const tileH = 150;
  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const canvas = document.createElement("canvas");
  canvas.width = tileW * dpr;
  canvas.height = tileH * dpr;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.scale(dpr, dpr);
  ctx.clearRect(0, 0, tileW, tileH);
  ctx.translate(tileW / 2, tileH / 2);
  ctx.rotate((-22 * Math.PI) / 180);
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.font = "600 13px ui-sans-serif, system-ui, -apple-system, sans-serif";
  ctx.fillStyle = "rgba(128, 128, 128, 0.16)";
  const line1 = account.value
    ? `${label.value} (${account.value})`
    : label.value;
  const line2 = new Date().toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false
  });
  ctx.fillText(line1, 0, -10);
  ctx.fillText(line2, 0, 12);
  dataUrl.value = canvas.toDataURL("image/png");
}

onMounted(() => {
  draw();
  timer = setInterval(draw, 60 * 1000);
});

onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
});
</script>

<template>
  <div
    aria-hidden="true"
    class="axon-watermark"
    :style="{
      backgroundImage: `url(${dataUrl})`,
      backgroundSize: '280px 150px'
    }"
  />
</template>

<style scoped>
.axon-watermark {
  position: fixed;
  inset: 0;
  z-index: 3000;
  pointer-events: none;
  user-select: none;
  background-repeat: repeat;
}
</style>
