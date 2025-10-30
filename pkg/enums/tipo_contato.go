package enums

type TipoContato int

const (
	TipoContatoPrincipal TipoContato = iota
	TipoContatoComercial
	TipoContatoConnect
	TipoContatoFinanceiro
	TipoContatoNFE
	TipoContatoEcommerce
	TipoContatoParticular
)

func (t TipoContato) String() string {
	return [...]string{"PRINCIPAL", "COMERCIAL", "CONNECT", "FINANCEIRO", "NFE", "ECOMMERCE", "PARTICULAR"}[t]
}
