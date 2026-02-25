package clock

import "time"

// Clock is an interface for getting the current time.
// It allows for deterministic testing by injecting a fixed clock.
type Clock interface {
	Now() time.Time
}

// RealClock returns the actual current time.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

// FixedClock always returns a predetermined time, useful for testing.
type FixedClock struct{ T time.Time }

func (f FixedClock) Now() time.Time { return f.T }
