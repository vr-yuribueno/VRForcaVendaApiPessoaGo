package enums

type TipoPessoa int

const (
	TipoPessoaFisica TipoPessoa = iota
	TipoPessoaJuridica
)

func (t TipoPessoa) String() string {
	return [...]string{"PESSOA_FISICA", "PESSOA_JURIDICA"}[t]
}
