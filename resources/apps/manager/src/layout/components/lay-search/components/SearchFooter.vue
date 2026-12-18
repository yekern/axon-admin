<script setup lang="ts">
import { useNav } from "@/layout/hooks/useNav";
import MdiKeyboardEsc from "@/assets/svg/keyboard_esc.svg?component";
import EnterOutlined from "@/assets/svg/enter_outlined.svg?component";
import ArrowUpLine from "~icons/ri/arrow-up-line";
import ArrowDownLine from "~icons/ri/arrow-down-line";

withDefaults(defineProps<{ total?: number }>(), {
  total: 0
});

const { device } = useNav();
</script>

<template>
  <div class="search-footer text-[var(--axon-text)]">
    <span class="search-footer-item">
      <EnterOutlined class="icon" />
      {{ $t("framework.search.confirm") }}
    </span>
    <span class="search-footer-item">
      <IconifyIconOffline :icon="ArrowUpLine" class="icon" />
      <IconifyIconOffline :icon="ArrowDownLine" class="icon" />
      {{ $t("framework.search.switch") }}
    </span>
    <span class="search-footer-item">
      <MdiKeyboardEsc class="icon" />
      {{ $t("framework.search.close") }}
    </span>
    <p v-if="device !== 'mobile' && total > 0" class="search-footer-total">
      {{ $t("framework.search.total", { n: total }) }}
    </p>
  </div>
</template>

<style lang="scss" scoped>
.search-footer {
  display: flex;

  .search-footer-item {
    display: flex;
    align-items: center;
    margin-right: 14px;
  }

  .icon {
    padding: 2px;
    margin-right: 3px;
    font-size: 20px;
    box-shadow:
      inset 0 -2px var(--axon-border-strong),
      inset 0 0 1px 1px var(--axon-surface),
      0 1px 2px 1px color-mix(in srgb, var(--axon-text) 30%, transparent);
  }

  .search-footer-total {
    position: absolute;
    right: 20px;
  }
}
</style>
