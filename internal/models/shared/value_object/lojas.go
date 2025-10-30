package valueobjects

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrLojaInvalida    = errors.New("ID da loja deve ser um valor positivo")
	ErrLojasVazio      = errors.New("lista de lojas não pode estar vazia quando especificada")
	ErrLojasDuplicadas = errors.New("não é permitido IDs de lojas duplicados")
	ErrMuitasLojas     = errors.New("não é permitido mais de 100 lojas por pessoa")
)

type Lojas struct {
	value []int
}

func NewLojas(value []int) (Lojas, error) {
	if value == nil {
		return Lojas{value: make([]int, 0)}, nil
	}

	if len(value) == 0 {
		return Lojas{value: make([]int, 0)}, nil
	}

	if len(value) > 100 {
		return Lojas{}, ErrMuitasLojas
	}

	for _, loja := range value {
		if loja <= 0 {
			return Lojas{}, ErrLojaInvalida
		}
	}

	seen := make(map[int]bool)
	for _, loja := range value {
		if seen[loja] {
			return Lojas{}, ErrLojasDuplicadas
		}
		seen[loja] = true
	}

	lojasCopy := make([]int, len(value))
	copy(lojasCopy, value)

	return Lojas{value: lojasCopy}, nil
}

func (l Lojas) Value() []int {
	if l.value == nil {
		return make([]int, 0)
	}
	result := make([]int, len(l.value))
	copy(result, l.value)
	return result
}

func (l Lojas) String() string {
	if len(l.value) == 0 {
		return "nenhuma loja"
	}

	strs := make([]string, len(l.value))
	for i, loja := range l.value {
		strs[i] = fmt.Sprintf("%d", loja)
	}
	return strings.Join(strs, ", ")
}

func (l Lojas) Count() int {
	return len(l.value)
}

func (l Lojas) Contains(lojaId int) bool {
	for _, loja := range l.value {
		if loja == lojaId {
			return true
		}
	}
	return false
}

func (l Lojas) IsEmpty() bool {
	return len(l.value) == 0
}

func (l Lojas) Equals(other Lojas) bool {
	if len(l.value) != len(other.value) {
		return false
	}

	for i, loja := range l.value {
		if loja != other.value[i] {
			return false
		}
	}

	return true
}
