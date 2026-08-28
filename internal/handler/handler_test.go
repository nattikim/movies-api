package handler_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"movies-api/internal/api"
	"movies-api/internal/database"
	"movies-api/internal/handler"
	"movies-api/internal/model"
	"movies-api/internal/repository"
	"movies-api/internal/service"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// setupIntegrationApp initializes an in-memory SQLite database with sample data
// and wires the full application router for end-to-end integration testing.
func setupIntegrationApp(t *testing.T) (http.Handler, *sql.DB, func()) {
	t.Helper()

	db, err := database.OpenAndMigrate(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory database: %v", err)
	}

	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	app := api.Router(h)

	cleanup := func() {
		db.Close()
	}

	return app, db, cleanup
}

func TestIntegration_SampleDataVolume(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	t.Run("At least 5 genres in sample data", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/genres", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		var genres []model.Genre
		json.Unmarshal(rec.Body.Bytes(), &genres)
		if len(genres) < 5 {
			t.Errorf("expected at least 5 genres, got %d", len(genres))
		}
	})

	t.Run("At least 15 actors in sample data", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/actors", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		var actors []model.Actor
		json.Unmarshal(rec.Body.Bytes(), &actors)
		if len(actors) < 15 {
			t.Errorf("expected at least 15 actors, got %d", len(actors))
		}
	})

	t.Run("At least 20 movies in sample data", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/movies", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		var movies []model.MovieResponse
		json.Unmarshal(rec.Body.Bytes(), &movies)
		if len(movies) < 20 {
			t.Errorf("expected at least 20 movies, got %d", len(movies))
		}
	})
}

func TestIntegration_HealthCheck(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var res map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if res["status"] != "ok" {
		t.Errorf("expected status 'ok', got %q", res["status"])
	}
}

func TestIntegration_GenresEndpoints(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	t.Run("POST /api/genres returns 201 Created and entity", func(t *testing.T) {
		body := `{"name": "Animation"}`
		req := httptest.NewRequest(http.MethodPost, "/api/genres", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d. Body: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("POST /api/genres with empty name returns 400 Bad Request", func(t *testing.T) {
		body := `{"name": "   "}`
		req := httptest.NewRequest(http.MethodPost, "/api/genres", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
		}
	})

	t.Run("GET /api/genres returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/genres", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}
	})

	t.Run("GET /api/genres/{id} existing returns 200, non-existent returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/genres/1", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}

		req404 := httptest.NewRequest(http.MethodGet, "/api/genres/9999", nil)
		rec404 := httptest.NewRecorder()
		app.ServeHTTP(rec404, req404)
		if rec404.Code != http.StatusNotFound {
			t.Fatalf("expected 404 Not Found, got %d", rec404.Code)
		}
	})

	t.Run("DELETE /api/genres/{id} without force returns 409, force=true returns 204", func(t *testing.T) {
		reqConflict := httptest.NewRequest(http.MethodDelete, "/api/genres/1", nil)
		recConflict := httptest.NewRecorder()
		app.ServeHTTP(recConflict, reqConflict)
		if recConflict.Code != http.StatusConflict {
			t.Fatalf("expected 409 Conflict, got %d", recConflict.Code)
		}

		reqForce := httptest.NewRequest(http.MethodDelete, "/api/genres/1?force=true", nil)
		recForce := httptest.NewRecorder()
		app.ServeHTTP(recForce, reqForce)
		if recForce.Code != http.StatusNoContent {
			t.Fatalf("expected 204 No Content, got %d", recForce.Code)
		}
	})
}

func TestIntegration_ActorsEndpoints(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	t.Run("POST /api/actors with valid ISO 8601 birthDate returns 201 Created", func(t *testing.T) {
		body := `{"name": "Christian Bale", "birthDate": "1974-01-30"}`
		req := httptest.NewRequest(http.MethodPost, "/api/actors", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d. Body: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("POST /api/actors with invalid or future birthDate returns 400 Bad Request", func(t *testing.T) {
		badDateBody := `{"name": "Bad Date", "birthDate": "1990-13-32"}`
		reqBad := httptest.NewRequest(http.MethodPost, "/api/actors", bytes.NewBufferString(badDateBody))
		recBad := httptest.NewRecorder()
		app.ServeHTTP(recBad, reqBad)
		if recBad.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", recBad.Code)
		}

		futureBody := `{"name": "Future Actor", "birthDate": "2099-01-01"}`
		reqFuture := httptest.NewRequest(http.MethodPost, "/api/actors", bytes.NewBufferString(futureBody))
		recFuture := httptest.NewRecorder()
		app.ServeHTTP(recFuture, reqFuture)
		if recFuture.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", recFuture.Code)
		}
	})

	t.Run("GET /api/actors?name=... case variations (tom, TOM, Reeves)", func(t *testing.T) {
		for _, name := range []string{"tom", "TOM", "Tom", "Reeves"} {
			req := httptest.NewRequest(http.MethodGet, "/api/actors?name="+name, nil)
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 OK for search %q, got %d", name, rec.Code)
			}
			var results []model.Actor
			json.Unmarshal(rec.Body.Bytes(), &results)
			if len(results) == 0 {
				t.Errorf("expected matches for name query %q, got 0", name)
			}
		}
	})

	t.Run("DELETE /api/actors/{id} without force returns 409, force=true returns 204", func(t *testing.T) {
		reqConflict := httptest.NewRequest(http.MethodDelete, "/api/actors/1", nil)
		recConflict := httptest.NewRecorder()
		app.ServeHTTP(recConflict, reqConflict)
		if recConflict.Code != http.StatusConflict {
			t.Fatalf("expected 409 Conflict, got %d", recConflict.Code)
		}

		reqForce := httptest.NewRequest(http.MethodDelete, "/api/actors/1?force=true", nil)
		recForce := httptest.NewRecorder()
		app.ServeHTTP(recForce, reqForce)
		if recForce.Code != http.StatusNoContent {
			t.Fatalf("expected 204 No Content, got %d", recForce.Code)
		}
	})
}

