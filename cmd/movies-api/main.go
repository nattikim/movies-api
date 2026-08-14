package main

import (
	"log"
	"movies-api/internal/config"
	"movies-api/internal/database"
)

func main() {
	cfg := config.Load()
	db, err := database.OpenAndMigrate(cfg.DatabasePath) // db is type of *sql.DB
	if err != nil {
		log.Fatal("Error:", err)
	}
	defer db.Close()
	_ = cfg // TODO: remove when cfg is in use
}
