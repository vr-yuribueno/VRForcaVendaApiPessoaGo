package valueobjects

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type CPF struct {
	value string
}

var (
	ErrCPFInvalid = errors.New("CPF inválido")
	ErrCPFEmpty   = errors.New("CPF não pode ser vazio")
	cpfRegex      = regexp.MustCompile(`^\d{3}\.?\d{3}\.?\d{3}-?\d{2}$`)
)

func NewCPF(value string) (*CPF, error) {
	if value == "" {
		return nil, ErrCPFEmpty
	}

	cleanValue := strings.ReplaceAll(value, ".", "")
	cleanValue = strings.ReplaceAll(cleanValue, "-", "")

	if !cpfRegex.MatchString(value) || len(cleanValue) != 11 {
		return nil, ErrCPFInvalid
	}

	if !isValidCPF(cleanValue) {
		return nil, ErrCPFInvalid
	}

	return &CPF{value: cleanValue}, nil
}

func (c *CPF) Value() string {
	return c.value
}

func (c *CPF) Formatted() string {
	return fmt.Sprintf("%s.%s.%s-%s",
		c.value[0:3],
		c.value[3:6],
		c.value[6:9],
		c.value[9:11])
}

func (c *CPF) Equals(other *CPF) bool {
	if other == nil {
		return false
	}
	return c.value == other.value
}

func (c *CPF) String() string {
	return c.Formatted()
}

func isValidCPF(cpf string) bool {
	if len(cpf) != 11 {
		return false
	}

	if allDigitsEqual(cpf) {
		return false
	}

	sum1 := 0
	for i := range 9 {
		digit, _ := strconv.Atoi(string(cpf[i]))
		sum1 += digit * (10 - i)
	}
	rest1 := sum1 % 11
	digit1 := 0
	if rest1 >= 2 {
		digit1 = 11 - rest1
	}

	sum2 := 0
	for i := range 10 {
		digit, _ := strconv.Atoi(string(cpf[i]))
		sum2 += digit * (11 - i)
	}
	rest2 := sum2 % 11
	digit2 := 0
	if rest2 >= 2 {
		digit2 = 11 - rest2
	}

	actualDigit1, _ := strconv.Atoi(string(cpf[9]))
	actualDigit2, _ := strconv.Atoi(string(cpf[10]))

	return digit1 == actualDigit1 && digit2 == actualDigit2
}

func allDigitsEqual(cpf string) bool {
	firstDigit := cpf[0]
	for i := 1; i < len(cpf); i++ {
		if cpf[i] != firstDigit {
			return false
		}
	}
	return true
}
