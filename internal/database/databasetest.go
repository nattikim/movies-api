package database

// func ExecuteInsertTest(db *sql.DB) error {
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
// 	_, err = db.Exec(insertGenreQuery, "Action")
// 	_, err = db.Exec(insertGenreQuery, "Sci-Fi")
// 	_, err = db.Exec(insertActorQuery, "John Doe", "01-01-2001")
// 	_, err = db.Exec(insertActorQuery, "Jane Doe", "02-02-2002")

// 	return err
// }

// func RetrieveValueFromDb(db *sql.DB) error {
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

// func RepoInsertTest(db *sql.DB) {
// 	r1 := repository.NewMovieRepository(db)
// 	r2 := repository.NewGenreRepository(db)
// 	r3 := repository.NewActorRepository(db)
// 	var movie model.MovieRequest
// 	var genre1 model.GenreRequest
// 	var genre2 model.GenreRequest
// 	var actor1 model.ActorRequest
// 	var actor2 model.ActorRequest

// 	movie.Title = "Interstellar"
// 	movie.ReleaseYear = 2000
// 	movie.Duration = 100
// 	genre1.Name = "Action"
// 	genre2.Name = "Sci-Fi"
// 	actor1.BirthDate = "1000"
// 	actor1.Name = "asd"
// 	actor2.Name = "bbb"
// 	actor2.BirthDate = "2000"
// 	r1.CreateMovie(movie)
// 	r2.CreateGenre(genre1)
// 	r2.CreateGenre(genre2)
// 	r3.CreateActor(actor1)
// 	r3.CreateActor(actor2)
// 	r1.AddActorsToMovie(1, []int{1, 2})
// 	r1.AddGenresToMovie(1, []int{1, 2})
// }
// func RepoGetAllTest(db *sql.DB) {
// 	r1 := repository.NewMovieRepository(db)
// 	r2 := repository.NewGenreRepository(db)
// 	r3 := repository.NewActorRepository(db)
// 	movieList, _ := r1.GetAllMovies()
// 	fmt.Println("Movies")
// 	for _, v := range movieList {
// 		fmt.Println(v)
// 	}
// 	fmt.Println("Genres")

// 	genreList, _ := r2.GetAllGenres()
// 	for _, v := range genreList {
// 		fmt.Println(v)
// 	}
// 	fmt.Println("Actors")

// 	actorList, _ := r3.GetAllActors()
// 	for _, v := range actorList {
// 		fmt.Println(v)
// 	}
// }
// func RepoGetByIdTest(db *sql.DB) {
// 	r1 := repository.NewMovieRepository(db)
// 	r2 := repository.NewGenreRepository(db)
// 	r3 := repository.NewActorRepository(db)
// 	var movie model.Movie
// 	var genre model.Genre
// 	var actor model.Actor
// 	movie, _ = r1.GetMovieByID(1)
// 	genre, _ = r2.GetGenreByID(1)
// 	actor, _ = r3.GetActorByID(1)
// 	fmt.Println("movie", movie)
// 	fmt.Println("genre", genre)
// 	fmt.Println("actor", actor)

// }
