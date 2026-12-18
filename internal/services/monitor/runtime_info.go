package monitor

import (
	"context"
	"errors"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/yekern/axon"

	"axon-admin/internal/models"
)

func collectRuntime() RuntimeInfo {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	limit := debug.SetMemoryLimit(-1)
	memLimitSet := limit > 0 && limit < (1<<62)
	memLimitMB := 0.0
	if memLimitSet {
		memLimitMB = float64(limit) / bytesPerMB
	}
	gcPercent := 100
	if raw := strings.TrimSpace(os.Getenv("GOGC")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			gcPercent = n
		}
	}
	rss := float64(ms.Sys) / bytesPerMB
	if runtime.GOOS == "linux" {
		if b, err := os.ReadFile("/proc/self/status"); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "VmRSS:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						if kb, err := strconv.ParseFloat(fields[1], 64); err == nil {
							rss = kb / 1024
						}
					}
				}
			}
		}
	}
	return RuntimeInfo{
		GoVersion: runtime.Version(), CPUNum: runtime.NumCPU(), GOMAXPROCS: runtime.GOMAXPROCS(0),
		GOMEMLIMITMb: memLimitMB, GOMEMLIMITSet: memLimitSet, GCPercent: gcPercent,
		Goroutines: runtime.NumGoroutine(),
		HeapMb:     float64(ms.HeapAlloc) / bytesPerMB, HeapSysMb: float64(ms.HeapSys) / bytesPerMB,
		HeapIdleMb: float64(ms.HeapIdle) / bytesPerMB, HeapReleasedMb: float64(ms.HeapReleased) / bytesPerMB,
		StackMb: float64(ms.StackInuse) / bytesPerMB, SysMb: float64(ms.Sys) / bytesPerMB,
		NextGcMb: float64(ms.NextGC) / bytesPerMB, RssMb: rss, ProcessCPUPercent: processCPUPercent(),
		AllocRateMbS: 0, GcNum: ms.NumGC, GcPauseMs: float64(ms.PauseTotalNs) / 1e6,
		GcCPUPercent: 0, SchedLatencyP99Ms: 0,
	}
}

func collectDBAndMySQL(ctx context.Context, app *axon.Application) (DBInfo, MySQLInfo) {
	dbInfo := DBInfo{Status: "error"}
	mysqlInfo := MySQLInfo{Status: "disabled"}
	if app == nil || app.DB() == nil {
		return dbInfo, mysqlInfo
	}
	if sqlDB, err := app.DB().DB(); err == nil && sqlDB != nil {
		stats := sqlDB.Stats()
		dbInfo = DBInfo{
			Status: "ok", PoolMax: stats.MaxOpenConnections, PoolOpen: stats.OpenConnections,
			PoolInUse: stats.InUse, PoolIdle: stats.Idle, WaitCount: stats.WaitCount,
			WaitDurationMs: float64(stats.WaitDuration.Microseconds()) / 1000.0,
			MaxIdleClosed:  stats.MaxIdleClosed, MaxLifetimeClosed: stats.MaxLifetimeClosed,
		}
	}
	cfg := app.Config()
	var driver string
	if cfg != nil {
		if conn, ok := cfg.Database.Connections[cfg.Database.Default]; ok {
			driver = strings.ToLower(strings.TrimSpace(conn.Driver))
		}
	}
	if driver != "mysql" {
		return dbInfo, mysqlInfo
	}
	qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var version string
	if err := app.DB().WithContext(qctx).Raw("SELECT VERSION()").Row().Scan(&version); err != nil {
		mysqlInfo.Status = "error"
		return dbInfo, mysqlInfo
	}
	mysqlInfo.Status = "ok"
	mysqlInfo.Ready = true
	mysqlInfo.Version = version
	statusVars := map[string]string{}
	rows, err := app.DB().WithContext(qctx).Raw("SHOW GLOBAL STATUS").Rows()
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k, v string
			if rows.Scan(&k, &v) == nil {
				statusVars[strings.ToLower(k)] = v
			}
		}
	}
	getInt := func(k string) int64 { n, _ := strconv.ParseInt(statusVars[k], 10, 64); return n }
	getFloat := func(k string) float64 { f, _ := strconv.ParseFloat(statusVars[k], 64); return f }
	mysqlInfo.UptimeSeconds = getInt("uptime")
	mysqlInfo.ThreadsConnected = getInt("threads_connected")
	mysqlInfo.ThreadsRunning = getInt("threads_running")
	mysqlInfo.AbortedConnects = getInt("aborted_connects")
	questions := getFloat("questions")
	slow := getFloat("slow_queries")
	if mysqlInfo.UptimeSeconds > 0 {
		mysqlInfo.QPS = questions / float64(mysqlInfo.UptimeSeconds)
		mysqlInfo.SlowQueriesPerMin = slow / float64(mysqlInfo.UptimeSeconds) * 60
		mysqlInfo.LockWaitsPerMin = getFloat("table_locks_waited") / float64(mysqlInfo.UptimeSeconds) * 60
	}
	readRequests := getFloat("innodb_buffer_pool_read_requests")
	diskReads := getFloat("innodb_buffer_pool_reads")
	if readRequests > 0 {
		hit := (1 - diskReads/readRequests) * 100
		if hit < 0 {
			hit = 0
		}
		if hit > 100 {
			hit = 100
		}
		mysqlInfo.BufferPoolHitPercent = hit
	}
	return dbInfo, mysqlInfo
}

