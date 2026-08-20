package api

import (
	"database/sql"
	"log"
	"net/http"
	"time"
)

// Run starts the HTTP Server on the given port using the prepared database connection.
func Run(port string, db *sql.DB) error {
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", port)

	return server.ListenAndServe()
}
