<script setup lang="ts">
// 登录页登录卡片（信号终端）：密码步 → 两步验证步骤编排、渐进式图形验证码行、
// 提交按钮，以及卡片自身的状态反馈（边框流光 / 指针柔光 / 提交高光 / 失败震动）。
// 视觉取向：扁平 + 玻璃（半透卡面 + 背景模糊 + 1px 描边 + 单一柔和投影），
// 不做拟态那套内嵌高光/双层阴影。
// 登录流程状态在此创建并注入(provideLoginFlow)，2FA 步骤组件 inject 复用同一份。
// 契约：docs/architecture/login-captcha-design.md §3/§6、docs/architecture/admin-totp-2fa-design.md §4/§8。
import { computed, ref, watch } from "vue";
import { useEventListener } from "@vueuse/core";
import type { FormInstance } from "element-plus";
import Check from "~icons/ep/check";
import Lock from "~icons/ri/lock-fill";
import Shield from "~icons/ri/shield-check-line";
import User from "~icons/ri/user-3-fill";
import { useRenderIcon } from "@/components/ReIcon/src/hooks";
import { brandState } from "@/config/brand";
import { loginRules } from "../utils/rule";
import { useLoginCopy } from "../composables/useLoginCopy";
import { provideLoginFlow } from "../composables/useLoginFlow";
import LoginTwoFAStep from "./LoginTwoFAStep.vue";
import LoginTwoFABindStep from "./LoginTwoFABindStep.vue";

defineOptions({ name: "LoginFormPanel" });

const { loginPageConfig } = useLoginCopy();
const {
  loading,
  disabled,
  ruleForm,
  loginStage,
  captchaRequired,
  captchaImage,
  captchaLoading,
  failCount,
  twoFABindCodes,
  onLogin,
  refreshCaptcha
} = provideLoginFlow();

/** 第二条步骤轨文案:验证已有 2FA / 强制绑定 2FA */
const secondStepLabel = computed(() =>
  loginStage.value === "twofa-bind"
    ? loginPageConfig.value.form.twofaBindKicker
    : loginPageConfig.value.form.twofaKicker
);

/** 主按钮文案随步骤与绑定子阶段变化(恢复码阶段 = 进入控制台) */
const submitLabel = computed(() => {
  if (loading.value) return loginPageConfig.value.form.loginBtnLoading;
  if (loginStage.value === "twofa") {
    return loginPageConfig.value.form.twofaSubmit;
  }
  if (loginStage.value === "twofa-bind") {
    return twoFABindCodes.value.length
      ? loginPageConfig.value.form.twofaBindContinue
      : loginPageConfig.value.form.twofaBindSubmit;
  }
  return loginPageConfig.value.form.loginBtn;
});

const ruleFormRef = ref<FormInstance>();

function fillDemoAccount() {
  ruleForm.username = brandState.demo_username || "";
  ruleForm.password = brandState.demo_password || "";
  ruleFormRef.value?.clearValidate(["username", "password"]);
}

// ===== 失败反馈：整卡轻震 + 流光转红，620ms 后复位（重试一次即重放） =====
const shaking = ref(false);
let shakeTimer: ReturnType<typeof setTimeout> | null = null;

watch(failCount, () => {
  shaking.value = true;
  if (shakeTimer) clearTimeout(shakeTimer);
  shakeTimer = setTimeout(() => {
    shaking.value = false;
    shakeTimer = null;
  }, 620);
});

// ===== 指针柔光：指针位置写进 CSS 变量（每帧至多一次，不做布局） =====
const cardRef = ref<HTMLElement>();
let pointerFrame = 0;

function onPointerMove(event: PointerEvent) {
  if (pointerFrame) return;
  const { clientX, clientY } = event;
  pointerFrame = requestAnimationFrame(() => {
    pointerFrame = 0;
    const card = cardRef.value;
    if (!card) return;
    const rect = card.getBoundingClientRect();
    card.style.setProperty("--mx", `${clientX - rect.left}px`);
    card.style.setProperty("--my", `${clientY - rect.top}px`);
  });
}

// Enter 快捷提交(1s 冷却防抖,与主按钮同一提交路径)。
// 不用 @pureadmin/utils 的 debounce:其类型签名吞掉了回调参数
// (返回 () => void),无法携带 FormInstance 类型。
let enterCooldown: ReturnType<typeof setTimeout> | null = null;

useEventListener(document, "keydown", ({ code }) => {
  if (
    ["Enter", "NumpadEnter"].includes(code) &&
    !disabled.value &&
    !loading.value &&
    !enterCooldown
  ) {
    enterCooldown = setTimeout(() => (enterCooldown = null), 1000);
    onLogin(ruleFormRef.value);
  }
});

