<script setup lang="ts">
// 登录页背景引擎:轴突信号网 × 星尘连接场(Canvas,双主题色板自适应)。
// 从 login/index.vue 拆出:全屏 canvas + 环境光晕(.login-glow);
// 多根 fragment 不包裹额外节点(inheritAttrs 关闭,父级不会注入属性)。
import { onBeforeUnmount, onMounted, ref } from "vue";

defineOptions({ inheritAttrs: false });

// ==================== 背景引擎:轴突信号网 × 星尘连接场(Canvas) ====================
// 「活的科技界面」分层(双主题:暗=暗场青蓝信号 / 亮=浅纸石墨电路):
//   1) 轴突纤维网 —— 宽描边辉光 + 细主线双描边;青色信号粒子沿纤维传导,
//      带流光尾迹;节点被鼠标点亮或自发「放电」→ 波圈 + 碎屑火花爆裂;
//   2) 星尘连接场 —— 带景深(z)的粒子海自由漂浮/闪烁,近距连线成网,
//      鼠标是扰动源:靠近的粒子被推开、点亮为青蓝,其邻域连线转青蓝高亮;
//   3) 扫描光带 —— 低频(9~16s)一束光自上而下扫过,呼吸般的监测感。
// CSS 另有一层 56px 电路网格缓慢漂移(.login-glow grid-drift)。
const netCanvas = ref<HTMLCanvasElement>();

/** 双主题画布色板:暗=暗场青蓝信号 / 亮=浅纸石墨电路 */
interface CanvasPalette {
  fiber: string; // 轴突主线
  fiberGlow: string; // 轴突辉光(宽描边)
  energy: string; // 能量主色(实色)
  energySoft: string; // rgba 前缀,后接 alpha + ")"
  whiteSoft: string; // rgba 前缀
  whiteCore: string; // 亮芯(rgba 前缀用法)
  starLink: string; // 星尘连线(rgba 前缀)
  scan: string; // 扫描光带(rgba 前缀)
  scanEdge: string; // 光带前缘亮线(rgba 前缀)
  starScale: number; // 星尘整体亮度系数(亮色纸面降对比防脏,暗色满值)
}

const CANVAS_PALETTES: Record<"dark" | "light", CanvasPalette> = {
  dark: {
    fiber: "rgba(255,255,255,0.05)",
    fiberGlow: "rgba(90,200,255,0.022)",
    energy: "#5AC8FF",
    energySoft: "rgba(90,200,255,",
    whiteSoft: "rgba(232,237,243,",
    whiteCore: "rgba(232,237,243,",
    starLink: "rgba(176,190,206,",
    scan: "rgba(90,200,255,",
    scanEdge: "rgba(90,200,255,",
    starScale: 1
  },
  light: {
    fiber: "rgba(23,32,45,0.065)",
    fiberGlow: "rgba(47,110,240,0.03)",
    energy: "#2f6ef0",
    energySoft: "rgba(47,110,240,",
    whiteSoft: "rgba(23,32,45,",
    whiteCore: "rgba(23,32,45,",
    starLink: "rgba(61,80,100,",
    scan: "rgba(47,110,240,",
    scanEdge: "rgba(47,110,240,",
    starScale: 0.55
  }
};

/** 当前是否暗色主题(canvas 每帧读,切主题即时换色板) */
function isDarkNow(): boolean {
  return document.documentElement.classList.contains("dark");
}

function canvasPalette(): CanvasPalette {
  return isDarkNow() ? CANVAS_PALETTES.dark : CANVAS_PALETTES.light;
}

interface Fiber {
  pts: Array<{ x: number; y: number }>;
  /** 累计长度(按段),粒子定位用 */
  cum: number[];
  joints: number[];
}

interface Particle {
  f: number;
  dist: number;
  speed: number;
  energy: boolean;
  size: number;
  /** 近几帧位置(流光尾迹,最多 trailMax 点) */
  trail: Array<{ x: number; y: number }>;
}

/** 星尘:带景深 z 的自由漂浮光点(近大远小,越近越快越亮) */
interface Star {
  x: number;
  y: number;
  z: number; // 0.15~1 景深
  vx: number;
  vy: number;
  tw: number; // 闪烁相位
  energy: boolean; // 青蓝点缀星
}

