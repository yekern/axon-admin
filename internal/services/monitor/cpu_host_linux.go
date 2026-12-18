//go:build linux

package monitor

import (
	"os"
	"strings"
	"sync"
)

type linuxCPUSample struct {
	total uint64
	idle  uint64
}

var (
	linuxCPUMu    sync.Mutex
	linuxCPUState struct {
		valid bool
		last  linuxCPUSample
	}
)

func readLinuxCPUSample() (linuxCPUSample, bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return linuxCPUSample{}, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "cpu ") {
			total, idle, ok := parseProcStatCPU(line)
			if !ok {
				return linuxCPUSample{}, false
			}
			return linuxCPUSample{total: total, idle: idle}, true
		}
	}
	return linuxCPUSample{}, false
}

func primeHostCPU() {
	cur, ok := readLinuxCPUSample()
	if !ok {
		return
	}
	linuxCPUMu.Lock()
	defer linuxCPUMu.Unlock()
	if !linuxCPUState.valid {
		linuxCPUState.valid = true
		linuxCPUState.last = cur
	}
}

func readHostCPUPercent() *float64 {
	cur, ok := readLinuxCPUSample()
	if !ok {
		return nil
	}
	linuxCPUMu.Lock()
	defer linuxCPUMu.Unlock()
	if !linuxCPUState.valid {
		linuxCPUState.valid = true
		linuxCPUState.last = cur
		return loadPercentFallback()
	}
	prev := linuxCPUState.last
	linuxCPUState.last = cur
	deltaTotal := cur.total - prev.total
	if deltaTotal == 0 {
		return loadPercentFallback()
	}
	deltaIdle := cur.idle - prev.idle
	pct := clampPercent(float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100)
	return &pct
}
