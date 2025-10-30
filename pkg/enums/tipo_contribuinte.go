package enums

type TipoContribuinte int

const (
	TipoContribuinteContribuinte TipoContribuinte = iota
	TipoContribuinteNaoContribuinte
	TipoContribuinteIsento
)

func (t TipoContribuinte) String() string {
	return [...]string{"CONTRIBUINTE", "NAO_CONTRIBUINTE", "ISENTO"}[t]
}
