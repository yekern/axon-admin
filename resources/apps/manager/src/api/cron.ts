import type { ApiEnvelope } from "@/types/api";
import { get, post } from "@/utils/request";

/** 后端统一响应包裹 { code, message, data }，兼容旧约定 success 字段 */
export type CronResult = ApiEnvelope;

/** 分页响应体 */
export interface PageBody<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

/** 任务列表项 */
export interface CronTaskItem {
  id: string;
  name: string;
  expression: string;
  executor: string;
  executor_name: string;
  action: string;
  target_url: string;
  method: string;
  headers: string;
  body: string;
  timeout: number;
  status: string;
  remark: string;
  last_run_at: number;
  last_result: string;
  last_error: string;
  next_run_at: number;
  created_at: number;
  updated_at: number;
}

/** 内置动作项(executor=internal 可选) */
export interface CronActionItem {
  name: string;
  desc: string;
}

/** 执行日志项 */
export interface CronLogItem {
  id: string;
  task_id: string;
  task_name: string;
  trace_id: string;
  trigger_type: string;
  status: string;
  http_code: number;
  error: string;
  cost_ms: number;
  started_at: number;
  finished_at: number;
}

/** 任务新增/更新请求体 */
export interface CronTaskPayload {
  id?: string;
  name: string;
  expression: string;
  executor: string;
  action: string;
  target_url: string;
  method: string;
  headers: string;
  body: string;
  timeout: number;
  status: string;
  remark: string;
}

// ==================== 任务 ====================

/** 任务分页列表 */
export const cronTaskPage = (params?: {
  page?: number;
  page_size?: number;
  name?: string;
  executor?: string;
  status?: string;
}) => {
  return get<CronResult>(`cron/task/page`, params);
};

/** 已注册内置动作列表 */
export const cronActionList = () => {
  return get<CronResult>(`cron/task/actions`);
};

/** 新增任务 */
export const cronTaskCreate = (data: CronTaskPayload) => {
  return post<CronResult>(`cron/task/create`, data);
};

/** 更新任务 */
export const cronTaskUpdate = (data: CronTaskPayload) => {
  return post<CronResult>(`cron/task/update`, data);
};

/** 删除任务 */
export const cronTaskDelete = (id: string) => {
  return post<CronResult>(`cron/task/delete?id=${id}`);
};

/** 启停任务 */
export const cronTaskToggle = (id: string, status: string) => {
  return post<CronResult>(`cron/task/toggle`, { id, status });
};

/** 手动执行一次 */
export const cronTaskRun = (id: string) => {
  return post<CronResult>(`cron/task/run`, { id });
};

// ==================== 执行日志 ====================

/** 执行日志分页列表 */
export const cronLogPage = (params?: {
  page?: number;
  page_size?: number;
  task_id?: string;
  task_name?: string;
  status?: string;
}) => {
  return get<CronResult>(`cron/log/page`, params);
};
