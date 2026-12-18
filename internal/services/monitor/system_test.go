package monitor

import "testing"

func TestParseCPUUsage(t *testing.T) {
	total, idle, ok := parseProcStatCPU("cpu  100 20 30 800 50 10 5 0 0 0")
	if !ok || total != 1015 || idle != 850 {
		t.Fatalf("parseProcStatCPU = total:%d idle:%d ok:%v", total, idle, ok)
	}
	pct, ok := parseTopCPUUsage("CPU usage: 10.50% user, 20.25% sys, 69.25% idle")
	if !ok || pct < 30.74 || pct > 30.76 {
		t.Fatalf("parseTopCPUUsage = %v %v", pct, ok)
	}
}

func TestParseRedisInfoAndSize(t *testing.T) {
	m := parseRedisInfo("# Server\r\nredis_version:7.2.4\r\nuptime_in_seconds:3600\r\nused_memory:1048576\r\n# Stats\r\nkeyspace_hits:3\r\nkeyspace_misses:1\r\n")
	if m["redis_version"] != "7.2.4" || parseInt64(m["uptime_in_seconds"]) != 3600 {
		t.Fatalf("redis info parse: %#v", m)
	}
	if parseFloat(m["used_memory"])/bytesPerMB != 1 {
		t.Fatalf("used_memory parse: %#v", m["used_memory"])
	}
	if got := parseSizeMB("1024.00M"); got != 1024 {
		t.Fatalf("parseSizeMB 1024M = %v", got)
	}
	if got := parseSizeMB("2.00G"); got != 2048 {
		t.Fatalf("parseSizeMB 2G = %v", got)
	}
	if got := thresholdStatus(90, 85, 95); got != "warn" {
		t.Fatalf("threshold warn = %q", got)
	}
	if got := thresholdStatus(96, 85, 95); got != "error" {
		t.Fatalf("threshold error = %q", got)
	}
}
