package config

import (
	"errors"
	"time"
)

type Duration struct {
	value time.Duration
}

func NewDuration(value time.Duration) (Duration, error) {
	if value < 0 {
		return Duration{}, errors.New("duration cannot be negative")
	}

	if value == 0 {
		return Duration{}, errors.New("duration cannot be zero")
	}

	return Duration{value: value}, nil
}

func NewDurationFromString(value string) (Duration, error) {
	if value == "" {
		return Duration{}, errors.New("duration cannot be empty")
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return Duration{}, errors.New("invalid duration format. Use format like '5s', '2m', '1h'")
	}

	return NewDuration(duration)
}

func (d Duration) Value() time.Duration {
	return d.value
}

func (d Duration) String() string {
	return d.value.String()
}

func (d Duration) Equals(other Duration) bool {
	return d.value == other.value
}

func (d Duration) Milliseconds() int64 {
	return d.value.Milliseconds()
}

func (d Duration) Seconds() float64 {
	return d.value.Seconds()
}
