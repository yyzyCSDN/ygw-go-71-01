package valve

import "testing"

func TestValveHandleClosed(t *testing.T) {
	controller := NewController()
	for index := 0; index < 3; index++ {
		session, err := controller.Open("zone-a")
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		if err := controller.Close(session); err != nil {
			t.Fatalf("close: %v", err)
		}
	}
	if open := controller.OpenCount(); open != 0 {
		t.Fatalf("leaked valve sessions: %d", open)
	}
}
