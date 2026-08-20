package config

import (
	"fmt"
	"time"
)

// parseRequiredDuration parses a required duration override. Unlike optional
// duration overrides that silently fall back to the current value, a required
// override must be well-formed and positive: a format error (e.g. "tomorrow")
// or a non-positive value (e.g. "0s") is reported back so it flows into the
// existing config error handling instead of being silently ignored and leaving
// the service running on a stale value.
func parseRequiredDuration(value string, current time.Duration) (time.Duration, string) {
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return current, fmt.Sprintf("invalid duration %q: %v", value, err)
	}
	if parsed <= 0 {
		return current, fmt.Sprintf("duration %q must be positive", value)
	}
	return parsed, ""
}
