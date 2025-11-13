package dto

import (
	"github.com/lib/pq"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type PessoaQueryResult struct {
	ID                 string        `db:"id"`
	IDTipoContribuinte int           `db:"idtipocontribuinte"`
	IDTipoPessoa       int           `db:"idtipopessoa"`
	Ativo              bool          `db:"ativo"`
	Lojas              pq.Int64Array `db:"lojas"`

	PfID   *string `db:"pf_id"`
	PfNome *string `db:"pf_nome"`
	PfCPF  *string `db:"pf_cpf"`
	PfRG   *string `db:"pf_rg"`

	PjID                *string `db:"pj_id"`
	PjRazaoSocial       *string `db:"pj_razaosocial"`
	PjNomeFantasia      *string `db:"pj_nomefantasia"`
	PjCNPJ              *string `db:"pj_cnpj"`
	PjRegimeTributario  *int    `db:"pj_regimetributario"`
	PjInscricaoEstadual *string `db:"pj_inscricaoestadual"`

	FID            *string `db:"f_id"`
	FBanco         *string `db:"f_banco"`
	FCodigoBanco   *int    `db:"f_codigobanco"`
	FAgencia       *string `db:"f_agencia"`
	FDigitoAgencia *string `db:"f_digitoagencia"`
	FContaCorrente *string `db:"f_contacorrente"`
	FDigitoConta   *string `db:"f_digitoconta"`
	FFavorecido    *string `db:"f_favorecido"`
	FCPFCNPJ       *string `db:"f_cpfcnpj"`
	FClasseRisco   *int    `db:"f_classerisco"`

	CID            *string `db:"c_id"`
	COrgaoPublico  *int    `db:"c_orgao_publico"`
	CIdTipoCliente *int    `db:"c_id_tipo_cliente"`

	TcID         *string `db:"tc_id"`
	TcNormal     *bool   `db:"tc_normal"`
	TcConsumidor *bool   `db:"tc_consumidor"`
}

func (r PessoaQueryResult) MapPessoaFisica() PessoaFisicaResponse {
	return PessoaFisicaResponse{
		ID:   *r.PfID,
		Nome: derefString(r.PfNome),
		CPF:  derefString(r.PfCPF),
		RG:   derefString(r.PfRG),
	}
}

func (r PessoaQueryResult) MapPessoaJuridica() PessoaJuridicaResponse {
	return PessoaJuridicaResponse{
		ID:                *r.PjID,
		RazaoSocial:       derefString(r.PjRazaoSocial),
		NomeFantasia:      derefString(r.PjNomeFantasia),
		CNPJ:              derefString(r.PjCNPJ),
		RegimeTributario:  enums.RegimeTributario(derefInt(r.PjRegimeTributario)),
		InscricaoEstadual: derefString(r.PjInscricaoEstadual),
	}
}

func (r PessoaQueryResult) MapFinanceiro() dto.FinanceiroResponse {
	return dto.FinanceiroResponse{
		ID:            *r.FID,
		Banco:         derefString(r.FBanco),
		CodigoBanco:   derefInt(r.FCodigoBanco),
		Agencia:       derefString(r.FAgencia),
		DigitoAgencia: derefString(r.FDigitoAgencia),
		ContaCorrente: derefString(r.FContaCorrente),
		DigitoConta:   derefString(r.FDigitoConta),
		Favorecido:    derefString(r.FFavorecido),
		CPFCNPJ:       derefString(r.FCPFCNPJ),
		ClasseRisco:   enums.ClasseRisco(derefInt(r.FClasseRisco)),
	}
}

func (r PessoaQueryResult) MapCliente() dto.ClienteResponse {
	cliente := dto.ClienteResponse{
		ID:           *r.CID,
		OrgaoPublico: enums.OrgaoPublico(derefInt(r.COrgaoPublico)),
	}

	if r.TcID != nil {
		cliente.TipoCliente = dto.TipoClienteResponse{
			ID:         *r.TcID,
			Normal:     derefBool(r.TcNormal),
			Consumidor: derefBool(r.TcConsumidor),
		}
	}
	return cliente
}

func (r PessoaQueryResult) ConvertLojas() []int {
	result := make([]int, len(r.Lojas))
	for i, v := range r.Lojas {
		result[i] = int(v)
	}
	return result
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

func derefBool(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}
