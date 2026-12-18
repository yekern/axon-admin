import { getFileInfo } from "@/api/upload";

const urlCache = new Map<string, string>();

/** 判断值是否已经是可直接用于 img src 的地址 */
export function isAvatarUrl(value?: string | null): boolean {
  const v = (value ?? "").trim();
  return (
    !v ||
    /^(https?:)?\/\//.test(v) ||
    v.startsWith("/") ||
    v.startsWith("data:") ||
    v.startsWith("blob:")
  );
}

/**
 * 头像字段兼容:
 * - 新接口返回公开 URL(直接使用)
 * - 旧 localStorage 残留附件 ID(调用 attachment/url 解析成 URL)
 */
export async function resolveAvatarUrl(value?: string | null): Promise<string> {
  const raw = (value ?? "").trim();
  if (!raw) return "";
  if (isAvatarUrl(raw)) return raw;
  const cached = urlCache.get(raw);
  if (cached !== undefined) return cached;
  try {
    const res: unknown = await getFileInfo(raw);
    let url = "";
    if (res && typeof res === "object") {
      const body = res as { success?: unknown; data?: unknown };
      if (body.success !== false && body.data && typeof body.data === "object") {
        const data = body.data as { url?: unknown };
        if (typeof data.url === "string") url = data.url;
      }
    }
    if (url) urlCache.set(raw, url);
    return url;
  } catch {
    return "";
  }
}
