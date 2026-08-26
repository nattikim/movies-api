package model

type Movie struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	ReleaseYear int    `json:"releaseYear"`
	Duration    int    `json:"duration"`
}
type CreateMovie struct {
	Title       *string `json:"title"`
	ReleaseYear *int    `json:"releaseYear"`
	Duration    *int    `json:"duration"`
}

// Partial update - fields are optional
type UpdateMovieRequest struct {
	Title       *string `json:"title"`
	ReleaseYear *int    `json:"releaseYear"`
	Duration    *int    `json:"duration"`
}
