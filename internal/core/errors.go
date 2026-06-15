package core

import "errors"

var (
	ErrInstanceNotFound  = errors.New("instance not found")
	ErrNoHealthyInstance = errors.New("no healthy instance available")
	ErrRegistrationFailed = errors.New("registration failed")
)