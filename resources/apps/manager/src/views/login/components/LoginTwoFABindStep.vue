<script setup lang="ts">
// 强制绑定二次认证(security.require_2fa):扫码 → 动态码激活 → 一次性恢复码确认。
// 会话在激活成功后由后端签发;前端展示恢复码并等用户确认后再进入控制台。
// 契约：docs/architecture/admin-totp-2fa-design.md §4/§8、docs/specs/configuration.md。
import { nextTick, ref, watch } from "vue";
import QRCode from "qrcode";
import { message } from "@/utils/message";
import { useLoginCopy } from "../composables/useLoginCopy";
import { useLoginFlowInject } from "../composables/useLoginFlow";
import type { InputOtpInstance } from "element-plus";

defineOptions({ name: "LoginTwoFABindStep" });

const { loginPageConfig } = useLoginCopy();
const {
  ruleForm,
  twoFABindSetup,
  twoFABindCodes,
  twoFABindLoading,
  onLogin2FABind,
  exit2FABind
} = useLoginFlowInject();

const qrCode = ref("");
const otpRef = ref<InputOtpInstance>();

watch(
  twoFABindSetup,
  async setup => {
    qrCode.value = setup?.otpauth_url
      ? await QRCode.toDataURL(setup.otpauth_url, {
          width: 180,
          margin: 1
        })
      : "";
    if (setup) nextTick(() => otpRef.value?.focus());
  },
  { immediate: true }
);

async function copyRecoveryCodes() {
  try {
    await navigator.clipboard.writeText(twoFABindCodes.value.join("\n"));
    message(loginPageConfig.value.form.twofaBindCopied, { type: "success" });
  } catch {
    message(loginPageConfig.value.form.twofaBindCopyFail, {
      type: "warning"
    });
  }
}
</script>

<template>
  <div class="twofa-bind">
    <template v-if="twoFABindCodes.length">
      <el-alert
        type="warning"
        :closable="false"
        show-icon
        :title="loginPageConfig.form.twofaBindCodesTip"
      />
      <ul class="twofa-bind__codes">
        <li v-for="code in twoFABindCodes" :key="code">{{ code }}</li>
      </ul>
      <el-button size="small" @click="copyRecoveryCodes">
        {{ loginPageConfig.form.twofaBindCopy }}
      </el-button>
    </template>

    <template v-else>
      <p class="twofa-bind__tip">
        {{ loginPageConfig.form.twofaBindTip }}
      </p>

      <div v-if="twoFABindSetup" class="twofa-bind__scan">
        <img
          class="twofa-bind__qr"
          :src="qrCode"
          :alt="loginPageConfig.form.twofaBindScanTip"
        />
        <p class="twofa-bind__secret">
          {{ loginPageConfig.form.twofaBindScanTip }}
          <code>{{ twoFABindSetup.secret }}</code>
        </p>
      </div>
      <div v-else-if="twoFABindLoading" class="twofa-bind__qr is-loading" />

      <el-form-item prop="twoFACode" class="twofa-bind__field">
        <el-input-otp
          ref="otpRef"
          v-model="ruleForm.twoFACode"
          :length="6"
          size="large"
          class="twofa-bind__otp"
          :aria-label="loginPageConfig.form.twofaBindCodePlaceholder"
          @finish="onLogin2FABind"
        />
      </el-form-item>

      <el-form-item class="twofa-bind__remember">
        <el-checkbox v-model="ruleForm.rememberDevice">
          {{ loginPageConfig.form.rememberDevice }}
        </el-checkbox>
      </el-form-item>

      <div class="twofa-bind__actions">
        <button type="button" class="twofa-bind__link" @click="exit2FABind">
          {{ loginPageConfig.form.twofaBindBack }}
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped lang="scss">
.twofa-bind {
  display: flex;
  flex-direction: column;
}

.twofa-bind__tip {
  margin: 0 0 1rem;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--ax-ink-2);
}

.twofa-bind__scan {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
  align-items: center;
  margin-bottom: 1rem;
}

.twofa-bind__qr {
  width: 150px;
  height: 150px;
  padding: 6px;
  background: #fff;
  border: 1px solid var(--ax-card-line);
  border-radius: 10px;

  &.is-loading {
    background: var(--ax-field);
    animation: ax-pulse 1.2s ease-in-out infinite;
  }
}

.twofa-bind__secret {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--ax-ink-3);
  text-align: center;

  code {
    display: inline-block;
    margin-top: 2px;
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    color: var(--ax-ink);
    word-break: break-all;
  }
}

.twofa-bind__field {
  margin-bottom: 0.75rem;

  :deep(.el-form-item__content) {
    justify-content: center;
  }
}

.twofa-bind__otp {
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

.twofa-bind__remember {
  margin: 0 0 0.4rem;
}

.twofa-bind__actions {
  display: flex;
  justify-content: flex-start;
  padding: 2px 0 0;
}

.twofa-bind__link {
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

.twofa-bind__codes {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.4rem 1rem;
  padding: 0.9rem 1rem;
  margin: 0.9rem 0;
  list-style: none;
  background: var(--ax-field);
  border: 1px solid var(--ax-field-line);
  border-radius: 8px;

  li {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12.5px;
    color: var(--ax-ink);
    letter-spacing: 0.04em;
  }
}

@keyframes ax-pulse {
  50% {
    opacity: 0.55;
  }
}
</style>
