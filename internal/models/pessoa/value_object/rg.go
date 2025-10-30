package valueobjects

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrRGInvalido        = errors.New("RG inválido")
	ErrRGVazio           = errors.New("RG não pode ser vazio")
	ErrRGFormatoInvalido = errors.New("RG deve ter entre 8 e 12 dígitos")
)

type RG struct {
	value string
}

var (
	rgRegex = regexp.MustCompile(`^[0-9\.\-]+$`)
)

func NewRG(value string) (*RG, error) {
	if value == "" {
		return nil, ErrRGVazio
	}

	cleanValue := strings.ReplaceAll(value, ".", "")
	cleanValue = strings.ReplaceAll(cleanValue, "-", "")
	cleanValue = strings.ReplaceAll(cleanValue, " ", "")

	if !rgRegex.MatchString(cleanValue) {
		return nil, ErrRGInvalido
	}

	if len(cleanValue) < 8 || len(cleanValue) > 12 {
		return nil, ErrRGFormatoInvalido
	}

	return &RG{value: cleanValue}, nil
}

func (r *RG) Value() string {
	return r.value
}

func (r *RG) Formatted() string {

	if len(r.value) <= 9 {
		return r.value
	}

	switch len(r.value) {
	case 8:
		return r.value[:1] + "." + r.value[1:4] + "." + r.value[4:7] + "-" + r.value[7:]
	case 9:
		return r.value[:2] + "." + r.value[2:5] + "." + r.value[5:8] + "-" + r.value[8:]
	case 10:
		return r.value[:3] + "." + r.value[3:6] + "." + r.value[6:9] + "-" + r.value[9:]
	default:
		return r.value
	}
}

func (r *RG) String() string {
	return r.Formatted()
}

func (r *RG) Equals(other *RG) bool {
	if other == nil {
		return false
	}
	return r.value == other.value
}

func (r *RG) IsValid() bool {

	return len(r.value) >= 8 && len(r.value) <= 12
}
