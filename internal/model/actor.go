package model

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"` //ISO 8601 YYYY-MM-DD
}
