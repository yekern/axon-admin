import type { ApiEnvelopeFull } from "@/types/api";
import { get } from "@/utils/request";

type Result = ApiEnvelopeFull<Array<any>>;

export const getAsyncRoutes = () => {
  return get<Result>("auth/menus");
};
