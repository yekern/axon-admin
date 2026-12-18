import rePagination from "./src/index.vue";
import { withInstall } from "@pureadmin/utils";

/** 分页组件 */
export const RePagination = withInstall(rePagination);

export default RePagination;
export type {
  PaginationProps,
  PaginationLayout,
  PaginationSize,
  FetchDataFn,
  FetchParams,
  FetchResult
} from "./src/type.js";
