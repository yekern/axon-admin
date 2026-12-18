<script setup lang="ts">
import { ref, watch } from "vue";
import { useNav } from "@/layout/hooks/useNav";

const screenIcon = ref();
const { toggle, isFullscreen, Fullscreen, ExitFullscreen } = useNav();

isFullscreen.value = !!(
  document.fullscreenElement ||
  document.webkitFullscreenElement ||
  document.mozFullScreenElement ||
  document.msFullscreenElement
);

watch(
  isFullscreen,
  full => {
    screenIcon.value = full ? ExitFullscreen : Fullscreen;
  },
  {
    immediate: true
  }
);
</script>

<template>
  <span
    v-tippy="{
      content: isFullscreen
        ? $t('framework.exitFullscreen')
        : $t('framework.fullscreen'),
      placement: 'bottom',
      zIndex: 41000
    }"
    class="fullscreen-icon navbar-bg-hover"
    :aria-label="
      isFullscreen ? $t('framework.exitFullscreen') : $t('framework.fullscreen')
    "
    @click="toggle"
  >
    <IconifyIconOffline :icon="screenIcon" />
  </span>
</template>
