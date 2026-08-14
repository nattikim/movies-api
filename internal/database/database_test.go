package database

import (
	"database/sql"
	"fmt"
)

func executeInsertTest(db *sql.DB) error {
	insertMovieQuery := `
	INSERT into movies (title,release_year,duration)
	VALUES (?,?,?)`

	insertGenreQuery := `
	INSERT into genres (name)
	VALUES (?)`

	insertActorQuery := `
	INSERT into actors (name,birth_date)
	VALUES (?,?)`

	_, err := db.Exec(insertMovieQuery, "title1", 2026, 1)
	_, err = db.Exec(insertMovieQuery, "title2", 2027, 2)
	_, err = db.Exec(insertGenreQuery, "genre1")
	_, err = db.Exec(insertGenreQuery, "genre2")
	_, err = db.Exec(insertActorQuery, "John Doe", "01-01-2000")
	_, err = db.Exec(insertActorQuery, "Jane Doe", "02-02-2002")

	return err
}

func retrieveValueFromDb(db *sql.DB) error {
	movies, err := db.Exec(`
	Select * from movies`)
	genres, err := db.Exec(`
	Select * from genres`)
	actors, err := db.Exec(`
	Select * from actors`)
	movieGenresJoinTable, err := db.Exec(`
	Select * from movie_genres`)
	movieActorsJoinTable, err := db.Exec(`
	Select * from movie_genres`)
	// just getting sql.Result its not a go object
	fmt.Println("movies", movies)
	fmt.Println("genres", genres)
	fmt.Println("actors", actors)
	fmt.Println("movieGenresJoinTable", movieGenresJoinTable)
	fmt.Println("movieActorsJoinTable", movieActorsJoinTable)
	return err
}
