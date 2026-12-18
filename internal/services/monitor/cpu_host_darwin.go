//go:build darwin

package monitor

import (
	"os/exec"
	"sync"
	"time"
)

var (
	darwinCPUMu    sync.Mutex
	darwinCPUState struct {
		at    time.Time
		value *float64
	}
)

func primeHostCPU() {}

func readHostCPUPercent() *float64 {
	darwinCPUMu.Lock()
	if darwinCPUState.value != nil && time.Since(darwinCPUState.at) < 2*time.Second {
		v := *darwinCPUState.value
		darwinCPUMu.Unlock()
		return &v
	}
	darwinCPUMu.Unlock()

	out, err := exec.Command("/usr/bin/top", "-l", "1", "-n", "0").Output()
	if err != nil {
		return nil
	}
	pct, ok := parseTopCPUUsage(string(out))
	if !ok {
		return nil
	}
	darwinCPUMu.Lock()
	darwinCPUState.at = time.Now()
	darwinCPUState.value = &pct
	darwinCPUMu.Unlock()
	v := pct
	return &v
}
