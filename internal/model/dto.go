package model

type MovieResponse struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	ReleaseYear int    `json:"releaseYear"`
	Duration    int    `json:"duration"`
	ActorIDs    []int  `json:"actors"`
	GenreIDs    []int  `json:"genres"`
}

// AddGenreToMovieRequest lets us add genre to existing movie
type AddGenresToMovieRequest struct {
	GenreIDs []int `json:"genreIds"`
}

// AddGenreToMovieRequest lets us add genre to existing movie
type AddActorsToMovieRequest struct {
	ActorIDs []int `json:"actorIds"`
}
type MovieFilter struct {
	GenreID  *int
	ActorID  *int
	Year     *int
	Page     int
	PageSize int
}
