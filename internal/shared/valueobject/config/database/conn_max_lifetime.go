package database

import (
	"fmt"
	"time"
)

type ConnMaxLifetime time.Duration

func NewConnMaxLifetime(duration time.Duration) (ConnMaxLifetime, error) {
	if duration <= 0 {
		return 0, fmt.Errorf("connection max lifetime must be positive")
	}
	return ConnMaxLifetime(duration), nil
}

func (c ConnMaxLifetime) Duration() time.Duration {
	return time.Duration(c)
}
