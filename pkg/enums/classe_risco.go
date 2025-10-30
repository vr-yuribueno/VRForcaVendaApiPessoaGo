package enums

type ClasseRisco int

const (
	ClasseRiscoA ClasseRisco = iota
	ClasseRiscoB
	ClasseRiscoC
)

func (c ClasseRisco) String() string {
	return [...]string{"CLASSE_A", "CLASSE_B", "CLASSE_C"}[c]
}

func (c ClasseRisco) IsValid() bool {
	return c >= ClasseRiscoA && c <= ClasseRiscoC
}
