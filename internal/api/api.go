package api

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"movies-api/internal/handler"
	"movies-api/internal/repository"
	"movies-api/internal/service"
)

// Run starts the HTTP Server on the given port with all layers wired.
func Run(port string, db *sql.DB) error {
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           Router(h),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", port)

	return server.ListenAndServe()
}