/** 放电碎屑:一次性爆裂火花(带阻尼弹射,速度线绘制) */
interface Spark {
  x: number;
  y: number;
  vx: number;
  vy: number;
  born: number;
  life: number; // ms
}

let fibers: Fiber[] = [];
let particles: Particle[] = [];
let stars: Star[] = [];
let sparks: Spark[] = [];
let ctx: CanvasRenderingContext2D | null = null;
let rafId = 0;
let running = false;
let width = 0;
let height = 0;
let lastFrame = 0;
let lastStim = 0;
const mouse = { x: -1e4, y: -1e4, active: false };
/** 受刺激节点(索引:fiber + pt)的能量 */
const energized = new Map<number, number>();
/** 放电波 {fx, fy, t} */
const pulses: Array<{ x: number; y: number; t: number }> = [];
let nextPulseAt = 0;
/** 扫描光带:nextScanAt 下一道触发时刻;scanStart 当前带起点(-1e9=空闲) */
let nextScanAt = 0;
let scanStart = -1e9;

const rand = (min: number, max: number) => min + Math.random() * (max - min);

/** 在画布边缘生成一条蜿蜒纤维(从种子点沿角度游走,随机分叉) */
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
  let jitter = 0.5;
  const idx = fibers.length;
  while (
    walked < length &&
    x > -60 &&
    x < width + 60 &&
    y > -60 &&
    y < height + 60
  ) {
    pts.push({ x, y });
    // 有限分叉:必须在位置更新前发起——分支点此时在界内,
    // 否则递归纤维可能从界外起步得到空 pts(导致 drawStatic 崩溃)
    if (pts.length > 5 && Math.random() < 0.055 && fibers.length < 26) {
      growFiber(
        { x, y },
        a + rand(-1.1, 1.1),
        length * rand(0.35, 0.6),
        idx,
        pts.length
      );
    }
    a += rand(-jitter, jitter);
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
    // 子纤维头端共享父纤维节点(信号可换路)
    fibers[idx].joints.push(branchOf);
    fibers[branchOf].joints.push(idx);
  }
  return idx;
}

// randomFiberNode 从纤维网随机取一个有效节点(空纤维/极端布局防御;
// 放电/开场脉冲共用,取不到返回 null 由调用方跳过)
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

function buildNetwork(w: number, h: number) {
  fibers = [];
  const seedCount = Math.max(4, Math.round(w / 320));
  for (let s = 0; s < seedCount; s++) {
    const fromLeft = s % 2 === 0;
    const seed = fromLeft
      ? { x: rand(-40, 60), y: rand(0, h) }
      : { x: rand(0, w), y: rand(h - 60, h + 40) };
    const angle = fromLeft
      ? rand(-0.55, 0.55)
      : rand(-Math.PI * 0.9, -Math.PI * 0.55);
    growFiber(seed, angle, Math.max(w, h) * rand(0.7, 1.15));
  }
  // 信号粒子沿纤维分布
  particles = [];
  const count = w < 900 ? 8 : 14;
  for (let i = 0; i < count; i++) {
    const f = Math.floor(Math.random() * fibers.length);
    const total = fibers[f].cum[fibers[f].cum.length - 1];
    particles.push({
      f,
      dist: Math.random() * total,
      speed: rand(26, 64),
      energy: i % 3 !== 2,
      size: i % 3 === 0 ? 2.6 : 1.9,
      trail: []
    });
  }
}

// ============ 星尘连接场(带景深的粒子海 + 近距连线) ============

const STAR_LINK = 108; // 连线阈值 px(暗色;亮色 drawStars 内收窄到 80)
const MOUSE_R = 230; // 鼠标扰动/点亮半径 px
const MOUSE_LIT2 = 120 * 120; // 鼠标核心点亮半径²

function buildStars(w: number, h: number) {
  stars = [];
  // 暗色:满场星尘(青蓝信号夜);亮色:稀疏低对比点缀(纸面防脏)
  const dark = isDarkNow();
  const count = Math.round(
    Math.min(
      dark ? 230 : 120,
      Math.max(dark ? 110 : 48, (w * h) / (dark ? 9500 : 16500))
    )
  );
  const energyEvery = dark ? 9 : 15;
  for (let i = 0; i < count; i++) {
    stars.push({
      x: rand(0, w),
      y: rand(0, h),
      z: rand(0.15, 1),
      vx: rand(-10, 10),
      vy: rand(-8, 8),
      tw: rand(0, Math.PI * 2),
      energy: i % energyEvery === 0
    });
  }
}

