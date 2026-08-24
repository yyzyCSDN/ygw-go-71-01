package climate

import (
	"fmt"
	"sync"

	"greenhouse/internal/model"
)

type DeviceDriver interface {
	StartFan(zoneID string) error
	StopFan(zoneID string) error
	StartPad(zoneID string) error
	StopPad(zoneID string) error
	SetLight(zoneID string, on bool) error
	SetSkylight(zoneID string, open bool) error
	SetHeater(zoneID string, on bool) error
}

type SimDriver struct {
	mu      sync.RWMutex
	devices map[string]model.Devices
	failing map[string]bool
}

func NewSimDriver() *SimDriver {
	return &SimDriver{
		devices: make(map[string]model.Devices),
		failing: make(map[string]bool),
	}
}

func (d *SimDriver) SetFailing(kind string, failing bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.failing[kind] = failing
}

func (d *SimDriver) fail(kind string) error {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.failing[kind] {
		return fmt.Errorf("device %s failed", kind)
	}
	return nil
}

func (d *SimDriver) StartFan(zoneID string) error {
	if err := d.fail("fan"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Fan = true
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) StopFan(zoneID string) error {
	if err := d.fail("fan"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Fan = false
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) StartPad(zoneID string) error {
	if err := d.fail("pad"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Pad = true
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) StopPad(zoneID string) error {
	if err := d.fail("pad"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Pad = false
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) SetLight(zoneID string, on bool) error {
	if err := d.fail("light"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Light = on
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) SetSkylight(zoneID string, open bool) error {
	if err := d.fail("skylight"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Skylight = open
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) SetHeater(zoneID string, on bool) error {
	if err := d.fail("heater"); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	devices := d.devices[zoneID]
	devices.Heater = on
	d.devices[zoneID] = devices
	return nil
}

func (d *SimDriver) State(zoneID string) model.Devices {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.devices[zoneID]
}
