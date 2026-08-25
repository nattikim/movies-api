package database

import (
	"database/sql"
	"fmt"
	"log"
)

// InsertSampleData adds sample data if the movies table is empty.
func InsertSampleData(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM movies").Scan(&count)
	if err != nil {
		return fmt.Errorf("check movies count: %w", err)
	}

	if count > 0 {
		return nil // Sample data already exists
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin sample data tx: %w", err)
	}
	defer tx.Rollback()

	// 1. Sample Genres (6 genres)
	genres := []string{
		"Sci-Fi",   // ID 1
		"Action",   // ID 2
		"Drama",    // ID 3
		"Comedy",   // ID 4
		"Thriller", // ID 5
		"Crime",    // ID 6
	}
	for _, g := range genres {
		if _, err := tx.Exec("INSERT OR IGNORE INTO genres (name) VALUES (?)", g); err != nil {
			return fmt.Errorf("sample genre %s: %w", g, err)
		}
	}

	// 2. Sample Actors (16 actors)
	actors := []struct {
		Name      string
		BirthDate string
	}{
		{"Tom Hanks", "1956-07-09"},           // 1
		{"Leonardo DiCaprio", "1974-11-11"},   // 2
		{"Keanu Reeves", "1964-09-02"},        // 3
		{"Meryl Streep", "1949-06-22"},        // 4
		{"Morgan Freeman", "1937-06-01"},      // 5
		{"Christian Bale", "1974-01-30"},      // 6
		{"Cillian Murphy", "1976-05-25"},      // 7
		{"Matthew McConaughey", "1969-11-04"}, // 8
		{"Anne Hathaway", "1982-11-12"},       // 9
		{"Brad Pitt", "1963-12-18"},           // 10
		{"Scarlett Johansson", "1984-11-22"},  // 11
		{"Robert Downey Jr.", "1965-04-04"},   // 12
		{"Al Pacino", "1940-04-25"},           // 13
		{"Robert De Niro", "1943-08-17"},      // 14
		{"Emma Stone", "1988-11-06"},          // 15
		{"Ryan Gosling", "1980-11-12"},        // 16
	}
	for _, a := range actors {
		if _, err := tx.Exec("INSERT INTO actors (name, birth_date) VALUES (?, ?)", a.Name, a.BirthDate); err != nil {
			return fmt.Errorf("sample actor %s: %w", a.Name, err)
		}
	}

	// 3. Sample Movies (20 movies of 1972 to 2023)
	movies := []struct {
		Title       string
		ReleaseYear int
		Duration    int
		GenreIDs    []int
		ActorIDs    []int
	}{
		{"The Godfather", 1972, 175, []int{3, 6}, []int{13, 14}},
		{"The Godfather Part II", 1974, 202, []int{3, 6}, []int{13, 14}},
		{"Goodfellas", 1990, 145, []int{3, 6}, []int{14}},
		{"Forrest Gump", 1994, 142, []int{3, 4}, []int{1}},
		{"The Shawshank Redemption", 1994, 142, []int{3, 6}, []int{5}},
		{"Pulp Fiction", 1994, 154, []int{3, 6}, []int{10}},
		{"Titanic", 1997, 195, []int{3}, []int{2}},
		{"The Matrix", 1999, 136, []int{1, 2}, []int{3}},
		{"Fight Club", 1999, 139, []int{3, 5}, []int{10}},
		{"Cast Away", 2000, 143, []int{3}, []int{1}},
		{"The Devil Wears Prada", 2006, 109, []int{3, 4}, []int{4, 9}},
		{"The Dark Knight", 2008, 152, []int{2, 5, 6}, []int{5, 6, 7}},
		{"Mamma Mia!", 2008, 108, []int{4}, []int{4}},
		{"Inception", 2010, 148, []int{1, 2, 5}, []int{2, 7}},
		{"The Wolf of Wall Street", 2013, 180, []int{3, 4, 6}, []int{2, 8}},
		{"Interstellar", 2014, 169, []int{1, 3}, []int{8, 9}},
		{"La La Land", 2016, 128, []int{3, 4}, []int{15, 16}},
		{"Avengers: Endgame", 2019, 181, []int{1, 2}, []int{11, 12}},
		{"Oppenheimer", 2023, 180, []int{3}, []int{7, 12}},
		{"Gladiator", 2000, 155, []int{2, 3}, []int{6}},
	}

	for _, m := range movies {
		res, err := tx.Exec(
			"INSERT INTO movies (title, release_year, duration) VALUES (?, ?, ?)",
			m.Title, m.ReleaseYear, m.Duration,
		)
		if err != nil {
			return fmt.Errorf("sample movie %s: %w", m.Title, err)
		}

		movieID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("last insert id for %s: %w", m.Title, err)
		}

		for _, gid := range m.GenreIDs {
			if _, err := tx.Exec("INSERT OR IGNORE INTO movie_genres (movie_id, genre_id) VALUES (?, ?)", movieID, gid); err != nil {
				return fmt.Errorf("sample movie_genre for movie %d, genre %d: %w", movieID, gid, err)
			}
		}

		for _, aid := range m.ActorIDs {
			if _, err := tx.Exec("INSERT OR IGNORE INTO movie_actors (movie_id, actor_id) VALUES (?, ?)", movieID, aid); err != nil {
				return fmt.Errorf("sample movie_actor for movie %d, actor %d: %w", movieID, aid, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sample data tx: %w", err)
	}

	log.Println("Sample data added: 6 genres, 16 actors, and 20 movies.")
	return nil
}