/** 更新星尘:漂移/边缘回绕(带余量防连线截断)/鼠标斥力扰动 */
function updateStars(dt: number) {
  for (const s of stars) {
    s.x += s.vx * dt;
    s.y += s.vy * dt;
    if (mouse.active) {
      const dx = s.x - mouse.x;
      const dy = s.y - mouse.y;
      const d2 = dx * dx + dy * dy;
      if (d2 < MOUSE_R * MOUSE_R && d2 > 1) {
        const d = Math.sqrt(d2);
        const f = ((MOUSE_R - d) / MOUSE_R) * 60 * (0.4 + s.z);
        s.x += (dx / d) * f * dt;
        s.y += (dy / d) * f * dt;
      }
    }
    if (s.x < -24) s.x = width + 24;
    else if (s.x > width + 24) s.x = -24;
    if (s.y < -24) s.y = height + 24;
    else if (s.y > height + 24) s.y = -24;
  }
}

/** 画星尘:近距连线成网(鼠标邻域转青蓝),随后画光点(闪烁/景深/被点亮) */
function drawStars(ctx: CanvasRenderingContext2D, now: number) {
  const pal = canvasPalette();
  const scale = pal.starScale;
  const linkMax = isDarkNow() ? STAR_LINK : 80; // 亮色连线更短,网感收敛
  const linkMax2 = linkMax * linkMax;
  ctx.lineWidth = 0.7;
  // 连线(下层)
  for (let i = 0; i < stars.length; i++) {
    const a = stars[i];
    for (let j = i + 1; j < stars.length; j++) {
      const b = stars[j];
      const dx = a.x - b.x;
      const dy = a.y - b.y;
      const d2 = dx * dx + dy * dy;
      if (d2 > linkMax2) continue;
      const alpha =
        (1 - Math.sqrt(d2) / linkMax) *
        0.16 *
        (0.3 + 0.7 * Math.min(a.z, b.z)) *
        scale;
      if (alpha < 0.003) continue;
      const nearMouse =
        (a.x - mouse.x) * (a.x - mouse.x) + (a.y - mouse.y) * (a.y - mouse.y) <
          MOUSE_R * MOUSE_R ||
        (b.x - mouse.x) * (b.x - mouse.x) + (b.y - mouse.y) * (b.y - mouse.y) <
          MOUSE_R * MOUSE_R;
      ctx.beginPath();
      ctx.moveTo(a.x, a.y);
      ctx.lineTo(b.x, b.y);
      ctx.strokeStyle =
        (nearMouse ? pal.energySoft : pal.starLink) + alpha.toFixed(3) + ")";
      ctx.stroke();
    }
  }
  // 光点(上层)
  for (const s of stars) {
    const a = (0.3 + 0.65 * s.z) * scale;
    const tw = 0.7 + 0.3 * Math.sin(now / 800 + s.tw);
    const r = 0.5 + s.z * 1.15;
    const dmx = s.x - mouse.x;
    const dmy = s.y - mouse.y;
    const lit = dmx * dmx + dmy * dmy < MOUSE_LIT2;
    // 外晕
    ctx.beginPath();
    ctx.arc(s.x, s.y, r * 2.6, 0, Math.PI * 2);
    ctx.fillStyle =
      (lit || s.energy ? pal.energySoft : pal.whiteSoft) +
      (a * tw * 0.16).toFixed(3) +
      ")";
    ctx.fill();
    // 亮芯(鼠标点亮恒满亮,其余按主题对比度缩放)
    ctx.beginPath();
    ctx.arc(s.x, s.y, r, 0, Math.PI * 2);
    if (lit) ctx.fillStyle = pal.energy;
    else if (s.energy)
      ctx.fillStyle = pal.energySoft + (0.75 * scale).toFixed(3) + ")";
    else
      ctx.fillStyle =
        pal.whiteSoft + ((0.28 + 0.55 * s.z) * scale).toFixed(3) + ")";
    ctx.fill();
  }
}

// ============ 放电碎屑与扫描光带 ============

