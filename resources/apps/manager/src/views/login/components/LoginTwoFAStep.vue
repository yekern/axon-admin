<script setup lang="ts">
// 两步验证步骤(2FA/TOTP)：动态码六格输入(Element Plus Input OTP)/ 恢复码整串输入,
// 输满自动提交(@finish)。状态来自父级 LoginFormPanel 注入的登录流程。
// 步骤标题由卡片上的步骤轨承担，此处只留行为提示（不再做「框中框」分组）。
// 契约：docs/architecture/admin-totp-2fa-design.md §4/§8。
import { nextTick, onMounted, ref, watch } from "vue";
import { useLoginCopy } from "../composables/useLoginCopy";
import { useLoginFlowInject } from "../composables/useLoginFlow";
import type { InputInstance, InputOtpInstance } from "element-plus";

defineOptions({ name: "LoginTwoFAStep" });

const { loginPageConfig } = useLoginCopy();
const { ruleForm, twoFAUseRecovery, toggleTwoFAMode, exit2FA, onLogin2FA } =
  useLoginFlowInject();

const twoFAOtpRef = ref<InputOtpInstance>();
const twoFAInputRef = ref<InputInstance>();

/** 聚焦当前验证码控件(动态码=Input OTP 六格;恢复码=普通输入框) */
function focusInput() {
  nextTick(() => {
    if (twoFAUseRecovery.value) twoFAInputRef.value?.focus();
    else twoFAOtpRef.value?.focus();
  });
}

onMounted(focusInput);
// 动态码 ↔ 恢复码切换后聚焦对应控件
watch(twoFAUseRecovery, focusInput);
</script>

<template>
  <div class="twofa">
    <p class="twofa__tip">
      {{
        twoFAUseRecovery
          ? loginPageConfig.form.twofaRecoveryTip
          : loginPageConfig.form.twofaTip
      }}
    </p>

    <el-form-item prop="twoFACode" class="twofa__field">
      <el-input-otp
        v-if="!twoFAUseRecovery"
        ref="twoFAOtpRef"
        v-model="ruleForm.twoFACode"
        :length="6"
        size="large"
        class="twofa__otp"
        :aria-label="loginPageConfig.form.twofaCodePlaceholder"
        @finish="onLogin2FA"
      />
      <el-input
        v-else
        ref="twoFAInputRef"
        v-model="ruleForm.twoFACode"
        :placeholder="loginPageConfig.form.twofaRecoveryPlaceholder"
        size="large"
        maxlength="11"
        autocomplete="off"
        class="ax-field twofa__input"
      />
    </el-form-item>

    <el-form-item class="twofa__remember">
      <el-checkbox v-model="ruleForm.rememberDevice">
        {{ loginPageConfig.form.rememberDevice }}
      </el-checkbox>
    </el-form-item>

    <div class="twofa__actions">
      <button type="button" class="twofa__link" @click="toggleTwoFAMode">
        {{
          twoFAUseRecovery
            ? loginPageConfig.form.twofaUseTotp
            : loginPageConfig.form.twofaUseRecovery
        }}
      </button>
      <button type="button" class="twofa__link" @click="exit2FA">
        {{ loginPageConfig.form.twofaBack }}
      </button>
    </div>
  </div>
</template>

<style scoped lang="scss">
.twofa {
  display: flex;
  flex-direction: column;
}

.twofa__remember {
  margin: 0 0 0.4rem;
}

.twofa__tip {
  margin: 0 0 1.1rem;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--ax-ink-2);
}

.twofa__field {
  margin-bottom: 0.75rem;

  :deep(.el-form-item__content) {
    justify-content: center;
  }
}

/* 动态码六格(Element Plus Input OTP，登录页唯一使用点)：与其它输入框同底同描边，
   聚焦走信号蓝，覆盖组件库默认聚焦色 */
.twofa__otp {
  --el-input-otp-gap: 10px;
  --el-border-radius-base: 8px;

  :deep(.el-input-otp__input-field) {
    background: var(--ax-field);
    box-shadow: 0 0 0 1px var(--ax-field-line) inset;
    transition:
      box-shadow 0.2s ease,
      background 0.2s ease;

    &:hover {
      box-shadow: 0 0 0 1px var(--ax-accent-line) inset;
    }

    &:focus-within {
      background: var(--ax-card);
      box-shadow:
        0 0 0 1px var(--ax-accent) inset,
        0 0 0 4px var(--ax-accent-soft);
    }
  }

  :deep(.el-input-otp__input) {
    color: var(--ax-ink);
  }
}

/* 恢复码模式：整串粘贴为主，等宽字体便于核对 */
.twofa__input {
  :deep(.el-input__inner) {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    letter-spacing: 0.06em;
  }
}

.twofa__actions {
  display: flex;
  justify-content: space-between;
  padding: 2px 0 0;

  .twofa__link:first-child {
    color: var(--ax-ink-2);
  }
}

.twofa__link {
  padding: 2px 0;
  font-size: 12.5px;
  color: var(--ax-ink-3);
  cursor: pointer;
  background: none;
  border: none;
  transition: color 0.2s ease;

  &:hover {
    color: var(--ax-accent);
  }
}
</style>
