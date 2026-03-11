package models

import "errors"

var (
	ErrNotFound        = errors.New("resource not found")
	ErrAlreadyExists   = errors.New("resource already exists")
	ErrNoEligibleHost  = errors.New("no eligible host for scheduling")
	ErrServiceUpgrading = errors.New("service is currently upgrading")
	ErrInvalidState    = errors.New("invalid state transition")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrTokenExpired    = errors.New("token expired")
	ErrTokenInvalid    = errors.New("invalid token")
	ErrAgentDisconnected = errors.New("agent disconnected")
	ErrHostInactive    = errors.New("host is inactive")
	ErrScaleExceeded   = errors.New("scale exceeds available resources")
)
