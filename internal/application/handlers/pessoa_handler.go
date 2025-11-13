package handlers

import (
	"context"
	"net/http"
	"strings"

	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services"
	dto "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto/pessoa"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/config"
	httplib "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/http"
	l "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
)

type PessoaHandler struct {
	pessoaService services.PessoaService
	logger        l.Logger
}

func NewPessoaHandler(pessoaService services.PessoaService, logger l.Logger) *PessoaHandler {
	return &PessoaHandler{
		pessoaService: pessoaService,
		logger:        logger,
	}
}

func (h *PessoaHandler) RegisterRoutes(router *httplib.Router, config *config.APIConfig) {
	basePath := config.APIBaseURL

	router.HandleFunc("GET "+basePath+"/pessoa-exists/{cpfCnpj}", h.CountCpfCnpjHandler)
	router.HandleFunc("GET "+basePath, h.FindAllHandler)
	router.HandleFunc("POST "+basePath, h.CreatePersonHandler)
}

func (h *PessoaHandler) CountCpfCnpjHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httplib.ErrorResponse(w, http.StatusMethodNotAllowed, nil)
		return
	}

	ctx := context.Background()

	pathParts := strings.Split(r.URL.Path, "/")

	var cpfCnpj string
	for i, part := range pathParts {
		if part == "pessoa-exists" && i+1 < len(pathParts) {
			cpfCnpj = pathParts[i+1]
			break
		}
	}

	if cpfCnpj == "" {
		httplib.JSONResponse(w, http.StatusBadRequest, map[string]string{
			"error": "CPF/CNPJ não fornecido no path da URL",
		})
		return
	}

	response, err := h.pessoaService.CountCpfCnpj(ctx, cpfCnpj)
	if err != nil {
		h.logger.LogError("Erro ao contar CPF/CNPJ: ", err)
		httplib.ErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	existsResponse := map[string]any{
		"count":   response.Count,
		"cpfCnpj": cpfCnpj,
		"message": getExistsMessage(response.Count),
	}

	httplib.JSONResponse(w, http.StatusOK, existsResponse)
}

func (h *PessoaHandler) CreatePersonHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httplib.ErrorResponse(w, http.StatusMethodNotAllowed, nil)
		return
	}

	var pessoaRequest dto.PessoaRequest
	if err := httplib.ParseJSON(r, &pessoaRequest); err != nil {
		h.logger.LogError("Erro ao fazer parse do JSON: ", err)
		httplib.ErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	response, err := h.pessoaService.CreatePerson(r.Context(), pessoaRequest)
	if err != nil {
		h.logger.LogError("Erro ao criar pessoa: ", err)
		httplib.ErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	httplib.SuccessResponse(w, http.StatusCreated, response)
}

func (h *PessoaHandler) FindAllHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httplib.ErrorResponse(w, http.StatusMethodNotAllowed, nil)
		return
	}
	ctx := context.Background()

	response, err := h.pessoaService.FindAll(ctx)

	if err != nil {
		h.logger.LogError("Erro ao procurar informações ", err)
		httplib.ErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	jsonResponse := map[string]any{
		"data": response,
	}

	httplib.JSONResponse(w, http.StatusOK, jsonResponse)
}
func getExistsMessage(count int64) string {
	if count >= 1 {
		return "CPF/CNPJ já cadastrado no sistema"
	}
	return "CPF/CNPJ não encontrado no sistema"
}
