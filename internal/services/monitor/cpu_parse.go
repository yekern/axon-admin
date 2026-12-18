package monitor

import (
	"regexp"
	"strconv"
	"strings"
)

// parseProcStatCPU 解析 /proc/stat 的 cpu 汇总行,返回总 tick 与空闲 tick。
func parseProcStatCPU(line string) (total, idle uint64, ok bool) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, false
	}
	// user nice system idle iowait irq softirq steal(guest 已包含在 user/nice 中)
	limit := min(len(fields), 9)
	for i := 1; i < limit; i++ {
		v, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return 0, 0, false
		}
		total += v
		if i == 4 || i == 5 {
			idle += v
		}
	}
	return total, idle, true
}

var topCPUUsageRe = regexp.MustCompile(`(?i)CPU usage:\s*([0-9.]+)%\s*user,\s*([0-9.]+)%\s*sys,\s*([0-9.]+)%\s*idle`)

// parseTopCPUUsage 解析 macOS top 输出的 CPU 使用率。
func parseTopCPUUsage(out string) (float64, bool) {
	m := topCPUUsageRe.FindStringSubmatch(out)
	if len(m) != 4 {
		return 0, false
	}
	user, err1 := strconv.ParseFloat(m[1], 64)
	sys, err2 := strconv.ParseFloat(m[2], 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return clampPercent(user + sys), true
}
