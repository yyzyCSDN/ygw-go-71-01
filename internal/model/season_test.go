package model

import "testing"

func TestParseSeason(t *testing.T) {
	season, err := ParseSeason("Winter")
	if err != nil {
		t.Fatalf("parse winter: %v", err)
	}
	if season != SeasonWinter {
		t.Fatalf("season = %s", season)
	}
	if _, err := ParseSeason("monsoon"); err == nil {
		t.Fatal("invalid season accepted")
	}
}

func TestSeasonProfile(t *testing.T) {
	profiles := DefaultProfiles()
	winter := profiles[SeasonWinter]
	if !winter.NeedHeating(10) {
		t.Fatal("winter should heat at 10C")
	}
	if winter.NeedCooling(10) {
		t.Fatal("winter should not cool at 10C")
	}
	summer := profiles[SeasonSummer]
	if !summer.NeedCooling(32) {
		t.Fatal("summer should cool at 32C")
	}
	if !summer.NeedVentilation(90) {
		t.Fatal("summer should ventilate at 90 humidity")
	}
}
