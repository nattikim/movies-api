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

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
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
            name TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS actors(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
            birth_date TEXT NOT NULL
		);
	`
	_, err := db.Exec(createBaseTablesQuery)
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
	return err
}
