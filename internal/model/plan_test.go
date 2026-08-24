package model

import "testing"

func TestCropPlanValidate(t *testing.T) {
	plan := CropPlan{
		ZoneID:         "zone-a",
		Crop:           "tomato",
		MoistureTarget: 55,
		EvapFactor:     1.0,
		VolumePerM2:    3.5,
		IntervalHours:  8,
		Version:        1,
	}
	if err := plan.Validate(); err != nil {
		t.Fatalf("valid plan rejected: %v", err)
	}
	plan.Crop = ""
	if err := plan.Validate(); err == nil {
		t.Fatal("empty crop accepted")
	}
	plan.Crop = "tomato"
	plan.VolumePerM2 = 0
	if err := plan.Validate(); err == nil {
		t.Fatal("zero volume accepted")
	}
}

func TestCalibrationApply(t *testing.T) {
	calibration := Calibration{SensorID: "sensor-a", Slope: 2, Offset: 1, Version: 3}
	if got := calibration.Apply(10); got != 21 {
		t.Fatalf("apply = %v, want 21", got)
	}
	if err := calibration.Validate(); err != nil {
		t.Fatalf("valid calibration rejected: %v", err)
	}
	calibration.Slope = -1
	if err := calibration.Validate(); err == nil {
		t.Fatal("negative slope accepted")
	}
}
