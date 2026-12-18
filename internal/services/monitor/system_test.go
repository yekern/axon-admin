package monitor

import "testing"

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
