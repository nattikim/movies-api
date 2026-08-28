package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

var (
	baseURL = "http://localhost:8080"
	client  = &http.Client{Timeout: 10 * time.Second}
)

func init() {
	if envURL := os.Getenv("BASE_URL"); envURL != "" {
		baseURL = strings.TrimRight(envURL, "/")
	}
}

func TestMain(m *testing.M) {
	resp, err := client.Get(baseURL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Printf("⚠️  Target server (%s) is not running or unreachable: %v\n", baseURL, err)
		fmt.Println("👉 Start the server first, or set BASE_URL=http://your-server-address")
		os.Exit(1)
	}
	resp.Body.Close()
	os.Exit(m.Run())
}

func sendRequest(t *testing.T, method, path string, body any) (*http.Response, []byte) {
	t.Helper()

	var reqBody io.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			reqBody = strings.NewReader(v)
		case []byte:
			reqBody = bytes.NewReader(v)
		default:
			data, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}
			reqBody = bytes.NewReader(data)
		}
	}

	req, err := http.NewRequest(method, baseURL+path, reqBody)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("HTTP request failed (%s %s%s): %v. Is the server running?", method, baseURL, path, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	return resp, respBytes
}

func TestE2E_Health(t *testing.T) {
	resp, body := sendRequest(t, http.MethodGet, "/health", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health expected 200 OK, got %d. Body: %s", resp.StatusCode, string(body))
	}
}

func TestE2E_SampleDataCounts(t *testing.T) {
	t.Run("At least 5 genres exist", func(t *testing.T) {
		resp, body := sendRequest(t, http.MethodGet, "/api/genres", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/genres expected 200 OK, got %d", resp.StatusCode)
		}
		var genres []map[string]any
		if err := json.Unmarshal(body, &genres); err != nil {
			t.Fatalf("unmarshal genres: %v", err)
		}
		if len(genres) < 5 {
			t.Errorf("expected at least 5 genres in sample data, got %d", len(genres))
		}
	})

	t.Run("At least 15 actors exist", func(t *testing.T) {
		resp, body := sendRequest(t, http.MethodGet, "/api/actors", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/actors expected 200 OK, got %d", resp.StatusCode)
		}
		var actors []map[string]any
		if err := json.Unmarshal(body, &actors); err != nil {
			t.Fatalf("unmarshal actors: %v", err)
		}
		if len(actors) < 15 {
			t.Errorf("expected at least 15 actors in sample data, got %d", len(actors))
		}
	})

	t.Run("At least 20 movies exist", func(t *testing.T) {
		resp, body := sendRequest(t, http.MethodGet, "/api/movies", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/movies expected 200 OK, got %d", resp.StatusCode)
		}
		var movies []map[string]any
		if err := json.Unmarshal(body, &movies); err != nil {
			t.Fatalf("unmarshal movies: %v", err)
		}
		if len(movies) < 20 {
			t.Errorf("expected at least 20 movies in sample data, got %d", len(movies))
		}
	})
}

func TestE2E_Genres(t *testing.T) {
	var createdGenreID int

	t.Run("POST /api/genres creates genre (201 Created)", func(t *testing.T) {
		uniqueName := fmt.Sprintf("Genre_%d", time.Now().UnixNano())
		resp, body := sendRequest(t, http.MethodPost, "/api/genres", map[string]string{"name": uniqueName})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("POST /api/genres expected 201 Created, got %d. Body: %s", resp.StatusCode, string(body))
		}

		var created map[string]any
		if err := json.Unmarshal(body, &created); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		idVal, ok := created["id"].(float64)
		if !ok || idVal <= 0 {
			t.Fatalf("expected positive genre ID, got: %+v", created["id"])
		}
		createdGenreID = int(idVal)
	})

	t.Run("POST /api/genres with empty name fails (400 Bad Request)", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodPost, "/api/genres", map[string]string{"name": "   "})
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for empty genre name, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/genres/{id} retrieves genre (200 OK)", func(t *testing.T) {
		if createdGenreID == 0 {
			t.Skip("No genre created")
		}
		resp, body := sendRequest(t, http.MethodGet, fmt.Sprintf("/api/genres/%d", createdGenreID), nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET genre by ID expected 200 OK, got %d. Body: %s", resp.StatusCode, string(body))
		}
	})

	t.Run("GET /api/genres/99999 returns 404 Not Found", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodGet, "/api/genres/99999", nil)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET non-existent genre expected 404 Not Found, got %d", resp.StatusCode)
		}
	})

	t.Run("DELETE in-use genre returns conflict (409 Conflict / 400 Bad Request)", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodDelete, "/api/genres/1", nil)
		if resp.StatusCode != http.StatusConflict && resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 409 Conflict or 400 Bad Request when deleting in-use genre, got %d", resp.StatusCode)
		}
	})

	t.Run("DELETE unused genre returns 204 No Content", func(t *testing.T) {
		if createdGenreID == 0 {
			t.Skip("No genre created")
		}
		resp, _ := sendRequest(t, http.MethodDelete, fmt.Sprintf("/api/genres/%d", createdGenreID), nil)
		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("DELETE unused genre expected 204 No Content, got %d", resp.StatusCode)
		}
	})
}

