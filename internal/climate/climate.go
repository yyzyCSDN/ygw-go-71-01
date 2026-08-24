package climate

import (
	"errors"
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
	mu        sync.RWMutex
	season    model.Season
	profiles  map[model.Season]model.SeasonProfile
	driver    DeviceDriver
	states    *stateTable
	source    ReadingSource
	calib     map[string]model.Calibration
	zones     map[string]model.Zone
	retries   int
}

// deviceRetries is the number of retry attempts Apply makes when a device
// command fails before treating the device as degraded. Each attempt is one
// additional invocation of the underlying driver call.
const deviceRetries = 3

func NewController(driver DeviceDriver, source ReadingSource) *Controller {
	return &Controller{
		season:   model.SeasonSpring,
		profiles: model.DefaultProfiles(),
		driver:   driver,
		states:   newStateTable(),
		source:   source,
		calib:    make(map[string]model.Calibration),
		zones:    make(map[string]model.Zone),
		retries:  deviceRetries,
	}
}

// SetDeviceRetries overrides the retry count used by Apply. A value of 0 means
// each device command is attempted once with no retries.
func (c *Controller) SetDeviceRetries(retries int) {
	if retries < 0 {
		retries = 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.retries = retries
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

// Apply drives the zone's hardware toward `next`, retrying each device command
// when the driver reports a failure. Unlike a best-effort fire-and-forget, it:
//
//   - starts from the zone's last-known device state so that a failed command
//     leaves the recorded state reflecting what the hardware is actually in,
//     not what was wished for;
//   - records only the devices whose commands ultimately succeeded, keeping the
//     failed ones at their prior value so the console cannot report a device as
//     on when it never started;
//   - marks the zone Degraded and returns a wrapped model.ErrDeviceFailed so the
//     failure is surfaced to the control cycle and alarm path rather than
//     swallowed as success.
//
// A device that cannot be brought to its target state does not abort the rest:
// the fan failing to start must still allow the skylight to open. The aggregate
// error is returned so callers can log and alarm, but the persisted state is
// always the truthful intersection of intent and outcome.
func (c *Controller) Apply(zoneID string, next model.Devices) error {
	c.mu.RLock()
	retries := c.retries
	c.mu.RUnlock()

	// Start from the last-applied state so a failed command keeps the device at
	// its real prior value rather than the (unreachable) target.
	applied, hasState := c.states.Get(zoneID)
	if !hasState {
		applied = ZoneState{ZoneID: zoneID}
	}
	devices := applied.Devices

	var errs []error

	devices.Fan = c.applyFan(zoneID, next.Fan, devices.Fan, retries, &errs)
	devices.Pad = c.applyPad(zoneID, next.Pad, devices.Pad, retries, &errs)
	if light, ok := c.applyToggle("light", func(on bool) error {
		return c.driver.SetLight(zoneID, on)
	}, next.Light, devices.Light, retries, &errs); ok {
		devices.Light = light
	}
	if skylight, ok := c.applyToggle("skylight", func(open bool) error {
		return c.driver.SetSkylight(zoneID, open)
	}, next.Skylight, devices.Skylight, retries, &errs); ok {
		devices.Skylight = skylight
	}
	if heater, ok := c.applyToggle("heater", func(on bool) error {
		return c.driver.SetHeater(zoneID, on)
	}, next.Heater, devices.Heater, retries, &errs); ok {
		devices.Heater = heater
	}

	degraded := len(errs) > 0
	state := ZoneState{
		ZoneID:   zoneID,
		Season:   c.Season(),
		Devices:  devices,
		Mode:     c.modeFor(devices),
		Degraded: degraded,
	}
	c.states.Put(state)

	if degraded {
		return fmt.Errorf("apply %s: %w: %v", zoneID, model.ErrDeviceFailed, errors.Join(errs...))
	}
	return nil
}

// applyFan drives the fan toward `on`, retrying on failure. It returns the fan
// state that was actually achieved: the target when the command succeeded, or
// the prior value when every attempt failed. Any failure is recorded via errs.
func (c *Controller) applyFan(zoneID string, on, prior bool, retries int, errs *[]error) bool {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		var err error
		if on {
			err = c.driver.StartFan(zoneID)
		} else {
			err = c.driver.StopFan(zoneID)
		}
		if err == nil {
			return on
		}
		lastErr = err
	}
	*errs = append(*errs, fmt.Errorf("fan->%v: %w", on, lastErr))
	return prior
}

func (c *Controller) applyPad(zoneID string, on, prior bool, retries int, errs *[]error) bool {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		var err error
		if on {
			err = c.driver.StartPad(zoneID)
		} else {
			err = c.driver.StopPad(zoneID)
		}
		if err == nil {
			return on
		}
		lastErr = err
	}
	*errs = append(*errs, fmt.Errorf("pad->%v: %w", on, lastErr))
	return prior
}

// applyToggle drives a generic boolean device (light, skylight, heater) toward
// `target`. It returns the achieved value and true when the device is
// controllable; when every attempt fails it returns the prior value and false so
// the caller keeps the recorded state unchanged for that device.
func (c *Controller) applyToggle(kind string, invoke func(bool) error, target, prior bool, retries int, errs *[]error) (bool, bool) {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if err := invoke(target); err == nil {
			return target, true
		} else {
			lastErr = err
		}
	}
	*errs = append(*errs, fmt.Errorf("%s->%v: %w", kind, target, lastErr))
	return prior, false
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
