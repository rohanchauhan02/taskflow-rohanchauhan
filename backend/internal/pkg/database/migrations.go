package database

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/config"
)

func RunMigrations(cfg config.ImmutableConfig) {
	dbConf := cfg.GetDBConf()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbConf.User, dbConf.Password, dbConf.Host, dbConf.Port, dbConf.Name, dbConf.SSLMode)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Errorf("Could not open DB for migrations: %v", err)
		panic(err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Errorf("Could not set goose dialect: %v", err)
		panic(err)
	}

	// Goose expects migrations in a specific format or directory.
	// By default it looks for .sql files.
	// We might need to rename files to match goose's expectations
	// (usually YYYYMMDDHHMMSS or sequence numbers)
	if err := goose.Up(db, "database/migrations"); err != nil {
		log.Errorf("Could not run goose up: %v", err)
		panic(err)
	}

	log.Info("Migrations ran successfully via Goose")
}
