import { BaseURLApi } from "@/utils/utils";
import type { ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

type Result<T = any> = ApiEnvelopeFull<T>;

// ============ 字典类型 ============
export const getDictTypeList = (params?: any) => {
  return get<Result>(`dict/type/list`, params);
};

export const getDictTypeOptions = () => {
  return get<Result>(`dict/type/all`);
};

export const createDictType = (data: any) => {
  return post<Result>(`dict/type/create`, data);
};

export const updateDictType = (data: any) => {
  return post<Result>(`dict/type/update`, data);
};

export const deleteDictType = (id: string) => {
  return post<Result>(`dict/type/delete`, { id });
};

// ============ 字典条目 ============
export const getDictItemList = (params?: any) => {
  return get<Result>(`dict/item/list`, params);
};

export const createDictItem = (data: any) => {
  return post<Result>(`dict/item/create`, data);
};

export const updateDictItem = (data: any) => {
  return post<Result>(`dict/item/update`, data);
};

export const deleteDictItem = (id: string) => {
  return post<Result>(`dict/item/delete`, { id });
};

// 模板下载与批量导入(导入表单字段:file + dict_type)
export const dictItemTemplateUrl = BaseURLApi("dict/item/template");
export const dictItemImportUrl = BaseURLApi("dict/item/import");
