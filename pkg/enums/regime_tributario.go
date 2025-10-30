package enums

type RegimeTributario int

const (
	RegimeTributarioLucroReal RegimeTributario = iota
	RegimeTributarioLucroPresumido
	RegimeTributarioSimplesNacional
	RegimeTributarioMEI
	RegimeTributarioSN
)

func (r RegimeTributario) String() string {
	return [...]string{"LUCRO_REAL", "LUCRO_PRESUMIDO", "SIMPLES_NACIONAL", "MEI", "SN"}[r]
}
