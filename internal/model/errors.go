package model

import "errors"

var (
	ErrZoneRequired   = errors.New("zone id is required")
	ErrInvalidArea    = errors.New("zone area must be positive")
	ErrInvalidFactor  = errors.New("factor must be positive and within range")
	ErrUnknownZone    = errors.New("unknown zone")
	ErrUnknownSensor  = errors.New("unknown sensor")
	ErrNoReading      = errors.New("no reading available")
	ErrStaleReading   = errors.New("reading is stale")
	ErrInvalidSeason  = errors.New("invalid season")
	ErrInvalidCrop    = errors.New("invalid crop plan")
	ErrEmptySnapshot  = errors.New("snapshot is empty")
	ErrNotReady       = errors.New("component not ready")
	ErrDuplicate      = errors.New("duplicate command")
	ErrSessionClosed  = errors.New("valve session is closed")
	ErrWriteback      = errors.New("writeback failed")
	ErrVersionConflict = errors.New("writeback version conflict")
	ErrDeviceFailed   = errors.New("device command failed")
)
