/**
 * 文件大小格式化工具函数
 */

/**
 * 格式化字节数为人类可读大小
 * @param bytes 字节数
 * @returns 可读大小字符串(如 70 B / 1.5 MB);非法输入返回 '-'
 *
 * @example
 * formatFileSize(70) // '70 B'
 * formatFileSize(1572864) // '1.5 MB'
 * formatFileSize(0) // '-'
 */
export function formatFileSize(bytes: number | null | undefined): string {
  if (bytes === null || bytes === undefined || bytes < 0) return "-";
  if (bytes === 0) return "0 B";
  if (bytes < 1024) return `${bytes} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let size = bytes / 1024;
  let unit = 0;
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024;
    unit++;
  }
  return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`;
}
