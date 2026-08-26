package valve

import (
	"testing"

	"greenhouse/internal/model"
)

func TestOpenSetsState(t *testing.T) {
	controller := NewController()
	session, err := controller.Open("zone-a")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if session.ZoneID != "zone-a" {
		t.Fatalf("session zone = %s", session.ZoneID)
	}
	state, ok := controller.State("zone-a")
	if !ok {
		t.Fatal("valve state missing")
	}
	if !state.Open {
		t.Fatal("valve should be open")
	}
}

func TestApplyWritebackFresh(t *testing.T) {
	controller := NewController()
	if _, err := controller.Open("zone-a"); err != nil {
		t.Fatalf("open: %v", err)
	}
	snapshot := controller.Capture()
	state, ok := snapshot["zone-a"]
	if !ok {
		t.Fatal("snapshot missing zone")
	}
	if err := controller.ApplyWriteback(Writeback{ZoneID: "zone-a", Snapshot: state, Table: snapshot}); err != nil {
		t.Fatalf("writeback: %v", err)
	}
	got, ok := controller.State("zone-a")
	if !ok || !got.Open {
		t.Fatalf("valve lost after writeback: %+v", got)
	}
}

func TestWritebackDoneHappy(t *testing.T) {
	controller := NewController()
	record := model.IrrigationRecord{ID: "irr-1", ZoneID: "zone-a", Status: "done"}
	if err := controller.WritebackDone("zone-a", record); err != nil {
		t.Fatalf("writeback done: %v", err)
	}
	command, ok := controller.LastDone("zone-a")
	if !ok || !command.Done() {
		t.Fatalf("done command missing: %+v", command)
	}
}