function spawnSparks(x: number, y: number, n = 8) {
  const now = performance.now();
  for (let i = 0; i < n; i++) {
    const ang = rand(0, Math.PI * 2);
    const sp = rand(26, 150) * (0.5 + Math.random());
    sparks.push({
      x,
      y,
      vx: Math.cos(ang) * sp,
      vy: Math.sin(ang) * sp,
      born: now,
      life: rand(380, 850)
    });
  }
}

function updateSparks(dt: number) {
  const now = performance.now();
  for (let i = sparks.length - 1; i >= 0; i--) {
    const sp = sparks[i];
    sp.x += sp.vx * dt;
    sp.y += sp.vy * dt;
    sp.vx *= Math.pow(0.12, dt); // 阻尼
    sp.vy *= Math.pow(0.12, dt);
    if (now - sp.born > sp.life) sparks.splice(i, 1);
  }
}

/** 画放电碎屑(沿速度方向短线 = 星尘爆裂轨迹) */
function drawSparks(ctx: CanvasRenderingContext2D, now: number) {
  const pal = canvasPalette();
  ctx.lineWidth = 1;
  for (const sp of sparks) {
    const age = (now - sp.born) / sp.life;
    if (age >= 1) continue;
    ctx.beginPath();
    ctx.moveTo(sp.x - sp.vx * 0.035, sp.y - sp.vy * 0.035);
    ctx.lineTo(sp.x, sp.y);
    ctx.strokeStyle = pal.energySoft + (0.45 * (1 - age)).toFixed(3) + ")";
    ctx.stroke();
  }
}

