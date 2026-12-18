import type { ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

type Result = ApiEnvelopeFull<Array<any>>;

export const getRoleList = (params?: { page?: number; page_size?: number }) => {
  return get<Result>(`role/list`, params);
};

export const createRole = (data: any) => {
  return post<Result>(`role/create`, data);
};

export const updateRole = (data: any) => {
  return post<Result>(`role/update`, data);
};

export const deleteRole = (id: any) => {
  return post<Result>(`role/delete?id=${id}`);
};

export const assignPermission = (data: any) => {
  return post<Result>(`role/assign-permissions`, data);
};

export const getMenusID = (id: any) => {
  return get<Result>(`role/getMenusID?role_id=${id}`);
};

/** 角色 custom 数据范围授权部门(编辑回显) */
export const getDeptIDs = (id: any) => {
  return get<Result>(`role/getDeptIDs?role_id=${id}`);
};

export const all = () => {
  return get<Result>(`role/all`);
};
