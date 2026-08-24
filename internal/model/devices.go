package model

type Devices struct {
	Fan      bool
	Pad      bool
	Light    bool
	Skylight bool
	Heater   bool
}

func (d Devices) Equal(other Devices) bool {
	return d.Fan == other.Fan &&
		d.Pad == other.Pad &&
		d.Light == other.Light &&
		d.Skylight == other.Skylight &&
		d.Heater == other.Heater
}

func (d Devices) ActiveCount() int {
	count := 0
	if d.Fan {
		count++
	}
	if d.Pad {
		count++
	}
	if d.Light {
		count++
	}
	if d.Skylight {
		count++
	}
	if d.Heater {
		count++
	}
	return count
}

func (d Devices) WithHeater(on bool) Devices {
	d.Heater = on
	return d
}

func (d Devices) WithFan(on bool) Devices {
	d.Fan = on
	return d
}