func TestE2E_Actors(t *testing.T) {
	var createdActorID int

	t.Run("POST /api/actors with valid ISO 8601 date (201 Created)", func(t *testing.T) {
		payload := map[string]string{
			"name":      fmt.Sprintf("Actor_%d", time.Now().UnixNano()),
			"birthDate": "1985-06-15",
		}
		resp, body := sendRequest(t, http.MethodPost, "/api/actors", payload)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("POST /api/actors expected 201 Created, got %d. Body: %s", resp.StatusCode, string(body))
		}

		var created map[string]any
		json.Unmarshal(body, &created)
		if idVal, ok := created["id"].(float64); ok && idVal > 0 {
			createdActorID = int(idVal)
		}
	})

	t.Run("POST /api/actors with invalid date format fails (400 Bad Request)", func(t *testing.T) {
		payload := map[string]string{"name": "Bad Date Actor", "birthDate": "1990-13-32"}
		resp, _ := sendRequest(t, http.MethodPost, "/api/actors", payload)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for invalid date '1990-13-32', got %d", resp.StatusCode)
		}
	})

	t.Run("POST /api/actors with future date fails (400 Bad Request)", func(t *testing.T) {
		payload := map[string]string{"name": "Future Actor", "birthDate": "2099-01-01"}
		resp, _ := sendRequest(t, http.MethodPost, "/api/actors", payload)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for future date '2099-01-01', got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/actors?name=... case-insensitive search", func(t *testing.T) {
		for _, q := range []string{"tom", "TOM", "Tom"} {
			resp, body := sendRequest(t, http.MethodGet, "/api/actors?name="+q, nil)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET /api/actors?name=%s expected 200 OK, got %d", q, resp.StatusCode)
			}
			var results []map[string]any
			json.Unmarshal(body, &results)
			if len(results) == 0 {
				t.Errorf("expected matches for name query %q, got 0", q)
			}
		}
	})

	t.Run("DELETE unused actor returns 204 No Content", func(t *testing.T) {
		if createdActorID == 0 {
			t.Skip("No actor created")
		}
		resp, _ := sendRequest(t, http.MethodDelete, fmt.Sprintf("/api/actors/%d", createdActorID), nil)
		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("DELETE unused actor expected 204 No Content, got %d", resp.StatusCode)
		}
	})
}

