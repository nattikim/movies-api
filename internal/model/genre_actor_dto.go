package model

// AddGenreToMovieRequest lets us add genre to existing movie
type AddGenresToMovieRequest struct {
	GenreIDs []int `json:"genreIds"`
}

// AddGenreToMovieRequest lets us add genre to existing movie
type AddActorsToMovieRequest struct {
	ActorIDs []int `json:"actorIds"`
}

type CreateActor struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type CreateGenre struct {
	Name string `json:"name"`
}

type UpdateGenre struct {
	Name *string `json:"name"`
}

type UpdateActor struct {
	Name      *string `json:"name"`
	BirthDate *string `json:"birthDate"`
}
