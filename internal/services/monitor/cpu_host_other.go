//go:build !linux && !darwin

package monitor

func primeHostCPU() {}

func readHostCPUPercent() *float64 { return nil }
