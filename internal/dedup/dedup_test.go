package dedup

import (
	"testing"
	"time"
)

func TestDedupKeyAndMark(t *testing.T) {
	key := Key("zone-a", "irrigate", "v1")
	other := Key("zone-a", "irrigate", "v2")
	if key == 0 || key == other {
		t.Fatalf("keys not distinct: %d %d", key, other)
	}
	deduper := New(time.Hour)
	now := time.Now().UTC()
	if deduper.Seen(key, now) {
		t.Fatal("fresh key reported seen")
	}
	deduper.Mark(key, now)
	if !deduper.Seen(key, now.Add(time.Minute)) {
		t.Fatal("marked key not seen")
	}
	deduper.Clear(key)
	if deduper.Seen(key, now.Add(2*time.Minute)) {
		t.Fatal("cleared key still seen")
	}
}

func TestDedupWindowExpiry(t *testing.T) {
	deduper := New(time.Minute)
	key := Key("zone-a", "fan_on", "1")
	now := time.Now().UTC()
	deduper.Mark(key, now)
	if deduper.Seen(key, now.Add(2*time.Minute)) {
		t.Fatal("expired key still seen")
	}
}

func TestCommandGate(t *testing.T) {
	gate := NewCommandGate()
	now := time.Now().UTC()
	if gate.DoneWithin("zone-a", time.Hour, now) {
		t.Fatal("fresh zone reported done")
	}
	gate.MarkDone("zone-a", now)
	if !gate.DoneWithin("zone-a", time.Hour, now.Add(time.Minute)) {
		t.Fatal("done zone not reported")
	}
	gate.Clear("zone-a")
	if gate.DoneWithin("zone-a", time.Hour, now.Add(2*time.Minute)) {
		t.Fatal("cleared zone still done")
	}
}
