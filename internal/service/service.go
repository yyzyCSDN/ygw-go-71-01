package service

import (
	"time"

	"greenhouse/internal/alarm"
	"greenhouse/internal/batch"
	"greenhouse/internal/climate"
	"greenhouse/internal/dedup"
	"greenhouse/internal/irrig"
	"greenhouse/internal/model"
	"greenhouse/internal/sensor"
	"greenhouse/internal/valve"
)

type Service struct {
	Sensor   *sensor.Sensor
	Climate  *climate.Controller
	Valves   *valve.Controller
	Irrig    *irrig.Scheduler
	Batch    *batch.Manager
	Alarm    *alarm.Monitor
	Dedup    *dedup.Dedup
	Notifier *alarm.Notifier
	driver   *climate.SimDriver
}

func New() *Service {
	notifier := alarm.NewNotifier()
	driver := climate.NewSimDriver()
	sens := sensor.NewSensor(10 * time.Minute)
	climateController := climate.NewController(driver, sens)
	valves := valve.NewController()
	scheduler := irrig.NewScheduler(valves, nil)
	manager := batch.NewManager(scheduler, climateController)
	scheduler.SetBatch(manager)
	sens.Subscribe(climateController)
	monitor := alarm.NewMonitor(notifier)
	return &Service{
		Sensor:   sens,
		Climate:  climateController,
		Valves:   valves,
		Irrig:    scheduler,
		Batch:    manager,
		Alarm:    monitor,
		Dedup:    dedup.New(5 * time.Minute),
		Notifier: notifier,
		driver:   driver,
	}
}

func (s *Service) SetDeviceFailing(kind string, failing bool) {
	s.driver.SetFailing(kind, failing)
}

func (s *Service) SetWritebackFailing(failing bool) {
	s.Valves.SetFailWriteback(failing)
}

func (s *Service) Bootstrap() {
	zones := []model.Zone{
		model.NewZone("zone-a", "东区", 1200).WithCrop("tomato", 55),
		model.NewZone("zone-b", "西区", 1500).WithCrop("cucumber", 50),
		model.NewZone("zone-c", "南区", 1000).WithCrop("pepper", 52),
	}
	now := time.Now().UTC()
	for _, zone := range zones {
		_ = s.Climate.BindZone(zone)
		s.Irrig.BindZoneArea(zone.ID, zone.AreaM2)
		sensorID := "sensor-" + zone.ID
		s.Sensor.Bind(zone.ID, sensorID)
		_, _ = s.Sensor.Calibrate(sensorID, 1.0, 0.0)
		s.Sensor.Register(model.Reading{
			SensorID:     sensorID,
			ZoneID:       zone.ID,
			TempC:        22.0,
			HumidityPct:  62.0,
			CO2Ppm:       760,
			SoilMoisture: 48.0,
			EvapRate:     0.4,
			TakenAt:      now,
			CalibVersion: 1,
		})
		s.Alarm.SetThresholds(zone.ID, alarm.Thresholds{TempMin: 12, HumidityMax: 85, MoistureMin: 30})
		_, _ = s.Batch.ReplacePlan(zone.ID, zone.Crop, zone.MoistureTarget, 3.5, zone.EvapFactor, 8)
	}
}
