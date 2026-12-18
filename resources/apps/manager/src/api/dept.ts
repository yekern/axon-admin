import type { ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

type Result<T = any> = ApiEnvelopeFull<T>;

export interface DeptNode {
  id: string;
  parent_id: string;
  name: string;
  leader_id: string;
  leader_name: string;
  sort: number;
  status: string;
  children: DeptNode[];
  created_at: number;
}

/** 部门树(全量,含停用) */
export const deptTree = () => {
  return get<Result>(`org/dept/tree`);
};

export const createDept = (data: {
  parent_id?: string;
  name: string;
  leader_id?: string;
  sort?: number;
  status?: string;
}) => {
  return post<Result>(`org/dept/create`, data);
};

export const updateDept = (data: any) => {
  return post<Result>(`org/dept/update`, data);
};

export const deleteDept = (id: string) => {
  return post<Result>(`org/dept/delete`, { id });
};
