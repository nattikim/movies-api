package model

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CreateGenre struct {
	Name string `json:"name"`
}

type UpdateGenre struct {
	Name *string `json:"name"`
}
