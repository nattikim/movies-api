package model

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type CreateActor struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type UpdateActor struct {
	Name      *string `json:"name"`
	BirthDate *string `json:"birthDate"`
}