useEventListener(window, "pointermove", onPointerMove, { passive: true });
</script>

<template>
  <section
    ref="cardRef"
    class="ax-card"
    :class="{ 'is-busy': loading, 'is-error': shaking }"
    aria-labelledby="login-card-title"
  >
    <!-- 边框流光：一段冷光沿卡片边框巡航。玻璃卡用 SVG 描边实现——
         不透明中心遮罩那套会露出内衬；rx 需与 --ax-radius 同步 -->
    <svg class="ax-card__rim" aria-hidden="true" focusable="false">
      <defs>
        <linearGradient id="ax-rim-grad" x1="0" y1="0" x2="1" y2="1">
          <stop class="ax-rim__a" offset="0%" />
          <stop class="ax-rim__b" offset="55%" />
          <stop class="ax-rim__c" offset="100%" />
        </linearGradient>
      </defs>
      <rect
        class="ax-card__rim-halo"
        x="0"
        y="0"
        width="100%"
        height="100%"
        rx="17.25"
        pathLength="100"
        stroke-dasharray="20 80"
      />
      <rect
        class="ax-card__rim-line"
        x="0"
        y="0"
        width="100%"
        height="100%"
        rx="17.25"
        pathLength="100"
        stroke-dasharray="20 80"
      />
    </svg>

    <header class="ax-card__head">
      <h2 id="login-card-title">{{ loginPageConfig.form.title }}</h2>
      <p>{{ brandState.login_subtitle }}</p>
    </header>

    <!-- 步骤轨：两步是真实次序，序号只在这里出现 -->
    <ol v-if="loginStage !== 'password'" class="steps">
      <li class="is-done">
        <span class="steps__dot">
          <Check class="steps__check" />
        </span>
        {{ loginPageConfig.form.stepCredentials }}
      </li>
      <li class="is-active">
        <span class="steps__dot">2</span>
        {{ secondStepLabel }}
      </li>
    </ol>

    <el-form
      ref="ruleFormRef"
      class="ax-card__body"
      :model="ruleForm"
      :rules="loginRules"
    >
      <Transition name="ax-step" mode="out-in">
        <div v-if="loginStage === 'password'" key="password" class="fields">
          <div
            v-if="
              brandState.demo_enabled &&
              brandState.demo_username &&
              brandState.demo_password
            "
            class="demo-box"
          >
            <div class="demo-box__head">
              <span class="demo-box__badge">{{
                loginPageConfig.form.demoTitle
              }}</span>
              <button
                type="button"
                class="demo-box__fill"
                @click="fillDemoAccount"
              >
                {{ loginPageConfig.form.demoFill }}
              </button>
            </div>
            <dl class="demo-box__rows">
              <div>
                <dt>{{ loginPageConfig.form.demoUsername }}</dt>
                <dd>{{ brandState.demo_username }}</dd>
              </div>
              <div>
                <dt>{{ loginPageConfig.form.demoPassword }}</dt>
                <dd>{{ brandState.demo_password }}</dd>
              </div>
            </dl>
          </div>

          <el-form-item
            prop="username"
            :rules="[
              {
                required: true,
                message: loginPageConfig.form.usernameRuleMessage,
                trigger: 'blur'
              }
            ]"
          >
            <el-input
              v-model="ruleForm.username"
              :placeholder="loginPageConfig.form.usernamePlaceholder"
              size="large"
              autocomplete="username"
              :prefix-icon="useRenderIcon(User)"
              class="ax-field"
            />
          </el-form-item>

          <el-form-item prop="password">
            <el-input
              v-model="ruleForm.password"
              type="password"
              show-password
              size="large"
              autocomplete="current-password"
              :placeholder="loginPageConfig.form.passwordPlaceholder"
              :prefix-icon="useRenderIcon(Lock)"
              class="ax-field"
            />
          </el-form-item>

          <!-- 渐进式图形验证码行：输入框 + 可点击换图（票根式） -->
          <div v-if="captchaRequired" class="captcha-row">
            <el-form-item
              prop="captchaCode"
              class="captcha-field"
              :rules="[
                {
                  required: true,
                  message: loginPageConfig.form.captchaRequiredMsg,
                  trigger: 'blur'
                }
              ]"
            >
              <el-input
                v-model="ruleForm.captchaCode"
                :placeholder="loginPageConfig.form.captchaPlaceholder"
                size="large"
                maxlength="4"
                autocomplete="off"
                class="ax-field captcha-input"
              />
            </el-form-item>
            <button
              type="button"
              class="captcha-img"
              :class="{ 'is-loading': captchaLoading }"
              :title="loginPageConfig.form.captchaRefreshTip"
              :disabled="captchaLoading"
              @click="refreshCaptcha"
            >
              <img
                v-if="captchaImage"
                :src="captchaImage"
                :alt="loginPageConfig.form.captchaPlaceholder"
              />
              <span v-else class="captcha-img__skeleton" />
            </button>
          </div>

          <el-form-item class="remember-row">
            <el-checkbox v-model="ruleForm.rememberDevice">
              {{ loginPageConfig.form.rememberDevice }}
            </el-checkbox>
          </el-form-item>
        </div>

        <!-- 两步验证步骤(2FA/TOTP)：动态码六格 / 恢复码 -->
        <LoginTwoFAStep v-else-if="loginStage === 'twofa'" key="twofa" />
        <!-- 强制开启二次认证但未绑定:扫码 → 动态码 → 恢复码确认 -->
        <LoginTwoFABindStep v-else key="twofa-bind" />
      </Transition>

      <el-button
        class="ax-cta"
        size="large"
        :loading="loading"
        :disabled="disabled"
        @click="onLogin(ruleFormRef)"
      >
        {{ submitLabel }}
      </el-button>
    </el-form>

    <!-- 卡底说明：登录行为入审计日志（给卡片下缘一个承重元素） -->
    <p class="ax-card__note">
      <Shield class="ax-card__note-icon" />
      <span>{{ loginPageConfig.form.note }}</span>
    </p>
  </section>
