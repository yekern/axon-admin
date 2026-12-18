// Package monitor 提供运行信息、Redis 缓存、MySQL 慢查询与系统日志运维接口。
package monitor

import (
	"axon-admin/internal/observability"
)

const redisCachePrefix = "axon:cache:"

// HealthCheck 是健康检查项。
type HealthCheck struct {
	Key    string  `json:"key"`
	Status string  `json:"status"`
	Value  float64 `json:"value"`
}

// Health 是整体健康状态。
type Health struct {
	Status string        `json:"status"`
	Checks []HealthCheck `json:"checks"`
}

// AppInfo 是应用部署信息。
type AppInfo struct {
	Name           string `json:"name"`
	Version        string `json:"version"`
	Commit         string `json:"commit"`
	CommitTime     string `json:"commit_time"`
	Modified       bool   `json:"modified"`
	Roles          string `json:"roles"`
	Mode           string `json:"mode"`
	ListenAddr     string `json:"listen_addr"`
	DemoMode       bool   `json:"demo_mode"`
	APIDocs        bool   `json:"api_docs"`
	DBAddr         string `json:"db_addr"`
	DBName         string `json:"db_name"`
	RedisAddr      string `json:"redis_addr"`
	RedisDB        int    `json:"redis_db"`
	RedisKeyPrefix string `json:"redis_key_prefix"`
}

// DiskInfo 是磁盘使用信息。
type DiskInfo struct {
	Label       string  `json:"label"`
	Fstype      string  `json:"fstype"`
	TotalMb     float64 `json:"total_mb"`
	UsedMb      float64 `json:"used_mb"`
	FreeMb      float64 `json:"free_mb"`
	UsedPercent float64 `json:"used_percent"`
	Ok          bool    `json:"ok"`
}

// ContainerInfo 是容器检测信息。
type ContainerInfo struct {
	Detected      bool    `json:"detected"`
	CPULimitCores float64 `json:"cpu_limit_cores"`
	MemoryLimitMb float64 `json:"memory_limit_mb"`
	MemoryUsedMb  float64 `json:"memory_used_mb"`
}

// SystemInfo 是主机系统指标。
type SystemInfo struct {
	Hostname          string        `json:"hostname"`
	OS                string        `json:"os"`
	Platform          string        `json:"platform"`
	PlatformVersion   string        `json:"platform_version"`
	KernelArch        string        `json:"kernel_arch"`
	HostUptimeSeconds int64         `json:"host_uptime_seconds"`
	CPUCores          int           `json:"cpu_cores"`
	CPUPercent        *float64      `json:"cpu_percent"`
	Load1             float64       `json:"load1"`
	Load5             float64       `json:"load5"`
	Load15            float64       `json:"load15"`
	MemTotalMb        float64       `json:"mem_total_mb"`
	MemUsedMb         float64       `json:"mem_used_mb"`
	MemAvailableMb    float64       `json:"mem_available_mb"`
	MemUsedPercent    float64       `json:"mem_used_percent"`
	SwapTotalMb       float64       `json:"swap_total_mb"`
	SwapUsedMb        float64       `json:"swap_used_mb"`
	SwapUsedPercent   float64       `json:"swap_used_percent"`
	Disks             []DiskInfo    `json:"disks"`
	Container         ContainerInfo `json:"container"`
}

// RuntimeInfo 是 Go 运行时指标。
type RuntimeInfo struct {
	GoVersion         string   `json:"go_version"`
	CPUNum            int      `json:"cpu_num"`
	GOMAXPROCS        int      `json:"gomaxprocs"`
	GOMEMLIMITMb      float64  `json:"gomemlimit_mb"`
	GOMEMLIMITSet     bool     `json:"gomemlimit_set"`
	GCPercent         int      `json:"gc_percent"`
	Goroutines        int      `json:"goroutines"`
	HeapMb            float64  `json:"heap_mb"`
	HeapSysMb         float64  `json:"heap_sys_mb"`
	HeapIdleMb        float64  `json:"heap_idle_mb"`
	HeapReleasedMb    float64  `json:"heap_released_mb"`
	StackMb           float64  `json:"stack_mb"`
	SysMb             float64  `json:"sys_mb"`
	NextGcMb          float64  `json:"next_gc_mb"`
	RssMb             float64  `json:"rss_mb"`
	ProcessCPUPercent *float64 `json:"process_cpu_percent"`
	AllocRateMbS      float64  `json:"alloc_rate_mb_s"`
	GcNum             uint32   `json:"gc_num"`
	GcPauseMs         float64  `json:"gc_pause_ms"`
	GcCPUPercent      float64  `json:"gc_cpu_percent"`
	SchedLatencyP99Ms float64  `json:"sched_latency_p99_ms"`
}

// DBInfo 是 SQL 连接池指标。
type DBInfo struct {
	Status            string  `json:"status"`
	PoolMax           int     `json:"pool_max"`
	PoolOpen          int     `json:"pool_open"`
	PoolInUse         int     `json:"pool_in_use"`
	PoolIdle          int     `json:"pool_idle"`
	WaitCount         int64   `json:"wait_count"`
	WaitDurationMs    float64 `json:"wait_duration_ms"`
	MaxIdleClosed     int64   `json:"max_idle_closed"`
	MaxLifetimeClosed int64   `json:"max_lifetime_closed"`
}

