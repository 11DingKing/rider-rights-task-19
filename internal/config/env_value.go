package config

import (
	"fmt"
	"strings"
	"time"
)

func parseRequiredDuration(value string, current time.Duration) (time.Duration, string) {
	normalized := strings.TrimSpace(value)
	parsed, err := time.ParseDuration(normalized)
	if err != nil {
		return current, fmt.Sprintf("invalid duration %q: %v", value, err)
	}
	if parsed <= 0 {
		return current, fmt.Sprintf("duration %q must be positive", value)
	}
	return parsed, ""
}