</template>

<style scoped lang="scss">
/* ── 卡面：玻璃薄片（半透 + 背景模糊 + 1px 描边 + 单一柔和投影） ── */
.ax-card {
  position: relative;
  width: 100%;
  max-width: 23.5rem;
  padding: 2rem 1.85rem 1.5rem;
  background: var(--ax-card);
  border: 1px solid var(--ax-card-line);
  border-radius: var(--ax-radius);
  box-shadow:
    var(--ax-shadow-card),
    0 26px 56px -38px var(--ax-card-ambient);
  backdrop-filter: blur(20px) saturate(140%);
  animation: ax-rise 0.7s cubic-bezier(0.2, 0.7, 0.2, 1) 0.2s both;
}

.ax-card.is-error {
  animation: ax-shake 0.62s cubic-bezier(0.36, 0.07, 0.19, 0.97) both;
}

/* 聚焦是「在用」，提交中是「在跑」：加一圈信号描边 + 投影加深 */
.ax-card:hover,
.ax-card:focus-within {
  box-shadow:
    var(--ax-shadow-card),
    0 0 0 1px var(--ax-accent-line),
    0 26px 56px -38px var(--ax-card-ambient);
}

/* ── 边框流光：一段光沿边框巡航（pathLength=100，位移取整周期） ── */
.ax-card__rim {
  position: absolute;

  /* svg 是替换元素：auto 宽高会退回默认 300×150，必须显式给宽高。
     0.75px 内缩 → 1.5px 描边正好压在卡片边框上 */
  top: 0.75px;
  left: 0.75px;
  width: calc(100% - 1.5px);
  height: calc(100% - 1.5px);
  overflow: visible;
  pointer-events: none;
}

.ax-card__rim-line,
.ax-card__rim-halo {
  fill: none;
  stroke: url("#ax-rim-grad");
  stroke-linecap: round;
  animation: ax-conduct 9s linear infinite;
}

.ax-card__rim-line {
  opacity: 0.95;
  stroke-width: 1.5;
}

.ax-card__rim-halo {
  opacity: 0.2;
  stroke-width: 4.5;
}

.ax-rim__a {
  stop-color: var(--membrane, var(--ax-accent));
}

