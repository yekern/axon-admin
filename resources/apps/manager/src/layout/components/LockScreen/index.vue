<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { ElMessage } from "element-plus";
import { useI18n } from "vue-i18n";
import { useLockStoreHook } from "@/store/modules/lock";
import { useUserStoreHook } from "@/store/modules/user";
import { verifyPassword } from "@/api/user";
import { errText, errorMessage, isOk } from "@/utils/result";
import { resolveAvatarUrl } from "@/utils/avatar";

const { t } = useI18n();
const lockStore = useLockStoreHook();
const userStore = useUserStoreHook();

const password = ref("");
const loading = ref(false);
const inputRef = ref();
const avatarSrc = ref("");

watch(
  () => userStore.avatar,
  async avatar => {
    avatarSrc.value = await resolveAvatarUrl(avatar);
  },
  { immediate: true }
);
// 锁屏遮罩 z-index(5000)高于 ElMessage 默认层级,toast 会被挡住;
// 错误必须内联在卡片里,同时用 aria-live 让读屏软件播报。
const errorText = ref("");

watch(password, () => {
  if (errorText.value) errorText.value = "";
});

const handleUnlock = async () => {
  if (!password.value) {
    errorText.value = t("framework.lockPasswordRequired");
    return;
  }
  loading.value = true;
  errorText.value = "";
  try {
    const res: any = await verifyPassword(password.value);
    if (isOk(res)) {
      password.value = "";
      lockStore.unlock();
      ElMessage.success(t("framework.lockUnlockOk"));
    } else {
      errorText.value = errText(res, t("framework.lockUnlockFail"));
    }
  } catch (error) {
    errorText.value = errorMessage(error, t("framework.lockUnlockFail"));
  } finally {
    loading.value = false;
  }
};

onMounted(() => nextTick(() => inputRef.value?.focus()));
</script>

<template>
  <div class="lock-screen">
    <div class="lock-card">
      <el-avatar :size="64" :src="avatarSrc || undefined">
        {{ (userStore.nickname || userStore.username || "A").slice(0, 1) }}
      </el-avatar>
      <h2 class="lock-name">
        {{ userStore.nickname || userStore.username }}
      </h2>
      <p class="lock-hint">{{ t("framework.lockHint") }}</p>
      <el-input
        ref="inputRef"
        v-model="password"
        type="password"
        show-password
        size="large"
        :placeholder="t('framework.lockPasswordPl')"
        class="lock-input"
        @keyup.enter="handleUnlock"
      />
      <p v-if="errorText" class="lock-error" role="alert" aria-live="assertive">
        {{ errorText }}
      </p>
      <el-button
        type="primary"
        size="large"
        :loading="loading"
        class="lock-button"
        @click="handleUnlock"
      >
        {{ t("framework.lockUnlock") }}
      </el-button>
    </div>
  </div>
</template>

<style scoped>
.lock-screen {
  position: fixed;
  inset: 0;
  z-index: 5000;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgb(12 16 24 / 72%);
  backdrop-filter: blur(8px);
}

.lock-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: min(360px, 88vw);
  padding: 32px 28px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-lg, 16px);
  box-shadow: 0 24px 60px rgb(0 0 0 / 28%);
}

.lock-name {
  margin: 12px 0 4px;
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.lock-hint {
  margin: 0 0 20px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.lock-input {
  margin-bottom: 14px;
}

.lock-button {
  width: 100%;
}

.lock-error {
  width: 100%;
  margin: -4px 0 12px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-color-danger);
  text-align: left;
}
</style>
