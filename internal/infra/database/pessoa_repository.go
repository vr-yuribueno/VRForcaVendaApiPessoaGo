package database

import (
	"context"
	"regexp"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/repositories"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto"
	dtoPessoa "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto/pessoa"
	l "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type PessoaRepositoryImpl struct {
	db     *sqlx.DB
	logger l.Logger
}

func NewPessoaRepository(db *sqlx.DB, logger l.Logger) repositories.PessoaRepository {
	return &PessoaRepositoryImpl{db: db, logger: logger}
}

func (r *PessoaRepositoryImpl) CountCpfCnpj(ctx context.Context, cpfCnpj string) (dtoPessoa.PessoaAlreadyRegisteredResponse, error) {
	cleanCpfCnpj := sanitizeCpfCnpj(cpfCnpj)
	query := `SELECT COUNT(*) FROM pessoa p LEFT JOIN pessoafisica pf ON p.idpessoafisica = pf.id LEFT JOIN pessoajuridica pj ON p.idpessoajuridica = pj.id WHERE (pf.cpf = $1 OR pj.cnpj = $1)`

	var count int64
	err := r.db.GetContext(ctx, &count, query, cleanCpfCnpj)
	if err != nil {
		r.logger.LogError("Erro ao verificar registro", err)
		return dtoPessoa.PessoaAlreadyRegisteredResponse{}, err
	}

	return dtoPessoa.PessoaAlreadyRegisteredResponse{Count: count}, nil
}
func (r *PessoaRepositoryImpl) FindAll(ctx context.Context) ([]dtoPessoa.PessoaResponse, error) {
	query := `
        SELECT 
            p.id, p.idtipocontribuinte, p.idtipopessoa, p.ativo, p.lojas,
            pf.id as pf_id, pf.nome as pf_nome, pf.cpf as pf_cpf, pf.rg as pf_rg,
            pj.id as pj_id, pj.razaosocial as pj_razaosocial, pj.nomefantasia as pj_nomefantasia, 
            pj.cnpj as pj_cnpj, pj.regimetributario as pj_regimetributario, pj.inscricaoestadual as pj_inscricaoestadual,
            f.id as f_id, f.banco as f_banco, f.codigobanco as f_codigobanco, f.agencia as f_agencia,
            f."digitoAgencia" as f_digitoagencia, f.contacorrente as f_contacorrente, f.digitoconta as f_digitoconta,
            f.favorecido as f_favorecido, f.cpfcnpj as f_cpfcnpj, f."classeRisco" as f_classerisco,
            c.id as c_id, c.orgao_publico as c_orgao_publico, c.id_tipo_cliente as c_id_tipo_cliente,
            tc.id as tc_id, tc.normal as tc_normal, tc.consumidor as tc_consumidor
        FROM pessoa p
        LEFT JOIN pessoafisica pf ON p.idpessoafisica = pf.id
        LEFT JOIN pessoajuridica pj ON p.idpessoajuridica = pj.id
        LEFT JOIN financeiro f ON p.idfinanceiro = f.id
        LEFT JOIN cliente c ON p.idcliente = c.id
        LEFT JOIN tipo_cliente tc ON c.id_tipo_cliente = tc.id`

	var results []dtoPessoa.PessoaQueryResult
	err := r.db.SelectContext(ctx, &results, query)
	if err != nil {
		r.logger.LogError("Erro ao buscar pessoas", err)
		return nil, err
	}

	pessoas := make([]dtoPessoa.PessoaResponse, len(results))
	for i, result := range results {
		pessoa := dtoPessoa.PessoaResponse{
			ID:                 result.ID,
			IDTipoContribuinte: enums.TipoContribuinte(result.IDTipoContribuinte),
			IDTipoPessoa:       enums.TipoPessoa(result.IDTipoPessoa),
			Ativo:              result.Ativo,
			Lojas:              result.ConvertLojas(),
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}

		if result.PfID != nil {
			pessoa.PessoaFisica = result.MapPessoaFisica()
		}

		if result.PjID != nil {
			pessoa.PessoaJuridica = result.MapPessoaJuridica()
		}

		if result.FID != nil {
			pessoa.Financeiro = result.MapFinanceiro()
		}

		if result.CID != nil {
			pessoa.Cliente = result.MapCliente()
		}

		enderecos, err := r.buscarEnderecosPorPessoa(ctx, pessoa.ID)
		if err != nil {
			return nil, err
		}
		pessoa.Enderecos = enderecos

		contatos, err := r.buscarContatosPorPessoa(ctx, pessoa.ID)
		if err != nil {
			return nil, err
		}
		pessoa.Contatos = contatos

		pessoas[i] = pessoa
	}

	return pessoas, nil
}

