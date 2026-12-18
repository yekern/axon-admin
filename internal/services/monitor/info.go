// Package monitor 提供运行信息、Redis 缓存、MySQL 慢查询与系统日志运维接口。
package monitor

import (
	"context"
	"net"
	"strconv"
	"time"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/observability"
)

// Info 汇总运行信息。
func (s *Service) Info(ctx context.Context, identity *support.Identity) (*Info, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	cfg := s.app.Config()
	sys := collectSystem()
	rt := collectRuntime()
	dbInfo, mysqlInfo := collectDBAndMySQL(ctx, s.app)
	redisInfo := s.collectRedis(ctx)
	traffic := observability.Global().Snapshot()
	ops := s.collectOps(ctx, dbInfo.Status == "ok", redisInfo.Status == "ok")
	now := time.Now()
	var dbConn = cfg.Database.Connections[cfg.Database.Default]
	dbAddr := ""
	if dbConn.Host != "" {
		dbAddr = net.JoinHostPort(dbConn.Host, strconv.Itoa(dbConn.Port))
	}
	appInfo := AppInfo{
		Name: s.app.Name(), Version: s.app.Version(), Roles: "admin", Mode: cfg.App.Env,
		ListenAddr: net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)),
		APIDocs:    cfg.APIDocs.Enabled, DBAddr: dbAddr, DBName: dbConn.Database,
		RedisAddr: cfg.Redis.Addr, RedisDB: cfg.Redis.DB, RedisKeyPrefix: redisCachePrefix,
	}
	checks := buildHealthChecks(dbInfo, redisInfo, sys, rt, traffic)
	healthStatus := "ok"
	for _, c := range checks {
		if c.Status == "error" {
			healthStatus = "error"
			break
		}
		if c.Status == "warn" && healthStatus == "ok" {
			healthStatus = "warn"
		}
	}
	trend := s.appendTrend(now, rt, traffic, sys)
	return &Info{
		ServerTime: now.Unix(), StartedAt: s.startedAt.Unix(), UptimeSeconds: int64(now.Sub(s.startedAt).Seconds()),
		Health: Health{Status: healthStatus, Checks: checks},
		App:    appInfo, System: sys, Runtime: rt, DB: dbInfo, MySQL: mysqlInfo, Redis: redisInfo,
		Traffic: traffic, Ops: ops, Trend: trend,
	}, nil
}

func buildHealthChecks(db DBInfo, redis RedisInfo, sys SystemInfo, rt RuntimeInfo, traffic observability.Traffic) []HealthCheck {
	dbStatus := "ok"
	if db.Status != "ok" {
		dbStatus = "error"
	}
	redisStatus := "ok"
	switch redis.Status {
	case "ok":
		redisStatus = "ok"
	case "disabled":
		redisStatus = "warn"
	default:
		redisStatus = "error"
	}
	diskMax := 0.0
	for _, d := range sys.Disks {
		if d.UsedPercent > diskMax {
			diskMax = d.UsedPercent
		}
	}
	poolPct := 0.0
	if db.PoolMax > 0 {
		poolPct = float64(db.PoolInUse) * 100 / float64(db.PoolMax)
	}
	heapPct := 0.0
	if rt.GOMEMLIMITSet && rt.GOMEMLIMITMb > 0 {
		heapPct = rt.HeapMb * 100 / rt.GOMEMLIMITMb
	}
	return []HealthCheck{
		{Key: "db", Status: dbStatus, Value: 0},
		{Key: "redis", Status: redisStatus, Value: 0},
		{Key: "memory", Status: thresholdStatus(sys.MemUsedPercent, 85, 95), Value: sys.MemUsedPercent},
		{Key: "disk", Status: thresholdStatus(diskMax, 85, 95), Value: diskMax},
		{Key: "heap", Status: thresholdStatus(heapPct, 85, 95), Value: heapPct},
		{Key: "pool", Status: thresholdStatus(poolPct, 85, 95), Value: poolPct},
		{Key: "http5xx", Status: thresholdStatus(traffic.Status.ErrorRatePercent, 1, 5), Value: traffic.Status.ErrorRatePercent},
	}
}

func thresholdStatus(v, warn, err float64) string {
	if v >= err {
		return "error"
	}
	if v >= warn {
		return "warn"
	}
	return "ok"
}

func (s *Service) appendTrend(now time.Time, rt RuntimeInfo, traffic observability.Traffic, sys SystemInfo) []TrendPoint {
	s.mu.Lock()
	defer s.mu.Unlock()
	sec := now.Unix()
	if len(s.trend) == 0 || sec-s.trend[len(s.trend)-1].At >= 10 {
		s.trend = append(s.trend, TrendPoint{
			At: sec, HeapMb: rt.HeapMb, Goroutines: rt.Goroutines, ProcessCPUPercent: rt.ProcessCPUPercent,
			QPS: traffic.QPS, MemUsedPercent: sys.MemUsedPercent,
		})
		if len(s.trend) > 60 {
			s.trend = s.trend[len(s.trend)-60:]
		}
	}
	return append([]TrendPoint(nil), s.trend...)
}
