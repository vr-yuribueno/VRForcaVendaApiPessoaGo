package config

import (
	"errors"
	"net"
	"strings"
)

type Host struct {
	value string
}

func NewHost(value string) (Host, error) {
	if strings.TrimSpace(value) == "" {
		return Host{}, errors.New("host cannot be empty")
	}

	if value == "localhost" || value == "127.0.0.1" || value == "::1" {
		return Host{value: value}, nil
	}

	if value == "0.0.0.0" || value == "::" {
		return Host{value: value}, nil
	}

	if ip := net.ParseIP(value); ip != nil {
		return Host{value: value}, nil
	}

	if _, err := net.LookupHost(value); err == nil {
		return Host{value: value}, nil
	}

	return Host{}, errors.New("invalid host format")
}

func (h Host) Value() string {
	return h.value
}

func (h Host) String() string {
	return h.value
}

func (h Host) Equals(other Host) bool {
	return h.value == other.value
}

func (h Host) IsLocalhost() bool {
	return h.value == "localhost" || h.value == "127.0.0.1" || h.value == "::1"
}

func (h Host) IsAny() bool {
	return h.value == "0.0.0.0" || h.value == "::"
}
