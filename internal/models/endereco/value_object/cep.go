package endereco

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrCEPInvalid = errors.New("CEP com formato inválido. Use XXXXX-XXX")
)

type CEP struct {
	value string
}

func NewCEP(value string) (CEP, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return CEP{value: ""}, nil
	}

	cepRegex := regexp.MustCompile(`^\d{5}-\d{3}$`)
	if !cepRegex.MatchString(trimmed) {
		return CEP{}, ErrCEPInvalid
	}

	return CEP{value: trimmed}, nil
}

func (c CEP) Value() string {
	return c.value
}

func (c CEP) IsEmpty() bool {
	return c.value == ""
}
