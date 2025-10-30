package database

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/config"
	logger "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
)

type Database struct {
	DB     *sqlx.DB
	Logger *logger.ConsoleLogger
}

func NewDatabaseConnection(dbConfig *config.DatabaseConfig, appLogger *logger.ConsoleLogger) (*Database, error) {
	connectionString := buildConnectionString(dbConfig)

	db, err := sqlx.Connect("postgres", connectionString)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	appLogger.LogInfo("Successfully connected to PostgreSQL")

	return &Database{
		DB:     db,
		Logger: appLogger,
	}, nil
}

func buildConnectionString(config *config.DatabaseConfig) string {
	return "user=" + config.User().String() +
		" dbname=" + config.DatabaseName().String() +
		" sslmode=" + config.SSLMode().String() +
		" password=" + config.Password().String() +
		" host=" + config.Host().String() +
		" port=" + config.Port().String()
}

func (d *Database) Close() error {
	if d.DB != nil {
		d.Logger.LogInfo("🔌 Closing database connection")
		return d.DB.Close()
	}
	return nil
}

func (d *Database) Ping() error {
	return d.DB.Ping()
}

func (d *Database) HealthCheck() bool {
	err := d.Ping()
	if err != nil {
		d.Logger.LogError("❌ Database health check failed", err)
		return false
	}
	return true
}
