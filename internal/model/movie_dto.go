package model

type CreateMovie struct {
	Title       *string `json:"title"`
	ReleaseYear *int    `json:"releaseYear"`
	Duration    *int    `json:"duration"`
	ActorIDs    []int   `json:"actors"`
	GenreIDs    []int   `json:"genres"`
}

type MovieResponse struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	ReleaseYear int    `json:"releaseYear"`
	Duration    int    `json:"duration"`
	ActorIDs    []int  `json:"actors"`
	GenreIDs    []int  `json:"genres"`
}
type MovieFilter struct {
	GenreID  *int
	ActorID  *int
	Year     *int
	Page     *int
	PageSize *int
}

// Partial update - fields are optional
type UpdateMovieRequest struct {
	Title       *string `json:"title"`
	ReleaseYear *int    `json:"releaseYear"`
	Duration    *int    `json:"duration"`
	ActorIDs    *[]int  `json:"actors"`
	GenreIDs    *[]int  `json:"genres"`
}
