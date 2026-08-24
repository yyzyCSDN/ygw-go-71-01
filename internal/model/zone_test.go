package model

import "testing"

func TestZoneValidate(t *testing.T) {
	zone := NewZone("zone-a", "东区", 1200)
	if err := zone.Validate(); err != nil {
		t.Fatalf("valid zone rejected: %v", err)
	}
	invalid := NewZone("", "东区", 1200)
	if err := invalid.Validate(); err == nil {
		t.Fatal("empty zone id accepted")
	}
	zeroArea := NewZone("zone-a", "东区", 0)
	if err := zeroArea.Validate(); err == nil {
		t.Fatal("zero area accepted")
	}
}
