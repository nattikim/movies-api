package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func OpenAndMigrate(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		log.Fatalf("open database: %v", err)
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		log.Fatalf("ping database: %v", err)
		return nil, fmt.Errorf("ping database: %w", err)
		// logs only if error accures
	}
	// logging success
	log.Println("Database connection successful", path)

	// if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
	// 	db.Close()
	// 	return nil, fmt.Errorf("enable foreign keys: %w", err)
	// }

	// if err := migrate(db); err != nil {
	// 	db.Close()
	// 	return nil, fmt.Errorf("migrate database: %w", err)
	// }

	return db, nil
}