.ax-rim__b {
  stop-color: color-mix(in srgb, #5ac8ff 70%, var(--ax-accent));
}

.ax-rim__c {
  stop-color: color-mix(
    in srgb,
    var(--membrane, var(--ax-accent)) 40%,
    transparent
  );
}

.ax-card:focus-within .ax-card__rim-line,
.ax-card:focus-within .ax-card__rim-halo {
  animation-duration: 5.5s;
}

.ax-card.is-busy .ax-card__rim-line,
.ax-card.is-busy .ax-card__rim-halo {
  animation-duration: 2.2s;
}

/* 失败：流光转危险色并慢下来 */
.ax-card.is-error .ax-card__rim {
  --membrane: var(--ax-danger);
}

.ax-card.is-error .ax-card__rim-line,
.ax-card.is-error .ax-card__rim-halo {
  animation-duration: 3.2s;
}

/* ── 指针柔光：卡面上跟着指针的一小片冷光（悬停设备才有） ── */
.ax-card::after {
  position: absolute;
  inset: 0;
  pointer-events: none;
  content: "";
  background: radial-gradient(
    260px circle at var(--mx, 50%) var(--my, 0%),
    var(--ax-accent-soft),
    transparent 72%
  );
  border-radius: inherit;
  opacity: 0;
  transition: opacity 0.4s ease;
}

.ax-card:hover::after,
.ax-card:focus-within::after {
  opacity: 1;
}

/* ── 演示账号提示（仅 demo_enabled 时由后端下发） ─────── */
.demo-box {
  padding: 10px 12px;
  margin-bottom: 1rem;
  font-size: 12px;
  color: var(--ax-ink-2);
  background: var(--ax-accent-soft);
  border: 1px dashed var(--ax-accent-line);
  border-radius: calc(var(--ax-radius) * 0.65);
}

.demo-box__head {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}

.demo-box__badge {
  font-size: 12px;
  font-weight: 600;
  color: var(--ax-accent-ink);
}

.demo-box__fill {
  padding: 2px 8px;
  font-size: 11.5px;
  color: var(--ax-accent-ink);
  cursor: pointer;
  background: transparent;
  border: 1px solid var(--ax-accent-line);
  border-radius: 999px;
}

.demo-box__fill:hover {
  color: #fff;
  background: var(--ax-accent);
  border-color: transparent;
}

.demo-box__rows {
  display: grid;
  gap: 4px;
  margin: 0;
}

.demo-box__rows > div {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
}

.demo-box__rows dt {
  color: var(--ax-ink-3);
}

.demo-box__rows dd {
  margin: 0;
  font-weight: 600;
  color: var(--ax-ink);
  word-break: break-all;
}

/* ── 标题 ────────────────────────────────────────────── */
.ax-card__head {
  margin-bottom: 1.5rem;

  h2 {
    margin: 0 0 0.4rem;
    font-size: 1.35rem;
    font-weight: 650;
    color: var(--ax-ink);
    letter-spacing: -0.01em;
  }

  p {
    margin: 0;
    font-size: 12.5px;
    line-height: 1.7;
    color: var(--ax-ink-2);
  }
}

/* ── 步骤轨（2FA） ───────────────────────────────────── */
.steps {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 0;
  margin: 0 0 1.3rem;
  font-size: 12px;
  color: var(--ax-ink-3);
  list-style: none;

  li {
    display: flex;
    gap: 6px;
    align-items: center;
  }

  li + li::before {
    width: 18px;
    height: 1px;
    margin-right: 2px;
    content: "";
    background: var(--ax-line);
  }
}

.steps__dot {
  display: grid;
  place-items: center;
  width: 19px;
  height: 19px;
  font-size: 11px;
  font-weight: 600;
  border: 1px solid var(--ax-line);
  border-radius: 50%;
}

.steps__check {
  width: 11px;
  height: 11px;
}

.steps .is-done .steps__dot {
  color: var(--ax-accent);
  background: var(--ax-accent-soft);
  border-color: transparent;
}

.steps .is-active {
  font-weight: 600;
  color: var(--ax-ink);
}

.steps .is-active .steps__dot {
  color: var(--ax-accent-ink);
  background: var(--ax-accent);
  border-color: transparent;
  animation: ax-ring 2.6s ease-out infinite;
}

/* ── 表单与控件：扁平（1px 描边 + 聚焦柔环），无内嵌高光 ── */
.ax-card__body {
  position: relative;
  width: 100%;
}

.fields :deep(.el-form-item) {
  margin-bottom: 1rem;
}

.ax-field {
  width: 100%;

  :deep(.el-input__wrapper) {
    padding: 3px 13px;
    background: var(--ax-field);
    border-radius: var(--axon-radius-md, 12px);
    box-shadow: 0 0 0 1px var(--ax-field-line) inset;
    transition:
      box-shadow 0.22s ease,
      background 0.22s ease;

    &:hover {
      box-shadow: 0 0 0 1px var(--ax-accent-line) inset;
    }

    &.is-focus {
      /* 组件库暗色变量规则可能后注入，聚焦反馈必须稳定生效 */
      background: color-mix(
        in srgb,
        var(--ax-accent) 5%,
        transparent
      ) !important;
      box-shadow:
        0 0 0 1px var(--ax-accent) inset,
        0 0 0 3px var(--ax-accent-soft) !important;
    }
  }

  :deep(.el-input__inner) {
    height: 40px;
    font-size: 14.5px;
    color: var(--ax-ink);
  }

  :deep(.el-input__inner::placeholder) {
    color: var(--ax-ink-3);
  }

  :deep(.el-input__prefix) {
    color: var(--ax-ink-3);
    transition: color 0.22s ease;
  }

  :deep(.el-input__wrapper.is-focus .el-input__prefix) {
    color: var(--ax-accent);
  }

  :deep(.el-input__suffix .el-icon) {
    color: var(--ax-ink-3);

    &:hover {
      color: var(--ax-accent);
    }
  }
}

/* ── 图形验证码行 ────────────────────────────────────── */
.captcha-row {
  display: flex;
  gap: 10px;
  align-items: flex-start;

  .captcha-field {
    flex: 1;
    min-width: 0;
    margin-bottom: 0;

    :deep(.el-form-item__error) {
      position: static;
      margin-top: 4px;
    }
  }
}

.captcha-input :deep(.el-input__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  letter-spacing: 0.28em;
}

/* 验证码图：与输入框并排的一张「票根」 */
.captcha-img {
  display: grid;
  flex: none;
  place-items: center;
  width: 122px;
  height: 46px;
  padding: 0;
  overflow: hidden;
  cursor: pointer;
  background: var(--ax-card);
  border: 1px solid var(--ax-field-line);
  border-radius: var(--axon-radius-md, 12px);
  transition:
    border-color 0.2s ease,
    transform 0.18s ease;

  &:hover {
    border-color: var(--ax-accent-line);
  }

  &:active {
    transform: translateY(1px);
  }

  &:disabled {
    cursor: wait;
  }

  img {
    display: block;
    width: 120px;
    height: 40px;
    transition: opacity 0.2s ease;
  }

  &.is-loading img {
    opacity: 0.4;
  }
}

/* 取图期间：呼吸的占位，说明「正在换一张」 */
.captcha-img__skeleton {
  width: 100%;
  height: 100%;
  background: var(--ax-well);
  animation: ax-breathe 1.4s ease-in-out infinite;
}

/* ── 主按钮：扁平实色；提交时一道高光掠过（特效服务于事件） ── */
.ax-cta {
  position: relative;
  width: 100%;
  height: 46px;
  margin-top: 6px;
  overflow: hidden;
  font-size: 15px;
  font-weight: 650;
  color: var(--ax-accent-ink);
  letter-spacing: normal;
  background: var(--ax-cta);
  border: none;
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: 0 12px 24px -16px
    color-mix(in srgb, var(--ax-cta) 70%, transparent);
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease,
    background 0.18s ease;

  &::after {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    width: 38%;
    pointer-events: none;
    content: "";
    background: linear-gradient(
      90deg,
      transparent,
      rgb(255 255 255 / 26%),
      transparent
    );
    transform: translateX(-140%) skewX(-18deg);
  }

  &:hover:not(.is-disabled)::after {
    animation: ax-sheen 0.85s cubic-bezier(0.3, 0.6, 0.2, 1);
  }

  &:hover:not(.is-disabled) {
    background: var(--ax-cta-hover);
    box-shadow: 0 16px 30px -16px
      color-mix(in srgb, var(--ax-cta) 75%, transparent);
    transform: translateY(-1px);
  }

  &:active:not(.is-disabled) {
    transform: translateY(0);
  }

  &.is-disabled {
    opacity: 0.55;
  }
}

/* 记住此设备：紧贴验证码行，不占一整行高度 */
.remember-row {
  margin-top: -0.25rem;
}

/* 中文界面保留「登 录」式双字字距设计(locale store 同步 <html lang>) */
html[lang^="zh"] .ax-cta {
  text-indent: 0.5em;
  letter-spacing: 0.5em;
}

/* ── 卡底说明 ────────────────────────────────────────── */
.ax-card__note {
  display: flex;
  gap: 7px;
  align-items: flex-start;
  padding-top: 0.9rem;
  margin: 1.35rem 0 0;
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--ax-ink-3);
  border-top: 1px solid var(--ax-line-2);
}

.ax-card__note-icon {
  flex: none;
  width: 13px;
  height: 13px;
  margin-top: 1px;
  color: var(--ax-accent);
  opacity: 0.75;
}

@media (width <= 640px) {
  .ax-card {
    padding: 1.75rem 1.4rem 1.35rem;
  }
}
</style>
