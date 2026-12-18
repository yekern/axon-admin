<script setup lang="ts">
// 登录页外壳：设计令牌(style/login.css) + 舞台编排。
// 结构：LoginBackground(轴突信号网 Canvas) / LoginToolbar(右上工具条) /
//       main.login-stage → LoginBrandPanel + LoginFormPanel / 页脚。
// 视觉规范见 docs/design/login-visual-design.md；功能拆分与契约见
// docs/architecture/admin-totp-2fa-design.md §8、docs/architecture/login-captcha-design.md §6。
import "@/style/login.css";
import { ref } from "vue";
import { useEventListener } from "@vueuse/core";
import { brandState, loadBrand } from "@/config/brand";
import { useLayout } from "@/layout/hooks/useLayout";
import LoginBackground from "./components/LoginBackground.vue";
import LoginBrandPanel from "./components/LoginBrandPanel.vue";
import LoginFormPanel from "./components/LoginFormPanel.vue";
import LoginToolbar from "./components/LoginToolbar.vue";

defineOptions({ name: "Login" });

// 主题/布局偏好存储初始化(子组件 setup 依赖,父组件先行)
const { initStorage } = useLayout();
initStorage();

// 后台品牌配置(brand.*):覆盖站点名/副标题/页脚/logo;失败静默保持内置默认
loadBrand();

// 指针位置交给背景层：Canvas 的「鼠标是扰动源」沿用同一份坐标
const pageRef = ref<HTMLElement>();

useEventListener(window, "pointermove", (event: PointerEvent) => {
  pageRef.value?.style.setProperty("--px", `${event.clientX}px`);
  pageRef.value?.style.setProperty("--py", `${event.clientY}px`);
});
</script>

<template>
  <div ref="pageRef" class="login-page">
    <LoginBackground />
    <LoginToolbar />

    <main class="login-stage">
      <LoginBrandPanel />
      <LoginFormPanel />
    </main>

    <footer class="login-foot">{{ brandState.footer }}</footer>
  </div>
</template>

<style scoped lang="scss">
/* 开放舞台：左叙事 / 右卡片，不套盒子——背景网络直接铺到页面上。
   亮色=「浅纸石墨电路」，深色=「暗场青蓝信号」。 */
.login-page {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  font-family: var(--el-font-family);
  color: var(--ax-ink);

  /* 浏览器原生表面也跟着走：选区、光标 */
  caret-color: var(--ax-accent);
  background:
    radial-gradient(58% 46% at 80% 6%, var(--ax-energy) 0%, transparent 62%),
    radial-gradient(50% 42% at 8% 98%, var(--ax-energy-2) 0%, transparent 60%),
    linear-gradient(
      158deg,
      var(--ax-bg-0) 0%,
      var(--ax-bg-1) 48%,
      var(--ax-bg-2) 100%
    );
}

.login-page ::selection {
  background: var(--ax-accent-soft);
}

.login-stage {
  position: relative;
  z-index: 2;
  display: grid;
  flex: 1;
  grid-template-columns: minmax(0, 1fr) 23.5rem;
  gap: clamp(2.5rem, 6vw, 5rem);
  align-items: center;
  width: 100%;
  max-width: 1180px;
  padding: clamp(4.5rem, 11vh, 7rem) clamp(1.25rem, 4vw, 2.5rem)
    clamp(1.5rem, 5vh, 3rem);
  margin: 0 auto;
}

.login-foot {
  position: relative;
  z-index: 2;
  padding: 0 1.25rem 1.35rem;
  font-size: 11.5px;
  line-height: 1.6;
  color: var(--ax-ink-3);
  text-align: center;
  white-space: pre-line;
  animation: ax-fade 0.8s ease 0.55s both;
}

/* 窄屏：单列居中，叙事收窄（细则见 LoginBrandPanel） */
@media (width <= 1080px) {
  .login-stage {
    grid-template-columns: minmax(0, 1fr);
    gap: clamp(1.75rem, 4vh, 2.5rem);
    justify-items: center;
    padding-top: clamp(4.75rem, 10vh, 6rem);
    text-align: center;
  }
}

@media (width <= 640px) {
  .login-stage {
    padding-top: 4.5rem;
  }
}
</style>
