package enums

type TipoEndereco int

const (
	TipoEnderecoPrincipal TipoEndereco = iota
	TipoEnderecoEntrega
	TipoEnderecoFaturamento
	TipoEnderecoCobranca
	TipoEnderecoParticular
	TipoEnderecoFiscal
)

func (t TipoEndereco) String() string {
	return [...]string{
		"PRINCIPAL",
		"ENTREGA",
		"FATURAMENTO",
		"COBRANCA",
		"PARTICULAR",
		"FISCAL",
	}[t]
}
