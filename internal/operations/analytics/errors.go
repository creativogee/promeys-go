package analytics

import "errors"

var (
	// ErrEventNotFound is returned when an event is not found.
	ErrEventNotFound = errors.New("event not found")

	// ErrMetricNotFound is returned when a metric is not found.
	ErrMetricNotFound = errors.New("metric not found")

	// ErrInvalidMetricType is returned when an invalid metric type is provided.
	ErrInvalidMetricType = errors.New("invalid metric type")

	// ErrInvalidEventCategory is returned when an invalid event category is provided.
	ErrInvalidEventCategory = errors.New("invalid event category")
)
