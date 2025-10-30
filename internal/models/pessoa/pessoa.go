package pessoa

import (
	"errors"

	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/cliente"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/contato"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/endereco"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/financeiro"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type Pessoa struct {
	ID                 valueobjects.ID
	IDTipoContribuinte enums.TipoContribuinte
	IDTipoPessoa       enums.TipoPessoa
	PessoaFisica       PessoaFisica
	PessoaJuridica     PessoaJuridica
	Endereco           endereco.Endereco
	Financeiro         financeiro.Financeiro
	Contatos           []contato.Contato
	Cliente            cliente.Cliente
	Ativo              valueobjects.Ativo
	Lojas              valueobjects.Lojas
}

func NewPessoa(IDTipoContribuinte enums.TipoContribuinte, IDTipoPessoa enums.TipoPessoa) *Pessoa {
	lojas, _ := valueobjects.NewLojas(make([]int, 0))

	return &Pessoa{
		ID:                 valueobjects.GenerateID(),
		IDTipoContribuinte: IDTipoContribuinte,
		IDTipoPessoa:       IDTipoPessoa,
		Contatos:           make([]contato.Contato, 0),
		Ativo:              valueobjects.NewAtivo(true),
		Lojas:              lojas,
	}
}

func isZeroValue[T comparable](v T) bool {
	var zero T
	return v == zero
}

func (p *Pessoa) Validate() error {
	hasPessoaFisica := !isZeroValue(p.PessoaFisica)
	hasPessoaJuridica := !isZeroValue(p.PessoaJuridica)

	if hasPessoaFisica && hasPessoaJuridica {
		return errors.New("apenas um tipo de pessoa pode ser fornecido: física ou jurídica, nunca os dois")
	}

	if !hasPessoaFisica && !hasPessoaJuridica {
		return errors.New("é obrigatório fornecer um tipo de pessoa: física ou jurídica")
	}

	if p.IDTipoPessoa == enums.TipoPessoaFisica && !hasPessoaFisica {
		return errors.New("pessoa física é obrigatória para tipo pessoa física")
	}

	if p.IDTipoPessoa == enums.TipoPessoaJuridica && !hasPessoaJuridica {
		return errors.New("pessoa jurídica é obrigatória para tipo pessoa jurídica")
	}

	if p.IDTipoPessoa == enums.TipoPessoaFisica && hasPessoaJuridica {
		return errors.New("inconsistência: tipo pessoa física definido, mas pessoa jurídica fornecida")
	}

	if p.IDTipoPessoa == enums.TipoPessoaJuridica && hasPessoaFisica {
		return errors.New("inconsistência: tipo pessoa jurídica definido, mas pessoa física fornecida")
	}

	if !p.Lojas.IsEmpty() && p.Lojas.Count() > 50 {
		return errors.New("pessoa não pode estar associada a mais de 50 lojas")
	}

	return nil
}

func (p *Pessoa) SetAtivo(ativo bool) {
	p.Ativo = valueobjects.NewAtivo(ativo)
}

func (p *Pessoa) IsAtivo() bool {
	return p.Ativo.IsActive()
}

func (p *Pessoa) SetLojas(lojas []int) error {
	lojasVO, err := valueobjects.NewLojas(lojas)
	if err != nil {
		return err
	}
	p.Lojas = lojasVO
	return nil
}

func (p *Pessoa) GetLojas() []int {
	return p.Lojas.Value()
}

func (p *Pessoa) AddLoja(lojaId int) error {
	if lojaId <= 0 {
		return errors.New("ID da loja deve ser um valor positivo")
	}

	if p.Lojas.Contains(lojaId) {
		return errors.New("loja já está associada à pessoa")
	}

	currentLojas := p.Lojas.Value()
	currentLojas = append(currentLojas, lojaId)

	return p.SetLojas(currentLojas)
}

func (p *Pessoa) RemoveLoja(lojaId int) error {
	if !p.Lojas.Contains(lojaId) {
		return errors.New("loja não está associada à pessoa")
	}

	currentLojas := p.Lojas.Value()
	var newLojas []int

	for _, loja := range currentLojas {
		if loja != lojaId {
			newLojas = append(newLojas, loja)
		}
	}

	return p.SetLojas(newLojas)
}
