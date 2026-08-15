package api

import (
	"database/sql"
	"movies-api/internal/handler"
	"net/http"
)

func router(db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	_ = db // TODO: remove when db is integrated

	mux.HandleFunc("/health", handler.Health)

	return mux
}
