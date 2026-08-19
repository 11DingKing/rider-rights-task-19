package config

import (
	"testing"
	"time"
)

func TestInvalidDurationOverrideReportsError(t *testing.T) {
	current := 30 * time.Minute
	got, message := parseRequiredDuration("tomorrow", current)
	if message == "" {
		t.Fatal("invalid duration was silently ignored")
	}
	if got != current {
		t.Fatalf("invalid duration changed current value: %s", got)
	}
}
