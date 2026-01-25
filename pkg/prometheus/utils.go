package prometheus

import (
	"fmt"
	"strconv"
	"time"
)

// ParseTimestamp parses a timestamp string in either RFC3339 format or Unix timestamp format.
// Returns the parsed time or an error if the format is invalid.
func ParseTimestamp(timestamp string) (time.Time, error) {
	if timestamp == "" {
		return time.Time{}, fmt.Errorf("timestamp is empty")
	}

	// Try parsing as RFC3339 first
	if t, err := time.Parse(time.RFC3339, timestamp); err == nil {
		return t, nil
	}

	// Try parsing as Unix timestamp (seconds)
	if unixTime, err := strconv.ParseInt(timestamp, 10, 64); err == nil {
		return time.Unix(unixTime, 0), nil
	}

	// Try parsing as Unix timestamp with milliseconds
	if unixTimeMs, err := strconv.ParseFloat(timestamp, 64); err == nil {
		sec := int64(unixTimeMs)
		nsec := int64((unixTimeMs - float64(sec)) * 1e9)
		return time.Unix(sec, nsec), nil
	}

	return time.Time{}, fmt.Errorf("timestamp must be RFC3339 format or Unix timestamp: %s", timestamp)
}

// ParseDuration parses a duration string in the format used by Prometheus (e.g., "1h", "30m", "1d").
// Supported units: s (seconds), m (minutes), h (hours), d (days), w (weeks), y (years)
func ParseDuration(duration string) (time.Duration, error) {
	if duration == "" {
		return 0, fmt.Errorf("duration is empty")
	}

	// First try standard Go duration parsing
	if d, err := time.ParseDuration(duration); err == nil {
		return d, nil
	}

	// Parse Prometheus-style duration (e.g., "1d", "1w", "1y")
	if len(duration) < 2 {
		return 0, fmt.Errorf("invalid duration format: %s", duration)
	}

	unit := duration[len(duration)-1]
	valueStr := duration[:len(duration)-1]

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid duration value: %s", duration)
	}

	var multiplier time.Duration
	switch unit {
	case 's':
		multiplier = time.Second
	case 'm':
		multiplier = time.Minute
	case 'h':
		multiplier = time.Hour
	case 'd':
		multiplier = 24 * time.Hour
	case 'w':
		multiplier = 7 * 24 * time.Hour
	case 'y':
		multiplier = 365 * 24 * time.Hour
	default:
		return 0, fmt.Errorf("invalid duration unit '%c' in: %s", unit, duration)
	}

	return time.Duration(value * float64(multiplier)), nil
}
