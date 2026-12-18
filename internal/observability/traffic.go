// Package observability 提供请求流量采集。
package observability

import (
	"sort"
	"sync"
	"time"
)

// RequestSample 是慢请求/错误请求样本。
type RequestSample struct {
	Time       int64   `json:"time"`
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	Status     int     `json:"status"`
	DurationMs float64 `json:"duration_ms"`
	RequestId  string  `json:"request_id"`
}

// StatusStat 是状态码分布。
type StatusStat struct {
	S2xx             int64   `json:"s2xx"`
	S3xx             int64   `json:"s3xx"`
	S4xx             int64   `json:"s4xx"`
	S5xx             int64   `json:"s5xx"`
	ErrorRatePercent float64 `json:"error_rate_percent"`
}

// LatencyStat 是延迟分位。
type LatencyStat struct {
	Samples int     `json:"samples"`
	P50Ms   float64 `json:"p50_ms"`
	P95Ms   float64 `json:"p95_ms"`
	P99Ms   float64 `json:"p99_ms"`
}

// QPSPoint 是每秒请求点。
type QPSPoint struct {
	Second int64 `json:"second"`
	Count  int64 `json:"count"`
}

// Traffic 是 /monitor/info 的流量快照。
type Traffic struct {
	UptimeSeconds int64           `json:"uptime_seconds"`
	TotalRequests int64           `json:"total_requests"`
	InFlight      int64           `json:"in_flight"`
	QPS           float64         `json:"qps"`
	WindowSeconds int             `json:"window_seconds"`
	Status        StatusStat      `json:"status"`
	Latency       LatencyStat     `json:"latency"`
	QPSPoints     []QPSPoint      `json:"qps_points"`
	Slow          []RequestSample `json:"slow"`
	Errors        []RequestSample `json:"errors"`
}

// Metrics 是进程内请求流量指标采集器。
type Metrics struct {
	mu        sync.Mutex
	startedAt time.Time
	total     int64
	inFlight  int64
	perSecond map[int64]int64
	s2xx      int64
	s3xx      int64
	s4xx      int64
	s5xx      int64
	latencies []float64
	slow      []RequestSample
	errors    []RequestSample
}

var defaultMetrics = &Metrics{
	startedAt: time.Now(),
	perSecond: make(map[int64]int64),
}

// Global 返回进程内全局指标采集器。
func Global() *Metrics { return defaultMetrics }

// StartRequest 记录请求进入。
func (m *Metrics) StartRequest() {
	m.mu.Lock()
	m.inFlight++
	m.mu.Unlock()
}

// FinishRequest 记录请求完成。
func (m *Metrics) FinishRequest(method, path string, status int, duration time.Duration, requestID string) {
	now := time.Now()
	ms := float64(duration.Microseconds()) / 1000.0
	sec := now.Unix()
	sample := RequestSample{
		Time: now.Unix(), Method: method, Path: path, Status: status, DurationMs: ms, RequestId: requestID,
	}
	m.mu.Lock()
	if m.inFlight > 0 {
		m.inFlight--
	}
	m.total++
	m.perSecond[sec]++
	for k := range m.perSecond {
		if sec-k > 120 {
			delete(m.perSecond, k)
		}
	}
	switch {
	case status >= 500:
		m.s5xx++
		m.errors = appendCapped(m.errors, sample, 20)
	case status >= 400:
		m.s4xx++
	case status >= 300:
		m.s3xx++
	default:
		m.s2xx++
	}
	m.latencies = append(m.latencies, ms)
	if len(m.latencies) > 4096 {
		m.latencies = m.latencies[len(m.latencies)-2048:]
	}
	if ms >= 500 {
		m.slow = appendCapped(m.slow, sample, 20)
	}
	m.mu.Unlock()
}

func appendCapped[T any](items []T, item T, capN int) []T {
	items = append(items, item)
	if len(items) > capN {
		items = items[len(items)-capN:]
	}
	return items
}

// Snapshot 返回当前流量指标副本。
func (m *Metrics) Snapshot() Traffic {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	window := 60
	points := make([]QPSPoint, 0, window)
	var windowTotal int64
	for i := window - 1; i >= 0; i-- {
		sec := now.Unix() - int64(i)
		c := m.perSecond[sec]
		windowTotal += c
		points = append(points, QPSPoint{Second: sec, Count: c})
	}
	currentQPS := float64(m.perSecond[now.Unix()])
	if currentQPS == 0 && windowTotal > 0 {
		currentQPS = float64(windowTotal) / float64(window)
	}
	status := StatusStat{S2xx: m.s2xx, S3xx: m.s3xx, S4xx: m.s4xx, S5xx: m.s5xx}
	if m.total > 0 {
		status.ErrorRatePercent = float64(m.s5xx) * 100 / float64(m.total)
	}
	lat := LatencyStat{Samples: len(m.latencies)}
	if len(m.latencies) > 0 {
		vals := append([]float64(nil), m.latencies...)
		sort.Float64s(vals)
		lat.P50Ms = percentile(vals, 0.50)
		lat.P95Ms = percentile(vals, 0.95)
		lat.P99Ms = percentile(vals, 0.99)
	}
	return Traffic{
		UptimeSeconds: int64(now.Sub(m.startedAt).Seconds()),
		TotalRequests: m.total,
		InFlight:      m.inFlight,
		QPS:           currentQPS,
		WindowSeconds: window,
		Status:        status,
		Latency:       lat,
		QPSPoints:     points,
		Slow:          append([]RequestSample(nil), m.slow...),
		Errors:        append([]RequestSample(nil), m.errors...),
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
