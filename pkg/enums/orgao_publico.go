package enums

type OrgaoPublico int

const (
	OrgaoPublicoNenhum OrgaoPublico = iota
	OrgaoPublicoFederal
	OrgaoPublicoEstadual
	OrgaoPublicoMunicipal
)

func (o OrgaoPublico) String() string {
	return [...]string{"NENHUM", "FEDERAL", "ESTADUAL", "MUNICIPAL"}[o]
}
