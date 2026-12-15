package event

import "errors"

var ErrNotFound = errors.New("record not found")
var ErrInvalidID = errors.New("invalid event ID or resource type")
var (
	ErrClaimed    = errors.New("retry already claimed or record is no longer failed")
	ErrSucceeded  = errors.New("message already succeeded")
	ErrUncertain  = errors.New("publication failed or is uncertain; verify the queue before resolving the retry claim")
	ErrIncomplete = errors.New("message published; retry bookkeeping requires reconciliation")
)
