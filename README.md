# Movies API

## Installation & Setup

Prerequisites: Go 1.26.2 or higher, C compiler, Make.

### Clone the repository and download dependencies:

```bash
  git clone https://github.com/nattikim/movies-api.git
  cd movies-api
  go mod download
```

## Usage

Use `make` to run commands:

```bash
make <command>
```

### Available commands:

- `run` - run the application locally.
- `fmt` - format Go code.
- `build` - build an executable at **bin** folder.
- `test` - run all tests.
- `vet` - examine Go code.
- `check-format` - check Go formatting.
- `check` - run formatting, vet, tests, and build checks.

---

_If `make` is not available, use the equivalent Go commands directly, for
example `go test ./...` or `go run ./cmd/movies-api`._
