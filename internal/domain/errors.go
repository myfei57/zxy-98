package domain

import "errors"

var (
	ErrNotRegistered    = errors.New("unit not registered")
	ErrLubeNotReady     = errors.New("lube pressure not ready")
	ErrLubeNotDurable   = errors.New("lube pressure not durable")
	ErrSpeedOutsideSync = errors.New("speed outside sync window")
	ErrSealNotReady     = errors.New("seal gas not ready")
	ErrDustLatchHeld    = errors.New("dust latch held")
	ErrBypassLatchHeld  = errors.New("bypass latch held")
	ErrVaneLocked       = errors.New("guide vanes locked")
	ErrAlreadyStopped   = errors.New("unit already stopped")
	ErrTripInProgress   = errors.New("trip already in progress")
	ErrNoPersist        = errors.New("persisted record missing")
	ErrBadRequest       = errors.New("bad request")
)
