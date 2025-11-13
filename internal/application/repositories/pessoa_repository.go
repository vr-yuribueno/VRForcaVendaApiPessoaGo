package repositories

import (
	"context"

	dtoPessoa "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto/pessoa"
)

type PessoaRepository interface {
	Create(ctx context.Context, req dtoPessoa.PessoaRequest) (dtoPessoa.PessoaResponse, error)
	CountCpfCnpj(ctx context.Context, cpfCnpj string) (dtoPessoa.PessoaAlreadyRegisteredResponse, error)
	FindAll(ctx context.Context) ([]dtoPessoa.PessoaResponse, error)
}
