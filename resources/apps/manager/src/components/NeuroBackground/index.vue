<template>
  <canvas ref="neuroCanvas" class="neuro-background" aria-hidden="true" />
</template>

<script setup lang="ts">
/**
 * 整站背景:分叉轴突纤维网(后台常驻的「安静版」)
 *
 * 与登录页引擎(views/login/index.vue 内联)同源裁剪,差异:
 * - 无星尘连接场/扫描光带/碎屑火花(工作界面保持安静,文字可读)
 * - 无鼠标交互;自发放电低频(3~7.5s);信号流光粒子少量带拖尾
 * - 30fps 降频绘制 + 页面隐藏即停(后台整站常驻,控制功耗)
 * - 双主题色板跟随 html.dark(亮=浅纸石墨电路 / 暗=暗室琥珀信号)
 * 复制的核心(growFiber 分叉/双描边辉光/流光拖尾/防御)改动时两处同步。
 */
import { onBeforeUnmount, onMounted, ref } from "vue";

interface Palette {
  fiber: string; // 主线
  fiberGlow: string; // 宽描边辉光
  amber: string; // 能量色实色
  amberSoft: string; // rgba 前缀
  whiteSoft: string; // rgba 前缀
  whiteCore: string; // rgba 前缀
}

const PALETTES: Record<"dark" | "light", Palette> = {
  dark: {
    fiber: "rgba(255,255,255,0.045)",
    fiberGlow: "rgba(255,178,36,0.018)",
    amber: "#FFB224",
    amberSoft: "rgba(255,178,36,",
    whiteSoft: "rgba(232,237,243,",
    whiteCore: "rgba(232,237,243,"
  },
  light: {
    fiber: "rgba(23,32,45,0.055)",
    fiberGlow: "rgba(207,133,0,0.024)",
    amber: "#b57a00",
    amberSoft: "rgba(207,133,0,",
    whiteSoft: "rgba(23,32,45,",
    whiteCore: "rgba(23,32,45,"
  }
};

interface Fiber {
  pts: Array<{ x: number; y: number }>;
  cum: number[];
  joints: number[];
}

interface Particle {
  f: number;
  dist: number;
  speed: number;
  amber: boolean;
  size: number;
  trail: Array<{ x: number; y: number }>;
}

const TRAIL_MAX = 6;
const TRAIL_GAP_MS = 33; // 30fps 降频

const neuroCanvas = ref<HTMLCanvasElement>();
const prefersReducedMotion =
  window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches ?? false;
let fibers: Fiber[] = [];
let particles: Particle[] = [];
let ctx: CanvasRenderingContext2D | null = null;
let rafId = 0;
let running = false;
let width = 0;
let height = 0;
let lastFrame = 0;
let lastPaint = 0;
let nextPulseAt = 0;
const energized = new Map<number, number>();
const pulses: Array<{ x: number; y: number; t: number }> = [];

const rand = (min: number, max: number) => min + Math.random() * (max - min);

function palette(): Palette {
  return document.documentElement.classList.contains("dark")
    ? PALETTES.dark
    : PALETTES.light;
}

/** 在画布边缘生成蜿蜒纤维(随机分叉;分支必在界内发起,杜绝空 pts) */
function growFiber(
  seed: { x: number; y: number },
  angle: number,
  length: number,
  branchOf = -1,
  ptAt = -1
): number {
  const pts: Array<{ x: number; y: number }> = [];
  let x = seed.x;
  let y = seed.y;
  let a = angle;
  const step = 26;
  let walked = 0;
  const idx = fibers.length;
  while (
    walked < length &&
    x > -60 &&
    x < width + 60 &&
    y > -60 &&
    y < height + 60
  ) {
    pts.push({ x, y });
    if (pts.length > 5 && Math.random() < 0.05 && fibers.length < 24) {
      growFiber(
        { x, y },
        a + rand(-1.1, 1.1),
        length * rand(0.35, 0.6),
        idx,
        pts.length
      );
    }
    a += rand(-0.5, 0.5);
    x += Math.cos(a) * step;
    y += Math.sin(a) * step;
    walked += step;
  }
  const cum: number[] = [0];
  for (let i = 1; i < pts.length; i++) {
    cum.push(
      cum[i - 1] + Math.hypot(pts[i].x - pts[i - 1].x, pts[i].y - pts[i - 1].y)
    );
  }
  const joints = [idx];
  fibers.push({ pts, cum, joints });
  if (branchOf >= 0 && ptAt >= 0) {
    fibers[idx].joints.push(branchOf);
    fibers[branchOf].joints.push(idx);
  }
  return idx;
}

