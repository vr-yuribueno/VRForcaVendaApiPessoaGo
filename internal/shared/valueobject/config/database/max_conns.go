package database

import "fmt"

type MaxConns int

func NewMaxConns(max int) (MaxConns, error) {
	if max <= 0 {
		return 0, fmt.Errorf("max connections must be positive")
	}
	return MaxConns(max), nil
}

func (m MaxConns) Int() int {
	return int(m)
}