/** 扫描光带:一束光自上而下扫过(低频监测感,双主题淡色) */
function drawScanBand(ctx: CanvasRenderingContext2D, now: number) {
  if (scanStart < 0 || now < scanStart) return;
  const pal = canvasPalette();
  const dur = 4600;
  const age = (now - scanStart) / dur;
  if (age >= 1) {
    scanStart = -1e9;
    nextScanAt = now + rand(9000, 16000);
    return;
  }
  const y = age * (height + 200) - 100;
  const bandH = height * 0.07 + 16;
  const grad = ctx.createLinearGradient(0, y - bandH, 0, y + bandH);
  grad.addColorStop(0, pal.scan + "0)");
  grad.addColorStop(0.5, pal.scan + "0.1)");
  grad.addColorStop(1, pal.scan + "0)");
  ctx.fillStyle = grad;
  ctx.fillRect(0, y - bandH, width, bandH * 2);
  // 前缘亮线
  ctx.fillStyle = pal.scanEdge + (0.2 * (1 - age * 0.6)).toFixed(3) + ")";
  ctx.fillRect(0, y - 0.75, width, 1.5);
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

function drawStatic(ctx: CanvasRenderingContext2D) {
  const pal = canvasPalette();
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  for (const fiber of fibers) {
    const pts = fiber.pts;
    // 防御:空纤维(历史分支 bug 产物/极端布局)直接跳过,勿读 pts[0]
    if (pts.length < 2) continue;
    ctx.beginPath();
    ctx.moveTo(pts[0].x, pts[0].y);
    for (let i = 1; i < pts.length; i++) ctx.lineTo(pts[i].x, pts[i].y);
    // 宽描边 = 廉价辉光(能量色极淡),再叠细主线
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

function drawEnergized(ctx: CanvasRenderingContext2D, now: number) {
  const pal = canvasPalette();
  // 节点能量 → 其所在纤维局部段高亮(遍历激活节点集合)
  for (const [key, bornAt] of energized) {
    const life = 1 - (now - bornAt) / 700;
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
    ctx.arc(p.x, p.y, 3.2, 0, Math.PI * 2);
    ctx.fillStyle = pal.energySoft + (0.5 * life).toFixed(3) + ")";
    ctx.fill();
    for (const d of [-1, 1]) {
      const j = pi + d;
      if (j < 0 || j >= fiber.pts.length) continue;
      ctx.beginPath();
      ctx.moveTo(p.x, p.y);
      ctx.lineTo(fiber.pts[j].x, fiber.pts[j].y);
      ctx.strokeStyle = pal.energySoft + (0.32 * life).toFixed(3) + ")";
      ctx.lineWidth = 1.6;
      ctx.stroke();
    }
  }
  // 放电波(双环:扩散环 + 能量芯)
  for (let i = pulses.length - 1; i >= 0; i--) {
    const wave = pulses[i];
    const age = (now - wave.t) / 900;
    if (age >= 1) {
      pulses.splice(i, 1);
      continue;
    }
    ctx.beginPath();
    ctx.arc(wave.x, wave.y, 8 + age * 110, 0, Math.PI * 2);
    ctx.strokeStyle = pal.energySoft + (0.35 * (1 - age)).toFixed(3) + ")";
    ctx.lineWidth = 1.4;
    ctx.stroke();
    ctx.beginPath();
    ctx.arc(wave.x, wave.y, Math.max(1.1, 9 * (1 - age)), 0, Math.PI * 2);
    ctx.fillStyle = pal.energySoft + (0.4 * (1 - age)).toFixed(3) + ")";
    ctx.fill();
  }
}

const TRAIL_MAX = 7;

function stepParticle(ctx: CanvasRenderingContext2D, p: Particle, dt: number) {
  const pal = canvasPalette();
  const fiber = fibers[p.f];
  if (!fiber || fiber.pts.length === 0) return;
  const total = fiberLength(fiber);
  let speed = p.speed;
  // 鼠标刺激:最近粒子提速并微偏青蓝亮
  if (mouse.active) {
    const pos = fiberPoint(fiber, p.dist);
    const d = Math.hypot(pos.x - mouse.x, pos.y - mouse.y);
    if (d < 260) speed *= 2.1;
  }
  p.dist += speed * dt;
  if (p.dist >= total || p.dist <= 0) {
    // 到端点:优先换路到共享纤维,否则折返
    const alt = fiber.joints.filter(f => f !== p.f);
    if (alt.length > 0 && Math.random() < 0.5) {
      p.f = alt[Math.floor(Math.random() * alt.length)];
      p.dist = Math.random() * fiberLength(fibers[p.f]);
      p.speed = rand(26, 64);
    } else {
      p.dist = Math.max(0, Math.min(total, p.dist * -0.02));
    }
  }
  const pos = fiberPoint(fiber, p.dist);

  // 流光尾迹:近几帧位置连成渐隐线
  p.trail.push(pos);
  if (p.trail.length > TRAIL_MAX) p.trail.shift();
  if (p.trail.length > 1) {
    ctx.lineWidth = 1.1;
    const n = p.trail.length;
    for (let k = 1; k < n; k++) {
      const t0 = p.trail[k - 1];
      const t1 = p.trail[k];
      ctx.beginPath();
      ctx.moveTo(t0.x, t0.y);
      ctx.lineTo(t1.x, t1.y);
      ctx.strokeStyle =
        (p.energy ? pal.energySoft : pal.whiteSoft) +
        (0.18 * (k / n)).toFixed(3) +
        ")";
      ctx.stroke();
    }
  }
  // 晕 + 亮芯
  ctx.beginPath();
  ctx.arc(pos.x, pos.y, p.size + 2.6, 0, Math.PI * 2);
  ctx.fillStyle = (p.energy ? pal.energySoft : pal.whiteSoft) + "0.16)";
  ctx.fill();
  ctx.beginPath();
  ctx.arc(pos.x, pos.y, p.size, 0, Math.PI * 2);
  ctx.fillStyle = p.energy ? pal.energy : pal.whiteCore + "0.92)";
  ctx.fill();
}

function nearestNode(): {
  fi: number;
  pi: number;
  x: number;
  y: number;
} | null {
  let best: { fi: number; pi: number; x: number; y: number; d: number } | null =
    null;
  for (let fi = 0; fi < fibers.length; fi++) {
    const pts = fibers[fi].pts;
    for (let pi = 0; pi < pts.length; pi += 2) {
      const d = Math.hypot(pts[pi].x - mouse.x, pts[pi].y - mouse.y);
      if (d < 170 && (!best || d < best.d)) {
        best = { fi, pi, x: pts[pi].x, y: pts[pi].y, d };
      }
    }
  }
  return best ? { fi: best.fi, pi: best.pi, x: best.x, y: best.y } : null;
}

function tick(now: number) {
  if (!running || !ctx) return;
  const dt = Math.min(0.05, (now - lastFrame || 0) / 1000);
  lastFrame = now;

  ctx.clearRect(0, 0, width, height);
  drawStatic(ctx);

  // 鼠标刺激:点亮最近节点(节流 80ms)
  if (mouse.active && now - lastStim > 80) {
    lastStim = now;
    const node = nearestNode();
    if (node) energized.set(node.fi * 1000 + node.pi, now);
  }
  // 自发随机放电(节点亮 + 波圈 + 碎屑火花)
  if (now > nextPulseAt) {
    nextPulseAt = now + rand(1500, 3600);
    const node = randomFiberNode();
    if (node) {
      pulses.push({ x: node.x, y: node.y, t: now });
      energized.set(node.fi * 1000 + node.pi, now);
      spawnSparks(node.x, node.y, 8);
    }
  }
  // 扫描光带触发
  if (now > nextScanAt && scanStart < 0) {
    scanStart = now;
  }

  updateStars(dt);
  updateSparks(dt);
  drawStars(ctx, now);
  drawEnergized(ctx, now);
  drawSparks(ctx, now);
  for (const p of particles) stepParticle(ctx, p, dt);
  drawScanBand(ctx, now);
  rafId = requestAnimationFrame(tick);
}

function startNetwork() {
  const canvas = netCanvas.value;
  if (!canvas) return;
  const dpr = Math.min(2, window.devicePixelRatio || 1);
  width = canvas.clientWidth;
  height = canvas.clientHeight;
  canvas.width = width * dpr;
  canvas.height = height * dpr;
  ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  buildNetwork(width, height);
  buildStars(width, height);
  sparks = [];
  // 重建后节奏:放电/首扫尽早出现,开场即有三处星尘闪光与两处放电(无冷场)
  nextPulseAt = performance.now() + rand(300, 900);
  nextScanAt = performance.now() + rand(700, 1600);
  scanStart = -1e9;
  const t0 = performance.now();
  for (let k = 0; k < 3; k++) {
    spawnSparks(
      rand(width * 0.15, width * 0.85),
      rand(height * 0.15, height * 0.75),
      6
    );
  }
  for (let k = 0; k < 2; k++) {
    const node = randomFiberNode();
    if (!node) continue;
    pulses.push({ x: node.x, y: node.y, t: t0 - k * 150 });
    energized.set(node.fi * 1000 + node.pi, t0);
  }
  if (rafId) cancelAnimationFrame(rafId);
  running = true;
  lastFrame = 0;
  lastStim = 0;
  rafId = requestAnimationFrame(tick);
}

function stopNetwork() {
  running = false;
  if (rafId) cancelAnimationFrame(rafId);
  rafId = 0;
}

function onPointerMove(e: PointerEvent) {
  mouse.x = e.clientX;
  mouse.y = e.clientY;
  mouse.active = true;
}

function onPointerLeave() {
  mouse.active = false;
  mouse.x = -1e4;
  mouse.y = -1e4;
}

function onResize() {
  startNetwork();
}

function onVisibility() {
  if (document.hidden) stopNetwork();
  else startNetwork();
}

onMounted(() => {
  startNetwork();
  window.addEventListener("pointermove", onPointerMove, { passive: true });
  window.addEventListener("pointerleave", onPointerLeave);
  window.addEventListener("resize", onResize);
  document.addEventListener("visibilitychange", onVisibility);
});

onBeforeUnmount(() => {
  stopNetwork();
  window.removeEventListener("pointermove", onPointerMove);
  window.removeEventListener("pointerleave", onPointerLeave);
  window.removeEventListener("resize", onResize);
  document.removeEventListener("visibilitychange", onVisibility);
});
</script>

<template>
  <canvas ref="netCanvas" class="axon-canvas" />
  <div class="login-glow" />
</template>

<style scoped lang="scss">
.login-glow {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(var(--grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--grid-line) 1px, transparent 1px);
  background-size: 56px 56px;
  mask-image: radial-gradient(120% 100% at 50% 42%, #000 30%, transparent 78%);
  animation: grid-drift 26s linear infinite;
}

@keyframes grid-drift {
  from {
    background-position:
      0 0,
      0 0;
  }

  to {
    background-position:
      56px 56px,
      56px 56px;
  }
}

.axon-canvas {
  position: absolute;
  inset: 0;
  z-index: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}
</style>
