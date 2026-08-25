package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// OpenAndMigrate is creating tables into database if they does not exist
// Its working like .sql file embedding required tables into database when program works
func OpenAndMigrate(path string) (*sql.DB, error) {
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	log.Println("Database connection successful", path)

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	if err := InsertSampleData(db); err != nil {
		log.Printf("Warning: sample data insert: %v", err)
	}

	return db, nil
}
func migrate(db *sql.DB) error {
	createBaseTablesQuery := `
		CREATE TABLE IF NOT EXISTS movies(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            release_year INTEGER NOT NULL,
            duration INTEGER NOT NULL
		);
		CREATE TABLE IF NOT EXISTS genres(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL UNIQUE COLLATE NOCASE
		);
		CREATE TABLE IF NOT EXISTS actors(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
            birth_date TEXT NOT NULL
		);
	`
	_, err := db.Exec(createBaseTablesQuery)
	if err != nil {
		return fmt.Errorf("create base tables query: %w", err)
	}
	createJoinTablesQuery := `
		CREATE TABLE IF NOT EXISTS movie_genres (
            movie_id INTEGER NOT NULL,
            genre_id INTEGER NOT NULL,

            PRIMARY KEY (movie_id, genre_id),

            FOREIGN KEY (movie_id)
                REFERENCES movies(id),

            FOREIGN KEY (genre_id)
                REFERENCES genres(id)
        );

        CREATE TABLE IF NOT EXISTS movie_actors (
            movie_id INTEGER NOT NULL,
            actor_id INTEGER NOT NULL,

            PRIMARY KEY (movie_id, actor_id),

            FOREIGN KEY (movie_id)
                REFERENCES movies(id),

            FOREIGN KEY (actor_id)
                REFERENCES actors(id)
        );`

	_, err = db.Exec(createJoinTablesQuery)
	if err != nil {
		return fmt.Errorf("create join tables query: %w", err)
	}
	return nil
}
