import type { ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

type Result = ApiEnvelopeFull<Array<any>>;

type MenuDetailResult = ApiEnvelopeFull<{
  id: number;
  pid: number | null;
  name: string;
  [key: string]: any;
}>;

// 获取菜单列表（根据父级ID）
export const getMenuList = (id?: any) => {
  return get<Result>(`menu/list${id ? `?id=${id}` : ""}`);
};

// 获取菜单详情
export const getMenuDetail = (id: number) => {
  return get<MenuDetailResult>(`menu/detail?id=${id}`);
};

export const createMenu = (data: any) => {
  return post<Result>(`menu/create`, data);
};

export const updateMenu = (data: any) => {
  return post<Result>(`menu/update`, data);
};

export const deleteMenu = (id: number) => {
  return post<Result>(`menu/delete?id=${id}`);
};
