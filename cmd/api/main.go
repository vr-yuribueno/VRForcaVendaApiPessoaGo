package main

import (
	"encoding/json"
	"net/http"

	_ "github.com/lib/pq"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/handlers"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/config"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/database"
	infrahttp "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/http"
	logger "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
)

func main() {
	logger := logger.NewConsoleLogger(true)
	serverConfig, err := config.LoadServerConfig()
	router := infrahttp.NewRouter(logger, false)
	server := infrahttp.NewServer(router, serverConfig, logger)
	dbConfig, err := config.LoadDatabaseConfig()
	db, err := database.NewDatabaseConnection(dbConfig, logger)
	pessoaRepository := database.NewPessoaRepository(db.DB, logger)
	pessoaService := services.NewPessoaService(pessoaRepository, logger)
	pessoaHandler := handlers.NewPessoaHandler(*pessoaService, logger)

	apiConfig, err := config.LoadAPIConfig()

	if err != nil {
		logger.LogError("Failed to load server config: ", err.Error())
	}

	if err != nil {
		logger.LogError("Failed to load database config: ", err.Error())
	}

	if err != nil {
		logger.LogError("Failed to connect to PostgreSQL: ", err.Error())
	}
	defer db.Close()

	router.HandleFunc("GET /health", healthHandler)
	pessoaHandler.RegisterRoutes(router, apiConfig)

	server.Start()
}
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"message": "Server is running",
	})
}
