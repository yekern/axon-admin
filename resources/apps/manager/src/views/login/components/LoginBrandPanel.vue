<script setup lang="ts">
// 登录页左侧叙事区（参考 fubao-life 的开放叙事：标识 → 主张 → 说明 → 能力清单）。
// 站点名/副标题/logo 来自后台 brand.* 配置(brandState,index.vue 触发加载)。
// 主张与说明的断点写在各语文案里（\n + white-space: pre-line），窄屏仍可自动折行；
// 能力清单用结点标记而非序号（序号只出现在 2FA 步骤轨这种真实次序上）。
import { brandState, DEFAULT_LOGO_URL } from "@/config/brand";
import { useLoginCopy } from "../composables/useLoginCopy";

defineOptions({ name: "LoginBrandPanel" });

const { loginPageConfig } = useLoginCopy();
</script>

<template>
  <section class="brand-zone">
    <div class="brand-head">
      <img
        class="brand-logo"
        :src="brandState.logo_url || DEFAULT_LOGO_URL"
        :alt="`${brandState.name} logo`"
      />
      <span class="brand-name">{{ brandState.name }}</span>
      <span class="brand-tag">{{ loginPageConfig.brand.tag }}</span>
    </div>

    <h1 class="brand-hero">{{ loginPageConfig.brand.hero }}</h1>
    <p class="brand-lead">{{ loginPageConfig.brand.desc }}</p>

    <ul class="brand-caps">
      <li
        v-for="cap in loginPageConfig.brand.features"
        :key="cap.text"
        class="cap-item"
      >
        <span class="cap-node" aria-hidden="true" />
        {{ cap.text }}
      </li>
    </ul>
  </section>
</template>

<style scoped lang="scss">
.brand-zone {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  max-width: 30rem;
}

.brand-head {
  display: flex;
  gap: 11px;
  align-items: center;
  margin-bottom: clamp(1.5rem, 3.6vh, 2.25rem);
  animation: ax-rise 0.6s cubic-bezier(0.2, 0.7, 0.2, 1) 0.05s both;
}

.brand-logo {
  width: 40px;
  height: 40px;
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--ax-shadow-xs);
}

.brand-name {
  font-size: 17px;
  font-weight: 600;
  letter-spacing: 0.01em;
}

/* 「控制台」标签：说明这块界面是什么，而不是装饰胶囊 */
.brand-tag {
  padding: 2px 9px;
  font-size: 11px;
  line-height: 1.5;
  color: var(--ax-ink-3);
  border: 1px solid var(--ax-line);
  border-radius: var(--axon-radius-full, 999px);
}

.brand-hero {
  max-width: 24rem;
  margin: 0;
  font-size: clamp(1.7rem, 2.7vw, 2.45rem);
  font-weight: 600;
  line-height: 1.26;
  letter-spacing: -0.02em;
  white-space: pre-line;
  animation: ax-rise 0.62s cubic-bezier(0.2, 0.7, 0.2, 1) 0.12s both;
}

.brand-lead {
  max-width: 27rem;
  margin: 1.05rem 0 0;
  font-size: 13.5px;
  line-height: 1.85;
  color: var(--ax-ink-2);
  white-space: pre-line;
  animation: ax-rise 0.62s cubic-bezier(0.2, 0.7, 0.2, 1) 0.19s both;
}

/* 能力清单：结点标记与背景网络的信号点同源 */
.brand-caps {
  width: 100%;
  max-width: 24rem;
  padding: 0;
  margin: clamp(1.5rem, 3.6vh, 2.25rem) 0 0;
  list-style: none;
  border-bottom: 1px solid var(--ax-line-2);
  animation: ax-rise 0.62s cubic-bezier(0.2, 0.7, 0.2, 1) 0.26s both;
}

.cap-item {
  display: flex;
  gap: 10px;
  align-items: center;
  padding: 10px 0;
  font-size: 13px;
  color: var(--ax-ink-2);
  border-top: 1px solid var(--ax-line-2);
}

.cap-node {
  position: relative;
  flex: none;
  width: 9px;
  height: 9px;
  border: 1px solid var(--ax-accent-line);
  border-radius: 50%;

  &::after {
    position: absolute;
    inset: 3px;
    content: "";
    background: var(--ax-accent);
    border-radius: 50%;
  }
}

/* 窄屏：叙述收起，只留标识与主张（单列时文案与背景网络抢位置） */
@media (width <= 1080px) {
  .brand-zone {
    align-items: center;
    max-width: 26rem;
  }

  .brand-hero {
    max-width: 22rem;
    font-size: clamp(1.45rem, 4.4vw, 1.9rem);
    text-align: center;
  }

  .brand-lead,
  .brand-caps {
    display: none;
  }
}
</style>