func TestE2E_Movies(t *testing.T) {
	var createdMovieID int

	t.Run("POST /api/movies with genres & actors in single request (201 Created)", func(t *testing.T) {
		payload := map[string]any{
			"title":       fmt.Sprintf("E2E Movie %d", time.Now().UnixNano()),
			"releaseYear": 2023,
			"duration":    145,
			"genres":      []int{1, 2},
			"actors":      []int{1, 2},
		}
		resp, body := sendRequest(t, http.MethodPost, "/api/movies", payload)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("POST /api/movies expected 201 Created, got %d. Body: %s", resp.StatusCode, string(body))
		}

		var created map[string]any
		json.Unmarshal(body, &created)
		if idVal, ok := created["id"].(float64); ok && idVal > 0 {
			createdMovieID = int(idVal)
		}
	})

	t.Run("GET /api/movies returns all movies without pagination", func(t *testing.T) {
		resp, body := sendRequest(t, http.MethodGet, "/api/movies", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/movies expected 200 OK, got %d", resp.StatusCode)
		}
		var movies []map[string]any
		json.Unmarshal(body, &movies)
		if len(movies) < 20 {
			t.Errorf("expected at least 20 movies returned by default, got %d", len(movies))
		}
	})

	t.Run("GET /api/movies?page=0&size=10 returns 10 movies", func(t *testing.T) {
		resp, body := sendRequest(t, http.MethodGet, "/api/movies?page=0&size=10", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/movies?page=0&size=10 expected 200 OK, got %d", resp.StatusCode)
		}
		var movies []map[string]any
		json.Unmarshal(body, &movies)
		if len(movies) != 10 {
			t.Errorf("expected exactly 10 movies for page 0 size 10, got %d", len(movies))
		}
	})

	t.Run("GET /api/movies?page=-1&size=99999 returns 400 Bad Request", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodGet, "/api/movies?page=-1&size=99999", nil)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for negative page param, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/movies?genre=1 filters by genre", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodGet, "/api/movies?genre=1", nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET /api/movies?genre=1 expected 200 OK, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/movies?actor=1 filters by actor", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodGet, "/api/movies?actor=1", nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET /api/movies?actor=1 expected 200 OK, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/movies?year=1999 filters by year", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodGet, "/api/movies?year=1999", nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET /api/movies?year=1999 expected 200 OK, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/movies/search?title=... case-insensitive search (matrix, MATRIX)", func(t *testing.T) {
		for _, q := range []string{"matrix", "MATRIX"} {
			resp, body := sendRequest(t, http.MethodGet, "/api/movies/search?title="+q, nil)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("search title %q expected 200 OK, got %d", q, resp.StatusCode)
			}
			var results []map[string]any
			json.Unmarshal(body, &results)
			if len(results) == 0 {
				t.Errorf("expected matches for title query %q, got 0", q)
			}
		}
	})

	t.Run("GET /api/movies/{id}/actors returns cast list", func(t *testing.T) {
		resp, body := sendRequest(t, http.MethodGet, "/api/movies/1/actors", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/movies/1/actors expected 200 OK, got %d", resp.StatusCode)
		}
		var actors []map[string]any
		json.Unmarshal(body, &actors)
		if len(actors) == 0 {
			t.Errorf("expected cast list for movie 1, got empty list")
		}
	})

	t.Run("PATCH /api/movies/{id} updates actor relations", func(t *testing.T) {
		if createdMovieID == 0 {
			t.Skip("No movie created")
		}
		payload := map[string]any{
			"actors": []int{1, 3},
		}
		resp, body := sendRequest(t, http.MethodPatch, fmt.Sprintf("/api/movies/%d", createdMovieID), payload)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("PATCH movie relations expected 200 OK, got %d. Body: %s", resp.StatusCode, string(body))
		}
	})

	t.Run("DELETE /api/movies/{id} deletes movie (204 No Content)", func(t *testing.T) {
		if createdMovieID == 0 {
			t.Skip("No movie created")
		}
		resp, _ := sendRequest(t, http.MethodDelete, fmt.Sprintf("/api/movies/%d", createdMovieID), nil)
		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("DELETE movie expected 204 No Content, got %d", resp.StatusCode)
		}
	})
}

func TestE2E_ValidationAndImmutability(t *testing.T) {
	t.Run("PATCH modifying id returns 400 Bad Request", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodPatch, "/api/movies/1", map[string]any{"id": 9999})
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request when attempting to modify id via PATCH, got %d", resp.StatusCode)
		}
	})

	t.Run("POST movie with missing title returns 400 Bad Request", func(t *testing.T) {
		resp, _ := sendRequest(t, http.MethodPost, "/api/movies", map[string]any{"releaseYear": 2020, "duration": 100})
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for missing movie title, got %d", resp.StatusCode)
		}
	})

	t.Run("GET non-existent IDs return 404 Not Found", func(t *testing.T) {
		for _, path := range []string{"/api/movies/99999", "/api/genres/99999", "/api/actors/99999"} {
			resp, _ := sendRequest(t, http.MethodGet, path, nil)
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("GET %s expected 404 Not Found, got %d", path, resp.StatusCode)
			}
		}
	})
}
