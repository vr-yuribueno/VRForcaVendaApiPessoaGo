package services

import (
	"context"
	"errors"

	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/repositories"
	dto "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto"
	dtoPessoa "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto/pessoa"
	l "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type PessoaService struct {
	pessoaRepo repositories.PessoaRepository
	logger     l.Logger
}

func NewPessoaService(pessoaRepo repositories.PessoaRepository, logger l.Logger) *PessoaService {
	return &PessoaService{
		pessoaRepo: pessoaRepo,
		logger:     logger,
	}
}

func (s *PessoaService) CountCpfCnpj(ctx context.Context, cpfCnpj string) (dtoPessoa.PessoaAlreadyRegisteredResponse, error) {
	response, err := s.pessoaRepo.CountCpfCnpj(ctx, cpfCnpj)
	if err != nil {
		s.logger.LogError("Não foi possível realizar a operação", err)
		return dtoPessoa.PessoaAlreadyRegisteredResponse{}, err
	}
	return response, nil
}

func (s *PessoaService) validateEnderecoPrincipal(enderecos []dto.EnderecoRequest) error {
	if len(enderecos) == 0 {
		return nil
	}

	hasPrincipal := false
	for _, endereco := range enderecos {
		if endereco.TipoEndereco == enums.TipoEnderecoPrincipal {
			hasPrincipal = true
			break
		}
	}

	if !hasPrincipal {
		return errors.New("deve haver um endereço principal")
	}

	return nil
}

func (s *PessoaService) CreatePerson(ctx context.Context, req dtoPessoa.PessoaRequest) (dtoPessoa.PessoaResponse, error) {
	var documento string

	if req.IDTipoPessoa == enums.TipoPessoaFisica {
		documento = req.PessoaFisica.CPF
	} else {
		documento = req.PessoaJuridica.CNPJ
	}

	if documento != "" {
		countResponse, err := s.CountCpfCnpj(ctx, documento)
		if err != nil {
			s.logger.LogError("Erro ao verificar documento existente", err)
			return dtoPessoa.PessoaResponse{}, err
		}

		if countResponse.Count > 0 {
			return dtoPessoa.PessoaResponse{}, errors.New("documento já existe")
		}
	}

	err := s.validateEnderecoPrincipal(req.Enderecos)
	if err != nil {
		return dtoPessoa.PessoaResponse{}, err
	}

	response, err := s.pessoaRepo.Create(ctx, req)
	if err != nil {
		s.logger.LogError("Erro ao criar pessoa", err)
		return dtoPessoa.PessoaResponse{}, err
	}

	return response, nil
}

func (s *PessoaService) FindAll(ctx context.Context) ([]dtoPessoa.PessoaResponse, error) {
    response, err := s.pessoaRepo.FindAll(ctx)
    if err != nil {
        s.logger.LogError("Não foi possível realizar a operação", err)
        return nil, err
    }
    return response, nil
}
