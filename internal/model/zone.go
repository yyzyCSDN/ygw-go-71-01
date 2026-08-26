package model

type Zone struct {
	ID             string
	Name           string
	AreaM2         float64
	Crop           string
	MoistureTarget float64
	EvapFactor     float64
	Enabled        bool
}

func NewZone(id, name string, area float64) Zone {
	return Zone{ID: id, Name: name, AreaM2: area, EvapFactor: 1.0, Enabled: true}
}

func (z Zone) WithCrop(crop string, moisture float64) Zone {
	z.Crop = crop
	z.MoistureTarget = moisture
	return z
}

func (z Zone) Validate() error {
	if z.ID == "" {
		return ErrZoneRequired
	}
	if z.AreaM2 <= 0 {
		return ErrInvalidArea
	}
	if z.EvapFactor <= 0 || z.EvapFactor > 3 {
		return ErrInvalidFactor
	}
	return nil
}
