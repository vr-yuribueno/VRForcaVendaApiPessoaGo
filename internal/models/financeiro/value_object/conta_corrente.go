package financeiro

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrContaCorrenteEmpty   = errors.New("conta corrente é obrigatória")
	ErrContaCorrenteInvalid = errors.New("conta corrente deve conter apenas números")
	ErrContaCorrenteTooLong = errors.New("conta corrente não pode exceder 15 caracteres")
)

type ContaCorrente struct {
	value string
}

func NewContaCorrente(value string) (ContaCorrente, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return ContaCorrente{}, ErrContaCorrenteEmpty
	}

	if len(trimmed) > 15 {
		return ContaCorrente{}, ErrContaCorrenteTooLong
	}

	if !regexp.MustCompile(`^\d+$`).MatchString(trimmed) {
		return ContaCorrente{}, ErrContaCorrenteInvalid
	}

	return ContaCorrente{value: trimmed}, nil
}

func (c ContaCorrente) Value() string {
	return c.value
}
