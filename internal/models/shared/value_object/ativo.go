package valueobjects

type Ativo struct {
	value bool
}

func NewAtivo(value bool) Ativo {
	return Ativo{value: value}
}

func (a Ativo) Value() bool {
	return a.value
}

func (a Ativo) String() string {
	if a.value {
		return "ativo"
	}
	return "inativo"
}

func (a Ativo) IsActive() bool {
	return a.value
}

func (a Ativo) Equals(other Ativo) bool {
	return a.value == other.value
}
