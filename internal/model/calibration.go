package model

import "time"

type Calibration struct {
	SensorID     string
	Slope        float64
	Offset       float64
	CalibratedAt time.Time
	Version      uint64
}

func (c Calibration) Apply(raw float64) float64 {
	return raw*c.Slope + c.Offset
}

func (c Calibration) Validate() error {
	if c.SensorID == "" {
		return ErrUnknownSensor
	}
	if c.Slope <= 0 || c.Slope > 5 {
		return ErrInvalidFactor
	}
	if c.Offset < -50 || c.Offset > 50 {
		return ErrInvalidFactor
	}
	return nil
}

func (c Calibration) NewerThan(other Calibration) bool {
	return c.Version > other.Version
}