func (r *PessoaRepositoryImpl) buscarEnderecosPorPessoa(ctx context.Context, pessoaID string) ([]dto.EnderecoResponse, error) {
	query := `SELECT id, rua, cep, numero, complemento, bairro, idcidade, cidade, idestado, "tipoEndereco" as tipoendereco, idpessoa, "idRegiaoTrabalho" as idregiaotrabalho FROM endereco WHERE idpessoa = $1`
	var enderecos []dto.EnderecoResponse
	err := r.db.SelectContext(ctx, &enderecos, query, pessoaID)
	return enderecos, err
}

func (r *PessoaRepositoryImpl) buscarContatosPorPessoa(ctx context.Context, pessoaID string) ([]dto.ContatoResponse, error) {
	query := `SELECT id, nome, email, tipo_contato, telefone, celular, whatsapp, idpessoa FROM contato WHERE idpessoa = $1`
	var contatos []dto.ContatoResponse
	err := r.db.SelectContext(ctx, &contatos, query, pessoaID)
	return contatos, err
}
func (r *PessoaRepositoryImpl) Create(ctx context.Context, req dtoPessoa.PessoaRequest) (dtoPessoa.PessoaResponse, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		r.logger.LogError("Erro ao iniciar transação", err)
		return dtoPessoa.PessoaResponse{}, err
	}
	defer tx.Rollback()

	var idPessoaFisica, idPessoaJuridica, idFinanceiro, idCliente *int

	if req.IDTipoPessoa == enums.TipoPessoaFisica && !isZeroValue(req.PessoaFisica) {
		queryPessoaFisica := `INSERT INTO pessoafisica (nome, cpf, rg) 
                              VALUES ($1, $2, $3) RETURNING id`
		var pfId int
		err = tx.GetContext(ctx, &pfId, queryPessoaFisica,
			req.PessoaFisica.Nome,
			req.PessoaFisica.CPF,
			req.PessoaFisica.RG)
		if err != nil {
			r.logger.LogError("Erro ao criar pessoa física", err)
			return dtoPessoa.PessoaResponse{}, err
		}
		idPessoaFisica = &pfId
	}

	if req.IDTipoPessoa == enums.TipoPessoaJuridica && !isZeroValue(req.PessoaJuridica) {
		queryPessoaJuridica := `INSERT INTO pessoajuridica 
                               (razaosocial, nomefantasia, cnpj, regimetributario, inscricaoestadual) 
                               VALUES ($1, $2, $3, $4, $5) RETURNING id`
		var pjId int
		err = tx.GetContext(ctx, &pjId, queryPessoaJuridica,
			req.PessoaJuridica.RazaoSocial,
			req.PessoaJuridica.NomeFantasia,
			req.PessoaJuridica.CNPJ,
			req.PessoaJuridica.RegimeTributario,
			req.PessoaJuridica.InscricaoEstadual)
		if err != nil {
			r.logger.LogError("Erro ao criar pessoa jurídica", err)
			return dtoPessoa.PessoaResponse{}, err
		}
		idPessoaJuridica = &pjId
	}

	if !isZeroValue(req.Financeiro) {
		queryFinanceiro := `INSERT INTO financeiro 
                           (banco, codigobanco, agencia, "digitoAgencia", 
                            contacorrente, digitoconta, favorecido, cpfcnpj, "classeRisco") 
                           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`
		var fId int
		err = tx.GetContext(ctx, &fId, queryFinanceiro,
			req.Financeiro.Banco,
			req.Financeiro.CodigoBanco,
			req.Financeiro.Agencia,
			req.Financeiro.DigitoAgencia,
			req.Financeiro.ContaCorrente,
			req.Financeiro.DigitoConta,
			req.Financeiro.Favorecido,
			req.Financeiro.CPFCNPJ,
			req.Financeiro.ClasseRisco)
		if err != nil {
			r.logger.LogError("Erro ao criar financeiro", err)
			return dtoPessoa.PessoaResponse{}, err
		}
		idFinanceiro = &fId
	}

	if !isZeroValue(req.Cliente) {
		queryTipoCliente := `INSERT INTO tipo_cliente (normal, consumidor) 
                        VALUES ($1, $2) RETURNING id`
		var tipoClienteId int
		err = tx.GetContext(ctx, &tipoClienteId, queryTipoCliente,
			req.Cliente.TipoCliente.Normal,
			req.Cliente.TipoCliente.Consumidor)
		if err != nil {
			r.logger.LogError("Erro ao criar tipo cliente", err)
			return dtoPessoa.PessoaResponse{}, err
		}

		queryCliente := `INSERT INTO cliente (id_tipo_cliente, orgao_publico) 
                               VALUES ($1, $2) RETURNING id`
		var cId int
		err = tx.GetContext(ctx, &cId, queryCliente,
			tipoClienteId,
			req.Cliente.OrgaoPublico)
		if err != nil {
			r.logger.LogError("Erro ao criar cliente", err)
			return dtoPessoa.PessoaResponse{}, err
		}
		idCliente = &cId
	}

	queryPessoa := `INSERT INTO pessoa 
                   (idtipocontribuinte, idtipopessoa, idpessoafisica, idpessoajuridica, 
                    idfinanceiro, idcliente, ativo, lojas) 
                   VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`

	var pessoaId int
	err = tx.GetContext(ctx, &pessoaId, queryPessoa,
		req.IDTipoContribuinte,
		req.IDTipoPessoa,
		idPessoaFisica,
		idPessoaJuridica,
		idFinanceiro,
		idCliente,
		req.Ativo,
		pq.Array(req.Lojas))
	if err != nil {
		r.logger.LogError("Erro ao criar pessoa", err)
		return dtoPessoa.PessoaResponse{}, err
	}

	for _, enderecoReq := range req.Enderecos {
		var idRegiaoTrabalho *int
		if enderecoReq.IdRegiaoTrabalho > 0 {
			idRegiaoTrabalho = &enderecoReq.IdRegiaoTrabalho
		}

		queryEndereco := `INSERT INTO endereco 
                         (idpessoa, rua, cep, numero, complemento, bairro, 
                          idcidade, cidade, idestado, "tipoEndereco", "idRegiaoTrabalho") 
                         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

		_, err = tx.ExecContext(ctx, queryEndereco,
			pessoaId,
			enderecoReq.Rua,
			enderecoReq.CEP,
			enderecoReq.Numero,
			enderecoReq.Complemento,
			enderecoReq.Bairro,
			enderecoReq.IDCidade,
			enderecoReq.Cidade,
			enderecoReq.IDEstado,
			enderecoReq.TipoEndereco,
			idRegiaoTrabalho)
		if err != nil {
			r.logger.LogError("Erro ao criar endereço", err)
			return dtoPessoa.PessoaResponse{}, err
		}
	}

	for _, contatoReq := range req.Contatos {
		queryContato := `INSERT INTO contato 
                        (idpessoa, nome, email, tipo_contato, telefone, celular, whatsapp) 
                        VALUES ($1, $2, $3, $4, $5, $6, $7)`

		_, err = tx.ExecContext(ctx, queryContato,
			pessoaId,
			contatoReq.Nome,
			contatoReq.Email,
			contatoReq.TipoContato,
			contatoReq.Telefone,
			contatoReq.Celular,
			contatoReq.Whatsapp)
		if err != nil {
			r.logger.LogError("Erro ao criar contato", err)
			return dtoPessoa.PessoaResponse{}, err
		}
	}

	if err = tx.Commit(); err != nil {
		r.logger.LogError("Erro ao confirmar transação", err)
		return dtoPessoa.PessoaResponse{}, err
	}

	response := r.buildResponse(req)
	return response, nil
}

func (r *PessoaRepositoryImpl) buildResponse(req dtoPessoa.PessoaRequest) dtoPessoa.PessoaResponse {
	response := dtoPessoa.PessoaResponse{
		ID:                 valueobjects.GenerateID().String(),
		IDTipoContribuinte: req.IDTipoContribuinte,
		IDTipoPessoa:       req.IDTipoPessoa,
		Ativo:              req.Ativo,
		Lojas:              req.Lojas,
	}

	if !isZeroValue(req.PessoaFisica) {
		response.PessoaFisica = dtoPessoa.PessoaFisicaResponse{
			ID:   valueobjects.GenerateID().String(),
			Nome: req.PessoaFisica.Nome,
			CPF:  req.PessoaFisica.CPF,
			RG:   req.PessoaFisica.RG,
		}
	}

	if !isZeroValue(req.PessoaJuridica) {
		response.PessoaJuridica = dtoPessoa.PessoaJuridicaResponse{
			ID:                valueobjects.GenerateID().String(),
			RazaoSocial:       req.PessoaJuridica.RazaoSocial,
			NomeFantasia:      req.PessoaJuridica.NomeFantasia,
			CNPJ:              req.PessoaJuridica.CNPJ,
			RegimeTributario:  req.PessoaJuridica.RegimeTributario,
			InscricaoEstadual: req.PessoaJuridica.InscricaoEstadual,
		}
	}

	if !isZeroValue(req.Financeiro) {
		response.Financeiro = dto.FinanceiroResponse{
			ID:            valueobjects.GenerateID().String(),
			Banco:         req.Financeiro.Banco,
			CodigoBanco:   req.Financeiro.CodigoBanco,
			Agencia:       req.Financeiro.Agencia,
			DigitoAgencia: req.Financeiro.DigitoAgencia,
			ContaCorrente: req.Financeiro.ContaCorrente,
			DigitoConta:   req.Financeiro.DigitoConta,
			Favorecido:    req.Financeiro.Favorecido,
			CPFCNPJ:       req.Financeiro.CPFCNPJ,
			ClasseRisco:   req.Financeiro.ClasseRisco,
		}
	}

	if !isZeroValue(req.Cliente) {
		response.Cliente = dto.ClienteResponse{
			ID:           valueobjects.GenerateID().String(),
			OrgaoPublico: req.Cliente.OrgaoPublico,
			TipoCliente: dto.TipoClienteResponse{
				ID:         valueobjects.GenerateID().String(),
				Normal:     req.Cliente.TipoCliente.Normal,
				Consumidor: req.Cliente.TipoCliente.Consumidor,
			},
		}
	}

	response.Enderecos = make([]dto.EnderecoResponse, 0, len(req.Enderecos))
	for _, endReq := range req.Enderecos {
		endResponse := dto.EnderecoResponse{
			ID:               valueobjects.GenerateID().String(),
			Rua:              endReq.Rua,
			CEP:              endReq.CEP,
			Numero:           endReq.Numero,
			Complemento:      endReq.Complemento,
			Bairro:           endReq.Bairro,
			IDCidade:         endReq.IDCidade,
			Cidade:           endReq.Cidade,
			IDEstado:         endReq.IDEstado,
			TipoEndereco:     endReq.TipoEndereco,
			IdRegiaoTrabalho: endReq.IdRegiaoTrabalho,
		}
		response.Enderecos = append(response.Enderecos, endResponse)
	}

	response.Contatos = make([]dto.ContatoResponse, 0, len(req.Contatos))
	for _, contReq := range req.Contatos {
		contResponse := dto.ContatoResponse{
			ID:          valueobjects.GenerateID().String(),
			Celular:     contReq.Celular,
			Telefone:    contReq.Telefone,
			Whatsapp:    contReq.Whatsapp,
			TipoContato: contReq.TipoContato,
		}
		response.Contatos = append(response.Contatos, contResponse)
	}

	return response
}

func sanitizeCpfCnpj(cpfCnpj string) string {
	re := regexp.MustCompile(`[^\d]`)
	return re.ReplaceAllString(cpfCnpj, "")
}

func isZeroValue[T comparable](v T) bool {
	var zero T
	return v == zero
}
