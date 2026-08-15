package model

type Movie struct {
	ID          int
	Title       string
	ReleaseYear int
	Duration    int
}
type MovieRequest struct {
	Title       string `json:"title"`
	ReleaseYear int    `json:"releaseYear"`
	Duration    int    `json:"duration"`
}
