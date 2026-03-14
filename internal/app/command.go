package app

import (
	"fmt"

	"github.com/rjpw/bootdev-gator/internal/config"
	"github.com/rjpw/bootdev-gator/internal/database"
)

type Command struct {
	Name string
	Args []string
}

type Handler func(*State, Command) error

type AuthenticatedHandler func(*State, Command, database.User) error

type State struct {
	DB     *database.Queries
	Config *config.Config
}

type Registry struct {
	handlers map[string]Handler
}

func NewRegistry() *Registry {
	return &Registry{handlers: make(map[string]Handler)}
}

func (r *Registry) Register(name string, h Handler) {
	r.handlers[name] = h
}

func (r *Registry) Run(s *State, cmd Command) error {
	h, ok := r.handlers[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return h(s, cmd)
}
