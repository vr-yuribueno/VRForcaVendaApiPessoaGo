package financeiro

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrDigitoAgenciaInvalid = errors.New("dígito da agência deve conter apenas letras ou números")
	ErrDigitoAgenciaTooLong = errors.New("dígito da agência não pode exceder 2 caracteres")
)

type DigitoAgencia struct {
	value string
}

func NewDigitoAgencia(value string) (DigitoAgencia, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return DigitoAgencia{value: ""}, nil
	}

	if len(trimmed) > 2 {
		return DigitoAgencia{}, ErrDigitoAgenciaTooLong
	}

	if !regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(trimmed) {
		return DigitoAgencia{}, ErrDigitoAgenciaInvalid
	}

	return DigitoAgencia{value: trimmed}, nil
}

func (d DigitoAgencia) Value() string {
	return d.value
}

func (d DigitoAgencia) IsEmpty() bool {
	return d.value == ""
}
