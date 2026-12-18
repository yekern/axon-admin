//go:build !linux && !darwin

package monitor

func processCPUTimeSeconds() (float64, bool) { return 0, false }
