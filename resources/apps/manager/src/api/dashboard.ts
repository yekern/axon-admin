/** 工作台(仪表盘)接口与类型 */
import { get } from "@/utils/request";
import type { ApiEnvelopeFull } from "@/types/api";

/** 单日计数(近 14 日,date 格式 MM-DD) */
export interface TrendPoint {
  date: string;
  cnt: number;
}

/** 后台用户规模 */
export interface UserStat {
  total: number;
  today: number;
  yesterday: number;
}

/** 定时任务概况 */
export interface JobStat {
  enabled: number;
  failed: number;
}

/** 附件概况(容量单位字节) */
export interface AttachStat {
  total: number;
  total_size: number;
}

/** 操作审计概况 */
export interface AuditStat {
  today: number;
  yesterday: number;
  failed: number;
}

/** 最近操作日志 */
export interface LatestLog {
  module: string;
  action: string;
  method: string;
  username: string;
  success: string;
  created_at: number;
}

/** 工作台总览(平台口径:用户/任务/附件/审计) */
export interface OverviewVo {
  users: UserStat;
  jobs: JobStat;
  attachments: AttachStat;
  audit: AuditStat;
  trend: TrendPoint[];
  log_trend: TrendPoint[];
  fail_trend: TrendPoint[];
  latest_logs: LatestLog[];
}

/** 工作台总览 */
export const dashboardOverview = () => {
  return get<ApiEnvelopeFull<OverviewVo>>("dashboard/overview");
};
