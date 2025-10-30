package pessoa

import (
	valueobjectspessoa "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/pessoa/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type PessoaJuridica struct {
	ID                valueobjects.ID
	RazaoSocial       valueobjectspessoa.RazaoSocial
	NomeFantasia      valueobjectspessoa.NomeFantasia
	CNPJ              valueobjectspessoa.CNPJ
	RegimeTributario  enums.RegimeTributario
	InscricaoEstadual valueobjectspessoa.InscricaoEstadual
}

func NewPessoaJuridica(razaoSocial, nomeFantasia, cnpj string, regime enums.RegimeTributario, inscricaoEstadual string) (*PessoaJuridica, error) {
	createVO := func(createFunc func(string) (any, error), value string, _ string) (any, error) {
		result, err := createFunc(value)
		if err != nil {
			return nil, err
		}
		return result, nil
	}

	razaoSocialVO, err := createVO(func(s string) (any, error) { return valueobjectspessoa.NewRazaoSocial(s) }, razaoSocial, "razão social")
	if err != nil {
		return nil, err
	}

	nomeFantasiaVO, err := createVO(func(s string) (any, error) { return valueobjectspessoa.NewNomeFantasia(s) }, nomeFantasia, "nome fantasia")
	if err != nil {
		return nil, err
	}

	cnpjVO, err := createVO(func(s string) (any, error) { return valueobjectspessoa.NewCNPJ(s) }, cnpj, "CNPJ")
	if err != nil {
		return nil, err
	}

	var ieVO valueobjectspessoa.InscricaoEstadual
	if inscricaoEstadual != "" {
		ie, err := createVO(func(s string) (any, error) { return valueobjectspessoa.NewInscricaoEstadual(s) }, inscricaoEstadual, "inscrição estadual")
		if err != nil {
			return nil, err
		}
		ieVO = ie.(valueobjectspessoa.InscricaoEstadual)
	} else {
		ie, err := valueobjectspessoa.NewInscricaoEstadual("")
		if err != nil {
			return nil, err
		}
		ieVO = ie
	}

	return &PessoaJuridica{
		ID:                valueobjects.GenerateID(),
		RazaoSocial:       razaoSocialVO.(valueobjectspessoa.RazaoSocial),
		NomeFantasia:      nomeFantasiaVO.(valueobjectspessoa.NomeFantasia),
		CNPJ:              cnpjVO.(valueobjectspessoa.CNPJ),
		RegimeTributario:  regime,
		InscricaoEstadual: ieVO,
	}, nil
}
