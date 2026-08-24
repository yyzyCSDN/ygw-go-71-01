package model

import "strings"

type Season string

const (
	SeasonSpring Season = "spring"
	SeasonSummer Season = "summer"
	SeasonAutumn Season = "autumn"
	SeasonWinter Season = "winter"
)

type SeasonProfile struct {
	Season      Season
	TempMin     float64
	TempMax     float64
	HumidityMin float64
	HumidityMax float64
	CO2Target   float64
	Ventilation bool
	Heating     bool
}

func ParseSeason(text string) (Season, error) {
	switch Season(strings.ToLower(strings.TrimSpace(text))) {
	case SeasonSpring:
		return SeasonSpring, nil
	case SeasonSummer:
		return SeasonSummer, nil
	case SeasonAutumn:
		return SeasonAutumn, nil
	case SeasonWinter:
		return SeasonWinter, nil
	}
	return "", ErrInvalidSeason
}

func DefaultProfiles() map[Season]SeasonProfile {
	return map[Season]SeasonProfile{
		SeasonSpring: {Season: SeasonSpring, TempMin: 18, TempMax: 26, HumidityMin: 55, HumidityMax: 75, CO2Target: 800, Ventilation: true},
		SeasonSummer: {Season: SeasonSummer, TempMin: 20, TempMax: 30, HumidityMin: 60, HumidityMax: 85, CO2Target: 700, Ventilation: true},
		SeasonAutumn: {Season: SeasonAutumn, TempMin: 16, TempMax: 24, HumidityMin: 50, HumidityMax: 70, CO2Target: 750, Ventilation: true},
		SeasonWinter: {Season: SeasonWinter, TempMin: 12, TempMax: 22, HumidityMin: 45, HumidityMax: 70, CO2Target: 850, Heating: true},
	}
}

func (p SeasonProfile) NeedHeating(temp float64) bool {
	return p.Heating && temp < p.TempMin
}

func (p SeasonProfile) NeedCooling(temp float64) bool {
	return temp > p.TempMax
}

func (p SeasonProfile) NeedVentilation(humidity float64) bool {
	return p.Ventilation && humidity > p.HumidityMax
}
