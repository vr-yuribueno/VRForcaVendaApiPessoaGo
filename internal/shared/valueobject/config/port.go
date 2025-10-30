package config

import (
	"fmt"
	"strconv"
)

type Port struct {
	value int
}

func NewPort(value int) (Port, error) {
	if value < 1 || value > 65535 {
		return Port{}, fmt.Errorf("port must be between 1 and 65535")
	}
	return Port{value: value}, nil
}

func NewPortFromString(value string) (Port, error) {
	port, err := strconv.Atoi(value)
	if err != nil {
		return Port{}, fmt.Errorf("invalid port number: %v", err)
	}

	if port < 1 || port > 65535 {
		return Port{}, fmt.Errorf("port must be between 1 and 65535")
	}

	return Port{value: port}, nil
}

func (p Port) Value() int {
	return p.value
}

func (p Port) String() string {
	return strconv.Itoa(p.value)
}
