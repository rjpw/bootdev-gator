package main

import (
	"github.com/rjpw/bootdev-gator/internal/config"
	"github.com/rjpw/bootdev-gator/internal/database"
)

type state struct {
	db     *database.Queries
	config *config.Config
}
