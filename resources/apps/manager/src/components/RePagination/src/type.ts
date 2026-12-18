/** 分页组件布局类型 */
export type PaginationLayout =
  "prev" | "next" | "pager" | "jumper" | "total" | "sizes" | "->";

/** 分页组件尺寸 */
export type PaginationSize = "default" | "small" | "large";

/** 获取数据的函数参数 */
export interface FetchParams {
  page: number;
  pageSize: number;
}

/** 获取数据的函数返回结果 */
export interface FetchResult {
  items: any[];
  total: number;
}

/** 获取数据的函数类型 */
export type FetchDataFn = (params: FetchParams) => Promise<FetchResult>;

/** 分页组件 Props */
export interface PaginationProps {
  /** 获取数据的函数，接收 { page, pageSize }，返回 { items, total } */
  fetchData?: FetchDataFn;
  /** 数据列表（v-model） */
  data?: any[];
  /** 每页显示条目个数 */
  pageSize?: number;
  /** 每页默认的条目个数 */
  defaultPageSize?: number;
  /** 总条目数（如果 fetchData 返回了 total，会自动设置，无需手动传入） */
  total?: number;
  /** 总页数，total 和 page-count 设置任意一个就可以达到显示页码的功能 */
  pageCount?: number;
  /** 设置最大页码按钮数 */
  pagerCount?: number;
  /** 当前页数 */
  currentPage?: number;
  /** 当前页数的默认初始值 */
  defaultCurrentPage?: number;
  /** 组件布局，子组件名用逗号分隔 */
  layout?: string;
  /** 每页显示个数选择器的选项设置 */
  pageSizes?: number[];
  /** 是否为分页按钮添加背景色 */
  background?: boolean;
  /** 分页大小 */
  size?: PaginationSize;
  /** 是否禁用分页 */
  disabled?: boolean;
  /** 只有一页时是否隐藏 */
  hideOnSinglePage?: boolean;
  /** 替代图标显示的上一页文字 */
  prevText?: string;
  /** 替代图标显示的下一页文字 */
  nextText?: string;
  /** 是否自动加载（默认 true，组件挂载时自动加载第一页数据） */
  autoLoad?: boolean;
}
