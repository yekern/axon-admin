<script setup lang="ts">
import { hasPerms } from "@/utils/auth";
import { useUserStoreHook } from "@/store/modules/user";
import { useI18n } from "vue-i18n";

const { permissions } = useUserStoreHook();
const { t } = useI18n();

defineOptions({
  name: "PermissionButtonLogin"
});
</script>

<template>
  <div>
    <p class="mb-2!">{{ t("permission.btnCurrentCodes") }}{{ permissions }}</p>
    <p v-show="permissions?.[0] === '*:*:*'" class="mb-2!">
      {{ t("permission.btnSuperAll") }}
    </p>

    <el-card shadow="never" class="mb-2">
      <template #header>
        <div class="card-header">{{ t("permission.btnComponent") }}</div>
      </template>
      <el-space wrap>
        <Perms value="permission:btn:add">
          <el-button plain type="warning">{{
            t("permission.btnHasCodeAdd")
          }}</el-button>
        </Perms>
        <Perms :value="['permission:btn:edit']">
          <el-button plain type="primary">{{
            t("permission.btnHasCodeEdit")
          }}</el-button>
        </Perms>
        <Perms
          :value="[
            'permission:btn:add',
            'permission:btn:edit',
            'permission:btn:delete'
          ]"
        >
          <el-button plain type="danger">{{
            t("permission.btnHasCodeDelete")
          }}</el-button>
        </Perms>
      </el-space>
    </el-card>

    <el-card shadow="never" class="mb-2">
      <template #header>
        <div class="card-header">{{ t("permission.btnFunction") }}</div>
      </template>
      <el-space wrap>
        <el-button v-if="hasPerms('permission:btn:add')" plain type="warning">
          {{ t("permission.btnHasCodeAdd") }}
        </el-button>
        <el-button
          v-if="hasPerms(['permission:btn:edit'])"
          plain
          type="primary"
        >
          {{ t("permission.btnHasCodeEdit") }}
        </el-button>
        <el-button
          v-if="
            hasPerms([
              'permission:btn:add',
              'permission:btn:edit',
              'permission:btn:delete'
            ])
          "
          plain
          type="danger"
        >
          {{ t("permission.btnHasCodeDelete") }}
        </el-button>
      </el-space>
    </el-card>

    <el-card shadow="never">
      <template #header>
        <div class="card-header">{{ t("permission.btnDirective") }}</div>
      </template>
      <el-space wrap>
        <el-button v-perms="'permission:btn:add'" plain type="warning">
          {{ t("permission.btnHasCodeAdd") }}
        </el-button>
        <el-button v-perms="['permission:btn:edit']" plain type="primary">
          {{ t("permission.btnHasCodeEdit") }}
        </el-button>
        <el-button
          v-perms="[
            'permission:btn:add',
            'permission:btn:edit',
            'permission:btn:delete'
          ]"
          plain
          type="danger"
        >
          {{ t("permission.btnHasCodeDelete") }}
        </el-button>
      </el-space>
    </el-card>
  </div>
</template>
