import type { ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

type Result<T = any> = ApiEnvelopeFull<T>;

export interface PostItem {
  id: string;
  code: string;
  name: string;
  sort: number;
  status: string;
  remark: string;
  created_at: number;
}

/** 岗位分页 */
export const postList = (params?: {
  page?: number;
  page_size?: number;
  keyword?: string;
}) => {
  return get<Result>(`org/post/list`, params);
};

export const createPost = (data: any) => {
  return post<Result>(`org/post/create`, data);
};

export const updatePost = (data: any) => {
  return post<Result>(`org/post/update`, data);
};

export const deletePost = (id: string) => {
  return post<Result>(`org/post/delete`, { id });
};
