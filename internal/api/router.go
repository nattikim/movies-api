package api

import (
	"database/sql"
	"net/http"
)

func router(db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	_ = db // TODO: remove when db is integrated

	return mux
}
