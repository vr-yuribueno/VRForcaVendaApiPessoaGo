package financeiro

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrDigitoContaInvalid = errors.New("dígito da conta deve conter apenas letras ou números")
	ErrDigitoContaTooLong = errors.New("dígito da conta não pode exceder 2 caracteres")
)

type DigitoConta struct {
	value string
}

func NewDigitoConta(value string) (DigitoConta, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return DigitoConta{value: ""}, nil
	}

	if len(trimmed) > 2 {
		return DigitoConta{}, ErrDigitoContaTooLong
	}

	if !regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(trimmed) {
		return DigitoConta{}, ErrDigitoContaInvalid
	}

	return DigitoConta{value: trimmed}, nil
}

func (d DigitoConta) Value() string {
	return d.value
}

func (d DigitoConta) IsEmpty() bool {
	return d.value == ""
}
