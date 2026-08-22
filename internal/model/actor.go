package model

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
}

// ActorRequest to take user requests
type ActorRequest struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"` //ISO 8601 YYYY-MM-DD
}

type CreateActor struct {
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
}