func parseRedisInfo(raw string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.IndexByte(line, ':'); idx > 0 {
			out[line[:idx]] = line[idx+1:]
		}
	}
	return out
}

func (s *Service) collectRedis(ctx context.Context) RedisInfo {
	info := RedisInfo{Status: "disabled"}
	client := s.app.Redis()
	cfg := s.app.Config()
	if client == nil || (cfg != nil && !cfg.Redis.IsEnabled()) {
		if cfg != nil && cfg.Redis.IsEnabled() {
			info.Status = "error"
		}
		return info
	}
	qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	raw, err := client.Info(qctx).Result()
	if err != nil {
		info.Status = "error"
		return info
	}
	info.Status = "ok"
	m := parseRedisInfo(raw)
	info.Version = m["redis_version"]
	info.Role = m["role"]
	info.UptimeSeconds = parseInt64(m["uptime_in_seconds"])
	info.UsedMemoryMb = parseFloat(m["used_memory"]) / bytesPerMB
	info.UsedMemoryRssMb = parseFloat(m["used_memory_rss"]) / bytesPerMB
	info.MaxMemoryMb = parseFloat(m["maxmemory"]) / bytesPerMB
	if info.MaxMemoryMb > 0 {
		info.MemoryUsedPercent = info.UsedMemoryMb * 100 / info.MaxMemoryMb
	}
	info.ConnectedClients = parseInt64(m["connected_clients"])
	info.BlockedClients = parseInt64(m["blocked_clients"])
	info.OpsPerSec = parseFloat(m["instantaneous_ops_per_sec"])
	hits := parseFloat(m["keyspace_hits"])
	misses := parseFloat(m["keyspace_misses"])
	if hits+misses > 0 {
		info.HitRatePercent = hits * 100 / (hits + misses)
	}
	info.EvictedKeys = parseInt64(m["evicted_keys"])
	info.ExpiredKeys = parseInt64(m["expired_keys"])
	if n, err := client.DBSize(qctx).Result(); err == nil {
		info.Keys = n
	}
	if keys, capped, err := scanKeys(qctx, client, redisCachePrefix+"*", 1000); err == nil {
		info.OwnKeys = int64(len(keys))
		info.OwnKeysCapped = capped
	}
	return info
}

func (s *Service) collectOps(ctx context.Context, dbOK, redisOK bool) OpsInfo {
	ops := OpsInfo{SQLOk: dbOK, RedisCountsOk: false}
	if redisOK && s.app.Redis() != nil {
		qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		keysOnline, capped, err := scanKeys(qctx, s.app.Redis(), redisCachePrefix+"admin:online:*", 1000)
		if err == nil {
			ops.RedisCountsOk = true
			ops.AdminOnline = int64(len(keysOnline))
			ops.Capped = capped
			locked, _, lerr := scanKeys(qctx, s.app.Redis(), redisCachePrefix+"admin:login:lock:*", 1000)
			if lerr == nil {
				ops.LockedAccounts = int64(len(locked))
			}
		}
		cancel()
	}
	db := s.app.DB()
	if db == nil {
		return ops
	}
	qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	since := time.Now().Add(-24 * time.Hour)
	_ = db.WithContext(qctx).Model(&models.AdminAuditLog{}).Where("created_at >= ?", since).Count(&ops.AuditTotal24h).Error
	_ = db.WithContext(qctx).Model(&models.AdminAuditLog{}).Where("created_at >= ? AND success = ?", since, "N").Count(&ops.AuditFailed24h).Error
	_ = db.WithContext(qctx).Model(&models.AdminCronTask{}).Where("status = ?", models.AdminStatusEnabled).Count(&ops.CronEnabled).Error
	_ = db.WithContext(qctx).Model(&models.AdminCronTask{}).Where("last_result = ?", "fail").Count(&ops.CronFailedLastRun).Error
	_ = db.WithContext(qctx).Model(&models.AdminCronLog{}).Where("started_at >= ? AND status = ?", since.Unix(), "fail").Count(&ops.CronFailures24h).Error
	_ = db.WithContext(qctx).Model(&models.SysAttachment{}).Count(&ops.AttachmentsTotal).Error
	_ = db.WithContext(qctx).Model(&models.SysAttachment{}).Select("COALESCE(SUM(size), 0)").Scan(&ops.AttachmentBytesTotal).Error
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	_ = db.WithContext(qctx).Model(&models.SysAttachment{}).Where("created_at >= ?", todayStart).Count(&ops.AttachmentsToday).Error
	_ = db.WithContext(qctx).Model(&models.SysAttachment{}).Where("created_at >= ?", todayStart).Select("COALESCE(SUM(size), 0)").Scan(&ops.AttachmentBytesToday).Error
	return ops
}

func parseInt64(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}

func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

var _ = errors.Is
