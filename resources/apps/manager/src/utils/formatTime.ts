/**
 * 时间格式化工具函数
 */

/**
 * 格式化时间戳为指定格式的字符串
 * @param timestamp 时间戳（秒或毫秒）
 * @param format 格式化模板，默认 'YYYY-MM-DD HH:mm:ss'
 * @returns 格式化后的时间字符串
 *
 * @example
 * formatTime(1699000000) // '2023-11-03 12:00:00'
 * formatTime(1699000000000, 'YYYY-MM-DD') // '2023-11-03'
 * formatTime(1699000000, 'YYYY年MM月DD日 HH:mm') // '2023年11月03日 12:00'
 */
export function formatTime(
  timestamp: number | string | null | undefined,
  format: string = "YYYY-MM-DD HH:mm:ss"
): string {
  if (!timestamp) {
    return "--";
  }

  // 转换为数字
  let ts = typeof timestamp === "string" ? Number(timestamp) : timestamp;

  // 判断是秒还是毫秒（大于 10 位数字认为是毫秒）
  if (ts.toString().length <= 10) {
    ts = ts * 1000;
  }

  const date = new Date(ts);

  // 检查日期是否有效
  if (isNaN(date.getTime())) {
    return "--";
  }

  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  const hours = String(date.getHours()).padStart(2, "0");
  const minutes = String(date.getMinutes()).padStart(2, "0");
  const seconds = String(date.getSeconds()).padStart(2, "0");

  return format
    .replace("YYYY", String(year))
    .replace("MM", month)
    .replace("DD", day)
    .replace("HH", hours)
    .replace("mm", minutes)
    .replace("ss", seconds);
}

/**
 * 格式化时间戳为日期时间格式（YYYY-MM-DD HH:mm:ss）
 * @param timestamp 时间戳（秒或毫秒）
 * @returns 格式化后的日期时间字符串
 *
 * @example
 * formatDateTime(1699000000) // '2023-11-03 12:00:00'
 */
export function formatDateTime(
  timestamp: number | string | null | undefined
): string {
  return formatTime(timestamp, "YYYY-MM-DD HH:mm:ss");
}