function buildNetwork(w: number, h: number) {
  fibers = [];
  const seedCount = Math.max(5, Math.round(w / 300));
  for (let s = 0; s < seedCount; s++) {
    const fromLeft = s % 2 === 0;
    const seed = fromLeft
      ? { x: rand(-40, 60), y: rand(0, h) }
      : { x: rand(0, w), y: rand(h - 60, h + 40) };
    const angle = fromLeft
      ? rand(-0.5, 0.5)
      : rand(-Math.PI * 0.9, -Math.PI * 0.55);
    growFiber(seed, angle, Math.max(w, h) * rand(0.6, 1.05));
  }
  particles = [];
  const count = w < 1100 ? 6 : 9;
  for (let i = 0; i < count; i++) {
    const f = Math.floor(Math.random() * fibers.length);
    const total = fibers[f].cum[fibers[f].cum.length - 1];
    particles.push({
      f,
      dist: Math.random() * total,
      speed: rand(20, 46),
      amber: i % 3 !== 2,
      size: i % 3 === 0 ? 2.3 : 1.7,
      trail: []
    });
  }
  nextPulseAt = performance.now() + rand(900, 2200);
}

function fiberPoint(fiber: Fiber, dist: number): { x: number; y: number } {
  const pts = fiber.pts;
  const cum = fiber.cum;
  for (let i = 1; i < pts.length; i++) {
    if (cum[i] >= dist) {
      const segLen = cum[i] - cum[i - 1] || 1;
      const t = (dist - cum[i - 1]) / segLen;
      return {
        x: pts[i - 1].x + (pts[i].x - pts[i - 1].x) * t,
        y: pts[i - 1].y + (pts[i].y - pts[i - 1].y) * t
      };
    }
  }
  const last = pts[pts.length - 1];
  return { x: last.x, y: last.y };
}

function fiberLength(fiber: Fiber): number {
  return fiber.cum[fiber.cum.length - 1];
}

/** 随机取有效节点(空纤维防御) */
function randomFiberNode(): {
  fi: number;
  pi: number;
  x: number;
  y: number;
} | null {
  for (let attempt = 0; attempt < 10; attempt++) {
    const fi = Math.floor(Math.random() * fibers.length);
    const f = fibers[fi];
    if (!f || f.pts.length === 0) continue;
    const pi = Math.floor(Math.random() * f.pts.length);
    return { fi, pi, x: f.pts[pi].x, y: f.pts[pi].y };
  }
  return null;
}

function drawStatic() {
  if (!ctx) return;
  const pal = palette();
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  for (const fiber of fibers) {
    const pts = fiber.pts;
    if (pts.length < 2) continue;
    ctx.beginPath();
    ctx.moveTo(pts[0].x, pts[0].y);
    for (let i = 1; i < pts.length; i++) ctx.lineTo(pts[i].x, pts[i].y);
    ctx.strokeStyle = pal.fiberGlow;
    ctx.lineWidth = 5;
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(pts[0].x, pts[0].y);
    for (let i = 1; i < pts.length; i++) ctx.lineTo(pts[i].x, pts[i].y);
    ctx.strokeStyle = pal.fiber;
    ctx.lineWidth = 1;
    ctx.stroke();
  }
}

function stepParticle(p: Particle, dt: number) {
  if (!ctx) return;
  const pal = palette();
  const fiber = fibers[p.f];
  if (!fiber || fiber.pts.length === 0) return;
  const total = fiberLength(fiber);
  p.dist += p.speed * dt;
  if (p.dist >= total || p.dist <= 0) {
    const alt = fiber.joints.filter(f => f !== p.f);
    if (alt.length > 0 && Math.random() < 0.5) {
      p.f = alt[Math.floor(Math.random() * alt.length)];
      p.dist = Math.random() * fiberLength(fibers[p.f]);
      p.speed = rand(20, 46);
    } else {
      p.dist = Math.max(0, Math.min(total, p.dist * -0.02));
    }
  }
  const pos = fiberPoint(fiber, p.dist);
  // 流光拖尾(近几帧位置渐隐线)
  p.trail.push(pos);
  if (p.trail.length > TRAIL_MAX) p.trail.shift();
  if (p.trail.length > 1) {
    ctx.lineWidth = 1;
    const n = p.trail.length;
    for (let k = 1; k < n; k++) {
      const t0 = p.trail[k - 1];
      const t1 = p.trail[k];
      ctx.beginPath();
      ctx.moveTo(t0.x, t0.y);
      ctx.lineTo(t1.x, t1.y);
      ctx.strokeStyle =
        (p.amber ? pal.amberSoft : pal.whiteSoft) +
        (0.13 * (k / n)).toFixed(3) +
        ")";
      ctx.stroke();
    }
  }
  ctx.beginPath();
  ctx.arc(pos.x, pos.y, p.size + 2.2, 0, Math.PI * 2);
  ctx.fillStyle = (p.amber ? pal.amberSoft : pal.whiteSoft) + "0.12)";
  ctx.fill();
  ctx.beginPath();
  ctx.arc(pos.x, pos.y, p.size, 0, Math.PI * 2);
  ctx.fillStyle = p.amber ? pal.amber : pal.whiteCore + "0.85)";
  ctx.fill();
}

