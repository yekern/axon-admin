<script setup lang="ts">
import { useBoolean } from "../../hooks/useBoolean";
import SearchModal from "./components/SearchModal.vue";

const { bool: show, toggle } = useBoolean();
function handleSearch() {
  toggle();
}
</script>

<template>
  <div>
    <div
      v-tippy="{
        content: $t('framework.searchMenu'),
        placement: 'bottom',
        zIndex: 41000
      }"
      class="search-container w-[40px] h-[52px] flex-c cursor-pointer navbar-bg-hover"
      :aria-label="$t('framework.searchMenu')"
      @click="handleSearch"
    >
      <IconifyIconOffline icon="ri/search-line" />
    </div>
    <SearchModal v-model:value="show" />
  </div>
</template>
