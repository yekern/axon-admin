import type { ApiEnvelopeFull } from "@/types/api";
import { get, post } from "@/utils/request";

type Result<T = any> = ApiEnvelopeFull<T>;

export interface HealthCheck {
  key: string;
  status: "ok" | "warn" | "error";
  value: number;
}

export interface MonitorHealth {
  status: "ok" | "warn" | "error";
  checks: HealthCheck[];
}

export interface MonitorApp {
  name: string;
  version: string;
  commit: string;
  commit_time: string;
  modified: boolean;
  roles: string;
  mode: string;
  listen_addr: string;
  demo_mode: boolean;
  api_docs: boolean;
  db_addr: string;
  db_name: string;
  redis_addr: string;
  redis_db: number;
  redis_key_prefix: string;
}

export interface MonitorDisk {
  label: string;
  fstype: string;
  total_mb: number;
  used_mb: number;
  free_mb: number;
  used_percent: number;
  ok: boolean;
}

export interface MonitorSystem {
  hostname: string;
  os: string;
  platform: string;
  platform_version: string;
  kernel_arch: string;
  host_uptime_seconds: number;
  cpu_cores: number;
  cpu_percent: number | null;
  load1: number;
  load5: number;
  load15: number;
  mem_total_mb: number;
  mem_used_mb: number;
  mem_available_mb: number;
  mem_used_percent: number;
  swap_total_mb: number;
  swap_used_mb: number;
  swap_used_percent: number;
  disks: MonitorDisk[];
  container: {
    detected: boolean;
    cpu_limit_cores: number;
    memory_limit_mb: number;
    memory_used_mb: number;
  };
}

export interface MonitorRuntime {
  go_version: string;
  cpu_num: number;
  gomaxprocs: number;
  gomemlimit_mb: number;
  gomemlimit_set: boolean;
  gc_percent: number;
  goroutines: number;
  heap_mb: number;
  heap_sys_mb: number;
  heap_idle_mb: number;
  heap_released_mb: number;
  stack_mb: number;
  sys_mb: number;
  next_gc_mb: number;
  rss_mb: number;
  process_cpu_percent: number | null;
  alloc_rate_mb_s: number;
  gc_num: number;
  gc_pause_ms: number;
  gc_cpu_percent: number;
  sched_latency_p99_ms: number;
}

export interface MonitorDB {
  status: string;
  pool_max: number;
  pool_open: number;
  pool_in_use: number;
  pool_idle: number;
  wait_count: number;
  wait_duration_ms: number;
  max_idle_closed: number;
  max_lifetime_closed: number;
}

export interface MonitorMySQL {
  status: string;
  ready: boolean;
  version: string;
  uptime_seconds: number;
  threads_connected: number;
  threads_running: number;
  qps: number;
  slow_queries_per_min: number;
  buffer_pool_hit_percent: number;
  lock_waits_per_min: number;
  aborted_connects: number;
}

export interface MonitorRedis {
  status: string;
  keys: number;
  own_keys: number;
  own_keys_capped: boolean;
  version: string;
  uptime_seconds: number;
  used_memory_mb: number;
  used_memory_rss_mb: number;
  max_memory_mb: number;
  memory_used_percent: number;
  connected_clients: number;
  blocked_clients: number;
  ops_per_sec: number;
  hit_rate_percent: number;
  evicted_keys: number;
  expired_keys: number;
  role: string;
}

export interface RequestSample {
  time: number;
  method: string;
  path: string;
  status: number;
  duration_ms: number;
  request_id: string;
}

export interface MonitorTraffic {
  uptime_seconds: number;
  total_requests: number;
  in_flight: number;
  qps: number;
  window_seconds: number;
  status: {
    s2xx: number;
    s3xx: number;
    s4xx: number;
    s5xx: number;
    error_rate_percent: number;
  };
  latency: {
    samples: number;
    p50_ms: number;
    p95_ms: number;
    p99_ms: number;
  };
  qps_points: Array<{ second: number; count: number }>;
  slow: RequestSample[];
  errors: RequestSample[];
}

export interface MonitorOps {
  redis_counts_ok: boolean;
  sql_ok: boolean;
  admin_online: number;
  locked_accounts: number;
  risk_ip_fail: number;
  risk_ip_user: number;
  capped: boolean;
  cron_enabled: number;
  cron_failed_last_run: number;
  cron_failures_24h: number;
  audit_total_24h: number;
  audit_failed_24h: number;
  attachments_total: number;
  attachment_bytes_total: number;
  attachments_today: number;
  attachment_bytes_today: number;
}

export interface TrendPoint {
  at: number;
  heap_mb: number;
  goroutines: number;
  process_cpu_percent: number | null;
  qps: number;
  mem_used_percent: number;
}

export interface MonitorInfo {
  server_time: number;
  started_at: number;
  uptime_seconds: number;
  health: MonitorHealth;
  app: MonitorApp;
  system: MonitorSystem;
  runtime: MonitorRuntime;
  db: MonitorDB;
  mysql: MonitorMySQL;
  redis: MonitorRedis;
  traffic: MonitorTraffic;
  ops: MonitorOps;
  trend: TrendPoint[];
}

/** 运行信息 */
export const monitorInfo = () => {
  return get<Result<MonitorInfo>>(`monitor/info`);
};

/** Redis 键扫描(pattern 必填,如 sysconfig:*) */
export const redisKeys = (params?: { pattern?: string; limit?: number }) => {
  return get<Result>(`monitor/redis/keys`, params);
};

/** 删除缓存键(幂等;落审计) */
export const deleteRedisKey = (key: string) => {
  return post<Result>(`monitor/redis/keys/delete`, { key });
};

/** 缓存总览(总键数 + 业务前缀分布,前缀单源由后端下发) */
export const redisOverview = () => {
  return get<Result>(`monitor/redis/overview`);
};

/** 系统日志文件项 */
export interface MonitorLogFile {
  name: string;
  size: number;
  /** Unix 秒 */
  mod_time: number;
  /** .gz 归档只能下载 */
  compressed: boolean;
}

/** 日志 tail 结果 */
export interface MonitorLogTail {
  name: string;
  lines: number;
  truncated: boolean;
  content: string;
}

/** MySQL 当前慢查询 */
export interface SlowQuery {
  id: number;
  user: string;
  host: string;
  db: string;
  command: string;
  time: number;
  state: string;
  info: string;
}

/** MySQL 当前慢查询(SHOW FULL PROCESSLIST) */
export const monitorSlowQueries = (limit = 50) => {
  return get<Result<SlowQuery[]>>(`monitor/mysql/slow`, { limit });
};

/** 日志文件列表 */
export const monitorLogFiles = () => {
  return get<Result<MonitorLogFile[]>>(`monitor/logs`);
};

/** 读取日志尾部 */
export const monitorLogTail = (params: { name: string; lines?: number }) => {
  return get<Result<MonitorLogTail>>(`monitor/logs/tail`, params);
};
