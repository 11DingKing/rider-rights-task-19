package config

import "time"

func parseRequiredDuration(value string, current time.Duration) (time.Duration, string) {
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return current, ""
	}
	return parsed, ""
}
