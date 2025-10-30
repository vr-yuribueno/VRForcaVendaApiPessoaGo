package financeiro

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrAgenciaEmpty   = errors.New("agência é obrigatória")
	ErrAgenciaInvalid = errors.New("agência deve conter apenas números")
	ErrAgenciaTooLong = errors.New("agência não pode exceder 10 caracteres")
)

type Agencia struct {
	value string
}

func NewAgencia(value string) (Agencia, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Agencia{}, ErrAgenciaEmpty
	}

	if len(trimmed) > 10 {
		return Agencia{}, ErrAgenciaTooLong
	}

	if !regexp.MustCompile(`^\d+$`).MatchString(trimmed) {
		return Agencia{}, ErrAgenciaInvalid
	}

	return Agencia{value: trimmed}, nil
}

func (a Agencia) Value() string {
	return a.value
}
