package model

import "time"

type CropPlan struct {
	ZoneID         string
	Crop           string
	MoistureTarget float64
	EvapFactor     float64
	VolumePerM2    float64
	IntervalHours  int
	Version        uint64
	UpdatedAt      time.Time
}

func (p CropPlan) Validate() error {
	if p.ZoneID == "" || p.Crop == "" {
		return ErrInvalidCrop
	}
	if p.MoistureTarget <= 0 || p.VolumePerM2 <= 0 {
		return ErrInvalidCrop
	}
	if p.EvapFactor <= 0 || p.EvapFactor > 3 {
		return ErrInvalidFactor
	}
	if p.IntervalHours <= 0 {
		return ErrInvalidCrop
	}
	return nil
}

func (p CropPlan) WithVersion(version uint64, now time.Time) CropPlan {
	p.Version = version
	p.UpdatedAt = now
	return p
}
