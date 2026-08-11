package main

import (
	"movies-api/internal/config"
)

func main() {
	cfg := config.Load()

	_ = cfg // TODO: remove when cfg is in use
}
