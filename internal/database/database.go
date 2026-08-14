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
		return nil, fmt.Errorf("open database: %w", err)
	}
  db.SetMaxOpenConns(1)
  db.SetMaxIdleConns(1)
  
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
		// logs only if error accures
	}
	// logging success
	log.Println("Database connection successful", path)

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	// TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST
	// if err = executeInsertTest(db); err != nil {
	// 	db.Close()
	// 	return nil, fmt.Errorf("insert error: %w", err)
	// }
	// if err = retrieveValueFromDb(db); err != nil {
	// 	db.Close()
	// 	return nil, fmt.Errorf("retrieve error: %w", err)
	// }
	// TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST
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

// TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST
// func executeInsertTest(db *sql.DB) error {
// 	insertMovieQuery := `
// 	INSERT into movies (title,release_year,duration)
// 	VALUES (?,?,?)`

// 	insertGenreQuery := `
// 	INSERT into genres (name)
// 	VALUES (?)`

// 	insertActorQuery := `
// 	INSERT into actors (name,birth_date)
// 	VALUES (?,?)`

// 	_, err := db.Exec(insertMovieQuery, "title1", 2026, 1)
// 	_, err = db.Exec(insertMovieQuery, "title2", 2027, 2)
// 	_, err = db.Exec(insertGenreQuery, "genre1")
// 	_, err = db.Exec(insertGenreQuery, "genre2")
// 	_, err = db.Exec(insertActorQuery, "John Doe", "01-01-2000")
// 	_, err = db.Exec(insertActorQuery, "Jane Doe", "02-02-2002")

// 	return err
// }

//     TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST TEST

// func retrieveValueFromDb(db *sql.DB) error {
// 	movies, err := db.Exec(`
// 	Select * from movies`)
// 	genres, err := db.Exec(`
// 	Select * from genres`)
// 	actors, err := db.Exec(`
// 	Select * from actors`)
// 	movieGenresJoinTable, err := db.Exec(`
// 	Select * from movie_genres`)
// 	movieActorsJoinTable, err := db.Exec(`
// 	Select * from movie_genres`)
// 	// just getting sql.Result its not a go object
// 	fmt.Println("movies", movies)
// 	fmt.Println("genres", genres)
// 	fmt.Println("actors", actors)
// 	fmt.Println("movieGenresJoinTable", movieGenresJoinTable)
// 	fmt.Println("movieActorsJoinTable", movieActorsJoinTable)
// 	return err
// }
