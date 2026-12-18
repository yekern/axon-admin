package monitor

import (
	"runtime"
	"sync"
	"time"
)

// hostCPUPercent 返回主机 CPU 使用率(0-100),平台不支持时返回 nil。
func hostCPUPercent() *float64 {
	return readHostCPUPercent()
}

var (
	procCPUMu    sync.Mutex
	procCPUState struct {
		valid      bool
		wall       time.Time
		cpuSeconds float64
	}
)

// processCPUPercent 返回当前进程 CPU 使用率,按 GOMAXPROCS 归一到 0-100。
func processCPUPercent() *float64 {
	cpuSeconds, ok := processCPUTimeSeconds()
	if !ok {
		return nil
	}
	now := time.Now()
	procCPUMu.Lock()
	defer procCPUMu.Unlock()
	if !procCPUState.valid {
		procCPUState.valid = true
		procCPUState.wall = now
		procCPUState.cpuSeconds = cpuSeconds
		pct := 0.0
		return &pct
	}
	deltaWall := now.Sub(procCPUState.wall).Seconds()
	deltaCPU := cpuSeconds - procCPUState.cpuSeconds
	procCPUState.wall = now
	procCPUState.cpuSeconds = cpuSeconds
	if deltaWall <= 0 || deltaCPU < 0 {
		pct := 0.0
		return &pct
	}
	procs := float64(runtime.GOMAXPROCS(0))
	if procs < 1 {
		procs = 1
	}
	pct := clampPercent(deltaCPU / deltaWall * 100 / procs)
	return &pct
}

func primeCPUSamplers() {
	primeHostCPU()
	primeProcessCPU()
}

func primeProcessCPU() {
	cpuSeconds, ok := processCPUTimeSeconds()
	if !ok {
		return
	}
	procCPUMu.Lock()
	defer procCPUMu.Unlock()
	if !procCPUState.valid {
		procCPUState.valid = true
		procCPUState.wall = time.Now()
		procCPUState.cpuSeconds = cpuSeconds
	}
}

func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// loadPercentFallback 在没有 CPU 时间差值可用时用 1 分钟负载估算。
func loadPercentFallback() *float64 {
	cores := float64(runtime.NumCPU())
	if cores < 1 {
		cores = 1
	}
	load1, _, _ := loadAverage()
	pct := clampPercent(load1 / cores * 100)
	return &pct
}
