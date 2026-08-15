package model

// AddGenreToMovieRequest lets us add genre to existing movie
type AddGenresToMovieRequest struct {
	GenreIDs []int `json:"genreIds"`
}

// AddGenreToMovieRequest lets us add genre to existing movie
type AddActorsToMovieRequest struct {
	ActorIDs []int `json:"actorIds"`
}
