package sensor

import (
	"testing"

	"greenhouse/internal/climate"
	"greenhouse/internal/model"
)

func TestEmptySensorNoNilPanic(t *testing.T) {
	sens := NewSensor(0)
	sens.Bind("zone-a", "sensor-a")
	driver := climate.NewSimDriver()
	controller := climate.NewController(driver, sens)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))
	if _, err := controller.Evaluate("zone-a"); err == nil {
		t.Fatal("empty sensor read did not surface an error")
	}
}
