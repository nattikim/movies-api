package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func OpenAndMigrate(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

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
