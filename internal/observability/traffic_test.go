package observability

import (
	"testing"
	"time"
)

func TestMetricsSnapshot(t *testing.T) {
	m := &Metrics{startedAt: time.Now(), perSecond: make(map[int64]int64)}
	m.StartRequest()
	m.FinishRequest("GET", "/a", 200, 10*time.Millisecond, "r1")
	m.StartRequest()
	m.FinishRequest("POST", "/b", 500, 600*time.Millisecond, "r2")
	snap := m.Snapshot()
	if snap.TotalRequests != 2 || snap.InFlight != 0 {
		t.Fatalf("counts: total=%d inflight=%d", snap.TotalRequests, snap.InFlight)
	}
	if snap.Status.S2xx != 1 || snap.Status.S5xx != 1 || snap.Status.ErrorRatePercent != 50 {
		t.Fatalf("status: %+v", snap.Status)
	}
	if snap.Latency.Samples != 2 {
		t.Fatalf("latency samples=%d", snap.Latency.Samples)
	}
	if len(snap.QPSPoints) != 60 {
		t.Fatalf("qps points=%d", len(snap.QPSPoints))
	}
	if len(snap.Slow) != 1 || snap.Slow[0].Path != "/b" {
		t.Fatalf("slow=%+v", snap.Slow)
	}
	if len(snap.Errors) != 1 || snap.Errors[0].Status != 500 {
		t.Fatalf("errors=%+v", snap.Errors)
	}
}
