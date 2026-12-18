<script setup lang="ts">
import { initRouter } from "@/router/utils";
import { isOk } from "@/utils/result";
import { storageLocal } from "@pureadmin/utils";
import { type CSSProperties, ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import { useUserStoreHook } from "@/store/modules/user";
import { usePermissionStoreHook } from "@/store/modules/permission";

defineOptions({
  name: "PermissionPage"
});

const { t } = useI18n();

const elStyle = computed((): CSSProperties => {
  return {
    width: "85vw",
    justifyContent: "start"
  };
});

const username = ref(useUserStoreHook()?.username);

// label 存 i18n key,模板渲染时 t 转换
const options = [
  {
    value: "admin",
    label: "permission.pageRoleAdmin"
  },
  {
    value: "common",
    label: "permission.pageRoleCommon"
  }
];

function onChange() {
  useUserStoreHook()
    .loginByUsername({ username: username.value, password: "admin123" })
    .then(res => {
      if (isOk(res)) {
        storageLocal().removeItem("async-routes");
        usePermissionStoreHook().clearAllCachePage();
        void initRouter().catch(() => {});
      }
    });
}
</script>

<template>
  <div>
    <p class="mb-2!">{{ t("permission.pageDesc") }}</p>
    <el-card shadow="never" :style="elStyle">
      <template #header>
        <div class="card-header">
          <span>{{ t("permission.pageCurrentRole", { name: username }) }}</span>
        </div>
      </template>
      <el-select v-model="username" class="w-[160px]!" @change="onChange">
        <el-option
          v-for="item in options"
          :key="item.value"
          :label="t(item.label)"
          :value="item.value"
        />
      </el-select>
    </el-card>
  </div>
</template>
