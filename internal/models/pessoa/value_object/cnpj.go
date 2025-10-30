package valueobjects

import (
	"errors"
	"regexp"
	"strconv"
)

var (
	ErrCNPJEmpty         = errors.New("CNPJ é obrigatório")
	ErrCNPJInvalidFormat = errors.New("CNPJ deve ter 14 dígitos numéricos")
	ErrCNPJInvalid       = errors.New("CNPJ inválido")
	ErrCNPJAllSameDigits = errors.New("CNPJ não pode ter todos os dígitos iguais")
)

type CNPJ struct {
	value string
}

func NewCNPJ(value string) (CNPJ, error) {
	if value == "" {
		return CNPJ{}, ErrCNPJEmpty
	}

	cleanCNPJ := cleanCNPJ(value)

	if len(cleanCNPJ) != 14 {
		return CNPJ{}, ErrCNPJInvalidFormat
	}

	if !isValidCNPJ(cleanCNPJ) {
		return CNPJ{}, ErrCNPJInvalid
	}

	return CNPJ{value: cleanCNPJ}, nil
}

func (c CNPJ) Value() string {
	return c.value
}

func (c CNPJ) String() string {
	return formatCNPJ(c.value)
}

func (c CNPJ) Equals(other CNPJ) bool {
	return c.value == other.value
}

func cleanCNPJ(cnpj string) string {
	reg := regexp.MustCompile(`[^0-9]`)
	return reg.ReplaceAllString(cnpj, "")
}

func formatCNPJ(cnpj string) string {
	if len(cnpj) != 14 {
		return cnpj
	}
	return cnpj[:2] + "." + cnpj[2:5] + "." + cnpj[5:8] + "/" + cnpj[8:12] + "-" + cnpj[12:]
}

func isValidCNPJ(cnpj string) bool {

	if allSameDigits(cnpj) {
		return false
	}

	sum1 := 0
	weights1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

	for i := range 12 {
		digit, _ := strconv.Atoi(string(cnpj[i]))
		sum1 += digit * weights1[i]
	}

	rest1 := sum1 % 11
	digit1 := 0
	if rest1 >= 2 {
		digit1 = 11 - rest1
	}

	actualDigit1, _ := strconv.Atoi(string(cnpj[12]))
	if digit1 != actualDigit1 {
		return false
	}

	sum2 := 0
	weights2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

	for i := range 13 {
		digit, _ := strconv.Atoi(string(cnpj[i]))
		sum2 += digit * weights2[i]
	}

	rest2 := sum2 % 11
	digit2 := 0
	if rest2 >= 2 {
		digit2 = 11 - rest2
	}

	actualDigit2, _ := strconv.Atoi(string(cnpj[13]))
	return digit2 == actualDigit2
}

func allSameDigits(cnpj string) bool {
	firstDigit := cnpj[0]
	for i := 1; i < len(cnpj); i++ {
		if cnpj[i] != firstDigit {
			return false
		}
	}
	return true
}

func (c CNPJ) IsEmpty() bool {
	return c.value == ""
}

func (c CNPJ) Formatted() string {
	return formatCNPJ(c.value)
}

func (c CNPJ) BaseDigits() string {
	return c.value[:12]
}
