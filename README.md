# Movies API

RESTful API for managing movies, genres, actors, and their relationships. Built in **Go**, **SQLite** and **Swagger UI** for interactive OpenAPI documentation.

Authors: [Natalia Kim](https://gitea.kood.tech/natkim) and [Fatih Karaca](https://gitea.kood.tech/fatihkaraca)

## Installation & Start

### Prerequisites:

- **Go**: `1.22+`
- **C Compiler**: `gcc` / `clang` (required for SQLite CGO bindings)
- **Make** (optional, recommended)

### Run commands:

```bash
git clone https://gitea.kood.tech/natkim/movies-api.git
cd movies-api
go mod download
make run # or directly: go run ./cmd/movies-api
```

The server will start at `http://localhost:8080` and automatically populate the initial sample dataset (6 genres, 16 actors, 20 movies).

You can configure the HTTP port and database path using environment variables:

- `PORT`: HTTP port the server listens on (default: `8080`)
- `DATABASE_PATH`: Path to the SQLite database file (default: `data/movies.db`)

## API Endpoints

### Health & Docs

| Endpoint        | Description                          | Request Body | Status Codes |
| --------------- | ------------------------------------ | ------------ | ------------ |
| `GET /health`   | Server and database health check     | —            | `200`        |
| `GET /swagger/` | Interactive Swagger UI documentation | —            | `200`        |

### Genres

| Endpoint                             | Description                                        | Request Body | Response Codes      |
| ------------------------------------ | -------------------------------------------------- | ------------ | ------------------- |
| `POST /api/genres`                   | Create a new genre                                 | `{ name }`   | `201`, `400`        |
| `GET /api/genres`                    | Retrieve all genres (ordered by `id ASC`)          | —            | `200`               |
| `GET /api/genres/{id}`               | Retrieve genre by ID                               | —            | `200`, `404`        |
| `PATCH /api/genres/{id}`             | Update genre name                                  | `{ name }`   | `200`, `400`, `404` |
| `DELETE /api/genres/{id}`            | Delete genre (returns `409` if assigned to movies) | —            | `204`, `404`, `409` |
| `DELETE /api/genres/{id}?force=true` | Force delete genre and remove associations         | —            | `204`, `404`        |

### Actors

| Endpoint                             | Description                                        | Request Body            | Response Codes      |
| ------------------------------------ | -------------------------------------------------- | ----------------------- | ------------------- |
| `POST /api/actors`                   | Create actor (validates ISO 8601 date)             | `{ name, birthDate }`   | `201`, `400`        |
| `GET /api/actors`                    | Retrieve all actors (ordered by `id ASC`)          | —                       | `200`               |
| `GET /api/actors/{id}`               | Retrieve actor by ID                               | —                       | `200`, `404`        |
| `GET /api/actors?name={name}`        | Case-insensitive partial name search               | —                       | `200`               |
| `PATCH /api/actors/{id}`             | Update actor details                               | `{ name?, birthDate? }` | `200`, `400`, `404` |
| `DELETE /api/actors/{id}`            | Delete actor (returns `409` if assigned to movies) | —                       | `204`, `404`, `409` |
| `DELETE /api/actors/{id}?force=true` | Force delete actor and remove cast relations       | —                       | `204`, `404`        |

### Movies

| Endpoint                            | Description                                | Request Body                                            | Response Codes             |
| ----------------------------------- | ------------------------------------------ | ------------------------------------------------------- | -------------------------- |
| `POST /api/movies`                  | Create movie with optional relations       | `{ title, releaseYear, duration, genres?, actors? }`    | `201`, `400`, `404`        |
| `POST /api/movies/{id}/genres`      | Associate genre IDs to movie               | `{ genreIds }`                                          | `204`, `400`, `404`, `409` |
| `POST /api/movies/{id}/actors`      | Associate actor IDs to movie               | `{ actorIds }`                                          | `204`, `400`, `404`, `409` |
| `GET /api/movies`                   | Retrieve movies with `genres` and `actors` | —                                                       | `200`                      |
| `GET /api/movies?page={p}&size={s}` | Pagination with 0-indexed page & size      | —                                                       | `200`, `400`               |
| `GET /api/movies/{id}`              | Retrieve movie by ID                       | —                                                       | `200`, `404`               |
| `GET /api/movies/{id}/actors`       | Retrieve all actors starring in movie      | —                                                       | `200`, `404`               |
| `GET /api/movies/search?title={t}`  | Search movie by title (partial match)      | —                                                       | `200`, `400`               |
| `GET /api/movies?genre={id}`        | Filter movies by Genre ID                  | —                                                       | `200`, `400`, `404`        |
| `GET /api/movies?actor={id}`        | Filter movies by Actor ID                  | —                                                       | `200`, `400`, `404`        |
| `GET /api/movies?year={year}`       | Filter movies by Release Year              | —                                                       | `200`, `400`               |
| `PATCH /api/movies/{id}`            | Update movie & replace relations           | `{ title?, releaseYear?, duration?, genres?, actors? }` | `200`, `400`, `404`        |
| `DELETE /api/movies/{id}`           | Delete movie and its relational records    | —                                                       | `204`, `404`               |

## Response

| Status Code                 | Scenario / Description                                              | Response Body       |
| --------------------------- | ------------------------------------------------------------------- | ------------------- |
| `200 OK`                    | Successful retrieval (`GET`) or partial update (`PATCH`)            | Entity JSON / Array |
| `201 Created`               | Successful entity creation (`POST`)                                 | Created Entity JSON |
| `204 No Content`            | Successful deletion (`DELETE`) or relationship update               | —                   |
| `400 Bad Request`           | Validation failure (invalid date, negative numbers, unknown fields) | `{"error": string}` |
| `404 Not Found`             | Requested entity ID does not exist                                  | `{"error": string}` |
| `409 Conflict`              | Deleting in-use entity without `?force=true`, or duplicate IDs      | `{"error": string}` |
| `500 Internal Server Error` | Unexpected server or database failure                               | `{"error": string}` |

## Postman Collection

**Movie Database API** Postman collection is included in the root directory with the path:

```
./Movie_Database_API.postman_collection.json
```

Import the collection into Postman to test the API endpoints.

_Note: the `baseUrl` variable is set to `http://localhost:8080`._