// MySQLInfo 是 MySQL 服务状态。
type MySQLInfo struct {
	Status               string  `json:"status"`
	Ready                bool    `json:"ready"`
	Version              string  `json:"version"`
	UptimeSeconds        int64   `json:"uptime_seconds"`
	ThreadsConnected     int64   `json:"threads_connected"`
	ThreadsRunning       int64   `json:"threads_running"`
	QPS                  float64 `json:"qps"`
	SlowQueriesPerMin    float64 `json:"slow_queries_per_min"`
	BufferPoolHitPercent float64 `json:"buffer_pool_hit_percent"`
	LockWaitsPerMin      float64 `json:"lock_waits_per_min"`
	AbortedConnects      int64   `json:"aborted_connects"`
}

// RedisInfo 是 Redis 服务状态。
type RedisInfo struct {
	Status            string  `json:"status"`
	Keys              int64   `json:"keys"`
	OwnKeys           int64   `json:"own_keys"`
	OwnKeysCapped     bool    `json:"own_keys_capped"`
	Version           string  `json:"version"`
	UptimeSeconds     int64   `json:"uptime_seconds"`
	UsedMemoryMb      float64 `json:"used_memory_mb"`
	UsedMemoryRssMb   float64 `json:"used_memory_rss_mb"`
	MaxMemoryMb       float64 `json:"max_memory_mb"`
	MemoryUsedPercent float64 `json:"memory_used_percent"`
	ConnectedClients  int64   `json:"connected_clients"`
	BlockedClients    int64   `json:"blocked_clients"`
	OpsPerSec         float64 `json:"ops_per_sec"`
	HitRatePercent    float64 `json:"hit_rate_percent"`
	EvictedKeys       int64   `json:"evicted_keys"`
	ExpiredKeys       int64   `json:"expired_keys"`
	Role              string  `json:"role"`
}

// OpsInfo 是运营指标。
type OpsInfo struct {
	RedisCountsOk        bool  `json:"redis_counts_ok"`
	SQLOk                bool  `json:"sql_ok"`
	AdminOnline          int64 `json:"admin_online"`
	LockedAccounts       int64 `json:"locked_accounts"`
	RiskIPFail           int64 `json:"risk_ip_fail"`
	RiskIPUser           int64 `json:"risk_ip_user"`
	Capped               bool  `json:"capped"`
	CronEnabled          int64 `json:"cron_enabled"`
	CronFailedLastRun    int64 `json:"cron_failed_last_run"`
	CronFailures24h      int64 `json:"cron_failures_24h"`
	AuditTotal24h        int64 `json:"audit_total_24h"`
	AuditFailed24h       int64 `json:"audit_failed_24h"`
	AttachmentsTotal     int64 `json:"attachments_total"`
	AttachmentBytesTotal int64 `json:"attachment_bytes_total"`
	AttachmentsToday     int64 `json:"attachments_today"`
	AttachmentBytesToday int64 `json:"attachment_bytes_today"`
}

// TrendPoint 是监控趋势采样点。
type TrendPoint struct {
	At                int64    `json:"at"`
	HeapMb            float64  `json:"heap_mb"`
	Goroutines        int      `json:"goroutines"`
	ProcessCPUPercent *float64 `json:"process_cpu_percent"`
	QPS               float64  `json:"qps"`
	MemUsedPercent    float64  `json:"mem_used_percent"`
}

// Info 是 /monitor/info 响应。
type Info struct {
	ServerTime    int64                 `json:"server_time"`
	StartedAt     int64                 `json:"started_at"`
	UptimeSeconds int64                 `json:"uptime_seconds"`
	Health        Health                `json:"health"`
	App           AppInfo               `json:"app"`
	System        SystemInfo            `json:"system"`
	Runtime       RuntimeInfo           `json:"runtime"`
	DB            DBInfo                `json:"db"`
	MySQL         MySQLInfo             `json:"mysql"`
	Redis         RedisInfo             `json:"redis"`
	Traffic       observability.Traffic `json:"traffic"`
	Ops           OpsInfo               `json:"ops"`
	Trend         []TrendPoint          `json:"trend"`
}

// RedisKeyItem 是缓存键条目。
type RedisKeyItem struct {
	Key        string `json:"key"`
	Type       string `json:"type"`
	TTLSeconds int64  `json:"ttl_seconds"`
}

// RedisKeyList 是键扫描响应。
type RedisKeyList struct {
	Items []RedisKeyItem `json:"items"`
}

// RedisPreset 是业务前缀分布。
type RedisPreset struct {
	Pattern string `json:"pattern"`
	Count   int64  `json:"count"`
	Capped  bool   `json:"capped"`
}

// RedisOverview 是缓存总览响应。
type RedisOverview struct {
	TotalKeys int64         `json:"total_keys"`
	Presets   []RedisPreset `json:"presets"`
}

// SlowQuery 是当前 MySQL 进程列表中的慢查询。
type SlowQuery struct {
	ID      int64   `json:"id"`
	User    string  `json:"user"`
	Host    string  `json:"host"`
	DB      string  `json:"db"`
	Command string  `json:"command"`
	Time    float64 `json:"time"`
	State   string  `json:"state"`
	Info    string  `json:"info"`
}

// LogFile 是系统日志文件项。
type LogFile struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	ModTime    int64  `json:"mod_time"`
	Compressed bool   `json:"compressed"`
}

// LogTail 是日志尾部读取结果。
type LogTail struct {
	Name      string `json:"name"`
	Lines     int    `json:"lines"`
	Truncated bool   `json:"truncated"`
	Content   string `json:"content"`
}
