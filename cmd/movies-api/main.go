package main

import (
	"log"
	"movies-api/internal/api"
	"movies-api/internal/config"
	"movies-api/internal/database"
)

func main() {
	cfg := config.Load()

	db, err := database.OpenAndMigrate(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Error: ", err)
	}
	defer db.Close()

	if err = api.Run(cfg.Port, db); err != nil {
		log.Fatal("Error: ", err)
	}
}
