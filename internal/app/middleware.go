package app

import "fmt"

func RequireLogin(h Handler) Handler {
	return func(s *State, cmd Command) error {
		if s.Config.CurrentUsername == "" {
			return fmt.Errorf("must be logged in to use '%s'", cmd.Name)
		}
		return h(s, cmd)
	}
}
