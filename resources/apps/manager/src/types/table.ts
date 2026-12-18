/**
 * 表格列配置:字段对齐 el-table-column props(所有列表页共用)。
 * 页面只需声明列数据,不再各自重复定义 interface。
 */
export interface ColumnItem {
  label: string;
  prop: string;
  width?: number | string;
  minWidth?: number | string;
  align?: "left" | "center" | "right";
  fixed?: boolean | "left" | "right";
  hide: boolean;
  showOverflowTooltip?: boolean;
}