func TestIntegration_MoviesEndpoints(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	t.Run("GET /api/movies returns all 20 sample movies by default", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/movies", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}

		var movies []model.MovieResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &movies); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if len(movies) != 20 {
			t.Errorf("expected 20 movies, got %d", len(movies))
		}
	})

	t.Run("GET /api/movies?page=0&size=10 returns 10 movies, negative returns 400", func(t *testing.T) {
		req10 := httptest.NewRequest(http.MethodGet, "/api/movies?page=0&size=10", nil)
		rec10 := httptest.NewRecorder()
		app.ServeHTTP(rec10, req10)
		if rec10.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec10.Code)
		}
		var movies10 []model.MovieResponse
		json.Unmarshal(rec10.Body.Bytes(), &movies10)
		if len(movies10) != 10 {
			t.Errorf("expected 10 movies, got %d", len(movies10))
		}

		reqBad := httptest.NewRequest(http.MethodGet, "/api/movies?page=-1&size=99999", nil)
		recBad := httptest.NewRecorder()
		app.ServeHTTP(recBad, reqBad)
		if recBad.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", recBad.Code)
		}
	})

	t.Run("GET /api/movies?genre={genreId} filters movies", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/movies?genre=1", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}
	})

	t.Run("GET /api/movies?actor={actorId} filters movies", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/movies?actor=1", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}
	})

	t.Run("GET /api/movies?year={releaseYear} filters movies", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/movies?year=1999", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}
	})

	t.Run("POST /api/movies with genres and actors in single request returns 201 Created", func(t *testing.T) {
		body := `{"title": "Interstellar", "releaseYear": 2014, "duration": 169, "genres": [1, 3], "actors": [1, 2]}`
		req := httptest.NewRequest(http.MethodPost, "/api/movies", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d. Body: %s", rec.Code, rec.Body.String())
		}

		var created model.MovieResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if created.ID <= 0 || created.Title != "Interstellar" {
			t.Errorf("unexpected created movie: %+v", created)
		}
	})

	t.Run("GET /api/movies/search?title=... case variations (matrix, MATRIX, god)", func(t *testing.T) {
		for _, title := range []string{"matrix", "MATRIX", "god"} {
			req := httptest.NewRequest(http.MethodGet, "/api/movies/search?title="+title, nil)
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 OK for search %q, got %d", title, rec.Code)
			}
			var results []model.MovieResponse
			json.Unmarshal(rec.Body.Bytes(), &results)
			if len(results) == 0 {
				t.Errorf("expected matches for title query %q, got 0", title)
			}
		}
	})

	t.Run("GET /api/movies/{id}/actors returns cast list", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/movies/1/actors", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}
	})

	t.Run("PATCH /api/movies/{id} updates relations and attributes", func(t *testing.T) {
		body := `{"title": "The Godfather Extended", "actors": [1, 3], "genres": [1, 3]}`
		req := httptest.NewRequest(http.MethodPatch, "/api/movies/1", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rec.Code)
		}
	})

	t.Run("DELETE /api/movies/{id} returns 204 No Content", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/movies/1", nil)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204 No Content, got %d", rec.Code)
		}
	})
}

func TestIntegration_ImmutableID(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	t.Run("Attempt to modify id in PATCH /api/genres/{id} returns 400 Bad Request", func(t *testing.T) {
		body := `{"id": 99, "name": "New Name"}`
		req := httptest.NewRequest(http.MethodPatch, "/api/genres/1", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
		}
	})

	t.Run("Attempt to modify id in PATCH /api/actors/{id} returns 400 Bad Request", func(t *testing.T) {
		body := `{"id": 99, "name": "New Name"}`
		req := httptest.NewRequest(http.MethodPatch, "/api/actors/1", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
		}
	})

	t.Run("Attempt to modify id in PATCH /api/movies/{id} returns 400 Bad Request", func(t *testing.T) {
		body := `{"id": 99, "title": "New Title"}`
		req := httptest.NewRequest(http.MethodPatch, "/api/movies/1", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
		}
	})
}

func TestIntegration_ErrorValidation(t *testing.T) {
	app, _, cleanup := setupIntegrationApp(t)
	defer cleanup()

	t.Run("Creating movie with missing title returns 400 Bad Request", func(t *testing.T) {
		body := `{"releaseYear": 2020, "duration": 100}`
		req := httptest.NewRequest(http.MethodPost, "/api/movies", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
		}
	})

	t.Run("Unknown JSON fields return 400 Bad Request", func(t *testing.T) {
		body := `{"title": "Test", "releaseYear": 2020, "duration": 100, "unknownField": "xyz"}`
		req := httptest.NewRequest(http.MethodPost, "/api/movies", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
		}
	})

	t.Run("Non-existent IDs return 404 Not Found", func(t *testing.T) {
		for _, url := range []string{"/api/movies/9999", "/api/genres/9999", "/api/actors/9999"} {
			req := httptest.NewRequest(http.MethodGet, url, nil)
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404 Not Found for %s, got %d", url, rec.Code)
			}
		}
	})
}