function drawEnergized(now: number) {
  if (!ctx) return;
  const pal = palette();
  for (const [key, bornAt] of energized) {
    const life = 1 - (now - bornAt) / 800;
    if (life <= 0) {
      energized.delete(key);
      continue;
    }
    const fi = Math.floor(key / 1000);
    const pi = key % 1000;
    const fiber = fibers[fi];
    if (!fiber || pi >= fiber.pts.length) continue;
    const p = fiber.pts[pi];
    ctx.beginPath();
    ctx.arc(p.x, p.y, 2.8, 0, Math.PI * 2);
    ctx.fillStyle = pal.amberSoft + (0.45 * life).toFixed(3) + ")";
    ctx.fill();
    for (const d of [-1, 1]) {
      const j = pi + d;
      if (j < 0 || j >= fiber.pts.length) continue;
      ctx.beginPath();
      ctx.moveTo(p.x, p.y);
      ctx.lineTo(fiber.pts[j].x, fiber.pts[j].y);
      ctx.strokeStyle = pal.amberSoft + (0.28 * life).toFixed(3) + ")";
      ctx.lineWidth = 1.5;
      ctx.stroke();
    }
  }
  for (let i = pulses.length - 1; i >= 0; i--) {
    const wave = pulses[i];
    const age = (now - wave.t) / 1000;
    if (age >= 1) {
      pulses.splice(i, 1);
      continue;
    }
    ctx.beginPath();
    ctx.arc(wave.x, wave.y, 6 + age * 90, 0, Math.PI * 2);
    ctx.strokeStyle = pal.amberSoft + (0.3 * (1 - age)).toFixed(3) + ")";
    ctx.lineWidth = 1.2;
    ctx.stroke();
  }
}

function tick(now: number) {
  if (!running || !ctx) return;
  // 30fps 降频:距上次绘制不足一帧间隔则等待下一帧(能耗友好)
  if (now - lastPaint < TRAIL_GAP_MS) {
    rafId = requestAnimationFrame(tick);
    return;
  }
  const dt = Math.min(0.06, (now - lastPaint || 0) / 1000);
  lastPaint = now;
  lastFrame = now;

  ctx.clearRect(0, 0, width, height);
  drawStatic();

  if (now > nextPulseAt) {
    nextPulseAt = now + rand(3000, 7500);
    const node = randomFiberNode();
    if (node) {
      pulses.push({ x: node.x, y: node.y, t: now });
      energized.set(node.fi * 1000 + node.pi, now);
    }
  }
  drawEnergized(now);
  for (const p of particles) stepParticle(p, dt);
  rafId = requestAnimationFrame(tick);
}

function start() {
  const canvas = neuroCanvas.value;
  if (!canvas) return;
  const dpr = Math.min(2, window.devicePixelRatio || 1);
  width = canvas.clientWidth;
  height = canvas.clientHeight;
  if (width < 60 || height < 60) return; // 布局未就绪,等待 resize
  canvas.width = width * dpr;
  canvas.height = height * dpr;
  ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  fibers = [];
  particles = [];
  energized.clear();
  pulses.length = 0;
  buildNetwork(width, height);
  if (rafId) cancelAnimationFrame(rafId);
  lastPaint = 0;
  ctx.clearRect(0, 0, width, height);
  drawStatic();
  if (prefersReducedMotion) {
    running = false;
    return;
  }
  running = true;
  rafId = requestAnimationFrame(tick);
}

function stop() {
  running = false;
  if (rafId) cancelAnimationFrame(rafId);
  rafId = 0;
}

function onResize() {
  start();
}

function onVisibility() {
  if (document.hidden) stop();
  else start();
}

let themeObserver: MutationObserver | null = null;

onMounted(() => {
  start();
  window.addEventListener("resize", onResize);
  document.addEventListener("visibilitychange", onVisibility);
  // 主题切换后重建画布：色板由 html.dark 决定，避免旧主题像素残留
  themeObserver = new MutationObserver(() => start());
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ["class", "data-theme", "data-theme-pack"]
  });
});

onBeforeUnmount(() => {
  stop();
  themeObserver?.disconnect();
  themeObserver = null;
  window.removeEventListener("resize", onResize);
  document.removeEventListener("visibilitychange", onVisibility);
});
</script>

<style scoped>
.neuro-background {
  position: absolute;
  inset: 0;
  z-index: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  opacity: 0.55;
}

html.dark .neuro-background {
  opacity: 0.7;
}
</style>
