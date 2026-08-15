package model

type Genre struct {
	ID   int
	Name string `json:"name"`
}
type GenreRequest struct {
	Name string `json:"name"`
}
