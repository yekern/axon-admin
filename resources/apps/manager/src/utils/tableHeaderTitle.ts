/**
 * 表头省略兜底(i18n 长 label 截断为省略号)的悬停提示:
 * 文本溢出的表头单元格补原生 title(悬停见完整 label)。
 * 监听 DOM 变更(语言切换/数据重渲染)自动重算,防抖 + resize 兜底。
 */
let observer: MutationObserver | null = null;
let timer: number | undefined;

function apply(): void {
  timer = undefined;
  document.querySelectorAll<HTMLElement>("th .cell").forEach(cell => {
    const th = cell.closest("th");
    if (!th) return;
    const text = (cell.textContent || "").trim();
    if (!text) return;
    if (cell.scrollWidth > cell.clientWidth + 1) {
      if (th.getAttribute("title") !== text) th.setAttribute("title", text);
    } else if (th.hasAttribute("title")) {
      // 不截断(如语言切短)则清理,避免冗余提示
      th.removeAttribute("title");
    }
  });
}

function schedule(): void {
  if (timer === undefined) {
    timer = window.setTimeout(apply, 60);
  }
}

/** 应用启动后调用一次;内部监听 body 子树变化 */
export function initTableHeaderTitle(): void {
  if (observer || typeof MutationObserver === "undefined") return;
  observer = new MutationObserver(schedule);
  observer.observe(document.body, {
    childList: true,
    subtree: true,
    characterData: true
  });
  window.addEventListener("resize", schedule);
  apply();
}
