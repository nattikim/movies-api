package model

type Actor struct {
	ID        int
	Name      string
	BirthDate string
}

// ActorRequest to take user requests
type ActorRequest struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"` //ISO 8601 YYYY-MM-DD
}
