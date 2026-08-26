package climate

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"greenhouse/internal/model"
)

type ReadingSource interface {
	Read(zoneID string) (*model.Reading, error)
}

type Controller struct {
	mu       sync.RWMutex
	season   model.Season
	profiles map[model.Season]model.SeasonProfile
	driver   DeviceDriver
	states   *stateTable
	source   ReadingSource
	calib    map[string]model.Calibration
	zones    map[string]model.Zone
}

func NewController(driver DeviceDriver, source ReadingSource) *Controller {
	return &Controller{
		season:   model.SeasonSpring,
		profiles: model.DefaultProfiles(),
		driver:   driver,
		states:   newStateTable(),
		source:   source,
		calib:    make(map[string]model.Calibration),
		zones:    make(map[string]model.Zone),
	}
}

func (c *Controller) BindZone(zone model.Zone) error {
	if err := zone.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.zones[zone.ID] = zone
	return nil
}

func (c *Controller) OnCalibration(entry model.Calibration) error {
	if entry.SensorID == "" {
		return model.ErrUnknownSensor
	}
	if entry.Slope <= 0 || entry.Slope > 5 || entry.Offset < -50 || entry.Offset > 50 {
		return model.ErrInvalidFactor
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.calib[entry.SensorID]
	if ok && !entry.NewerThan(current) {
		return fmt.Errorf("stale calibration version %d: %w", entry.Version, model.ErrVersionConflict)
	}
	c.calib[entry.SensorID] = entry
	return nil
}

func (c *Controller) Calibration(sensorID string) (model.Calibration, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.calib[sensorID]
	return entry, ok
}

func (c *Controller) Season() model.Season {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.season
}

func (c *Controller) SetSeason(season model.Season) error {
	profile, ok := c.profiles[season]
	if !ok {
		return model.ErrInvalidSeason
	}
	c.mu.Lock()
	previous := c.season
	c.season = season
	zoneIDs := make([]string, 0, len(c.zones))
	for zoneID := range c.zones {
		zoneIDs = append(zoneIDs, zoneID)
	}
	sort.Strings(zoneIDs)
	c.mu.Unlock()
	for _, zoneID := range zoneIDs {
		if err := c.RefreshZone(zoneID); err != nil {
			c.mu.Lock()
			c.season = previous
			c.mu.Unlock()
			return fmt.Errorf("refresh zone %s for season %s: %w", zoneID, season, err)
		}
	}
	_ = profile
	return nil
}

func (c *Controller) RefreshZone(zoneID string) error {
	devices, err := c.Evaluate(zoneID)
	if err != nil {
		return err
	}
	return c.Apply(zoneID, devices)
}

func (c *Controller) Evaluate(zoneID string) (model.Devices, error) {
	reading, err := c.source.Read(zoneID)
	if err != nil {
		return model.Devices{}, fmt.Errorf("read %s: %w", zoneID, err)
	}
	if reading == nil {
		return model.Devices{}, model.ErrNoReading
	}
	if reading.ZoneID != zoneID {
		return model.Devices{}, fmt.Errorf("reading zone mismatch %s != %s", reading.ZoneID, zoneID)
	}
	if reading.CalibVersion == 0 {
		return model.Devices{}, model.ErrStaleReading
	}
	if reading.TakenAt.IsZero() {
		return model.Devices{}, model.ErrStaleReading
	}
	if !isFiniteValue(reading.TempC) || !isFiniteValue(reading.HumidityPct) {
		return model.Devices{}, model.ErrNoReading
	}
	c.mu.RLock()
	profile, ok := c.profiles[c.season]
	if !ok {
		c.mu.RUnlock()
		return model.Devices{}, model.ErrInvalidSeason
	}
	state, hasState := c.states.Get(zoneID)
	c.mu.RUnlock()
	current := model.Devices{}
	if hasState {
		current = state.Devices
	}
	return c.decide(profile, *reading, current), nil
}

func (c *Controller) Apply(zoneID string, next model.Devices) error {
	state, hasState := c.states.Get(zoneID)
	if hasState && state.Devices.Equal(next) {
		return nil
	}
	var failures []error
	if next.Fan {
		if err := c.driver.StartFan(zoneID); err != nil {
			failures = append(failures, fmt.Errorf("fan: %w", err))
		}
	} else if err := c.driver.StopFan(zoneID); err != nil {
		failures = append(failures, fmt.Errorf("fan stop: %w", err))
	}
	if next.Pad {
		if err := c.driver.StartPad(zoneID); err != nil {
			failures = append(failures, fmt.Errorf("pad: %w", err))
		}
	} else if err := c.driver.StopPad(zoneID); err != nil {
		failures = append(failures, fmt.Errorf("pad stop: %w", err))
	}
	if err := c.driver.SetLight(zoneID, next.Light); err != nil {
		failures = append(failures, fmt.Errorf("light: %w", err))
	}
	if err := c.driver.SetSkylight(zoneID, next.Skylight); err != nil {
		failures = append(failures, fmt.Errorf("skylight: %w", err))
	}
	if err := c.driver.SetHeater(zoneID, next.Heater); err != nil {
		failures = append(failures, fmt.Errorf("heater: %w", err))
	}
	state = ZoneState{
		ZoneID:      zoneID,
		Season:      c.Season(),
		Devices:     next,
		Degraded:    len(failures) > 0,
		LastTemp:    c.lastTemp(zoneID),
		LastHumidity: c.lastHumidity(zoneID),
	}
	if state.Degraded {
		state.Mode = "degraded"
		c.states.Put(state)
		return fmt.Errorf("apply %s: %d device failures", zoneID, len(failures))
	}
	state.Mode = c.modeFor(next)
	c.states.Put(state)
	return nil
}

func (c *Controller) decide(profile model.SeasonProfile, reading model.Reading, current model.Devices) model.Devices {
	out := current.WithHeater(profile.NeedHeating(reading.TempC))
	needCool := profile.NeedCooling(reading.TempC)
	needVent := profile.NeedVentilation(reading.HumidityPct)
	if needCool || needVent {
		out = out.WithFan(true)
		out.Pad = needCool
		out.Skylight = profile.Ventilation
	} else {
		out = out.WithFan(false)
		out.Pad = false
		out.Skylight = false
	}
	if !profile.Ventilation {
		out.Skylight = false
	}
	if profile.Season == model.SeasonWinter && reading.CO2Ppm > 0 {
		out.Light = true
	} else {
		out.Light = false
	}
	return out
}

func (c *Controller) modeFor(devices model.Devices) string {
	switch {
	case devices.Heater:
		return "heating"
	case devices.Pad && devices.Fan:
		return "cooling"
	case devices.Fan || devices.Skylight:
		return "venting"
	default:
		return "idle"
	}
}

func (c *Controller) State(zoneID string) (ZoneState, bool) {
	state, ok := c.states.Get(zoneID)
	if ok {
		return state, true
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, exists := c.zones[zoneID]
	if !exists {
		return ZoneState{}, false
	}
	return ZoneState{ZoneID: zoneID, Season: c.season, Mode: "idle"}, true
}

func (c *Controller) lastTemp(zoneID string) float64 {
	state, ok := c.states.Get(zoneID)
	if !ok {
		return 0
	}
	return state.LastTemp
}

func (c *Controller) lastHumidity(zoneID string) float64 {
	state, ok := c.states.Get(zoneID)
	if !ok {
		return 0
	}
	return state.LastHumidity
}

func (c *Controller) ZoneIDs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ids := make([]string, 0, len(c.zones))
	for zoneID := range c.zones {
		ids = append(ids, zoneID)
	}
	sort.Strings(ids)
	return ids
}

func (c *Controller) AllStates() []ZoneState {
	return c.states.All()
}

func (c *Controller) StateCount() int {
	return c.states.Count()
}

func isFiniteValue(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
