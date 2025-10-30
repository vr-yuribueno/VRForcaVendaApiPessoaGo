package financeiro

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrCPFCNPJEmpty   = errors.New("CPF/CNPJ é obrigatório")
	ErrCPFCNPJInvalid = errors.New("CPF/CNPJ com formato inválido")
	ErrCPFCNPJTooLong = errors.New("CPF/CNPJ não pode exceder 18 caracteres")
)

type CPFCNPJ struct {
	value string
}

func NewCPFCNPJ(value string) (CPFCNPJ, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return CPFCNPJ{}, ErrCPFCNPJEmpty
	}

	if len(trimmed) > 18 {
		return CPFCNPJ{}, ErrCPFCNPJTooLong
	}

	cpfRegex := regexp.MustCompile(`^\d{3}\.\d{3}\.\d{3}-\d{2}$`)
	cnpjRegex := regexp.MustCompile(`^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`)

	if !cpfRegex.MatchString(trimmed) && !cnpjRegex.MatchString(trimmed) {
		return CPFCNPJ{}, ErrCPFCNPJInvalid
	}

	return CPFCNPJ{value: trimmed}, nil
}

func (c CPFCNPJ) Value() string {
	return c.value
}
