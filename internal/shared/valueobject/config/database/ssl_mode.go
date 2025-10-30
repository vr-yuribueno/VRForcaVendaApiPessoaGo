package database

import "fmt"

type SSLMode string

func NewSSLMode(mode string) (SSLMode, error) {
	validModes := map[string]bool{
		"disable":     true,
		"allow":       true,
		"prefer":      true,
		"require":     true,
		"verify-ca":   true,
		"verify-full": true,
	}

	if !validModes[mode] {
		return "", fmt.Errorf("invalid SSL mode: %s", mode)
	}
	return SSLMode(mode), nil
}

func (s SSLMode) String() string {
	return string(s)
}
