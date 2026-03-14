package app

import (
	"context"
	"fmt"
)

func RequireLogin(h AuthenticatedHandler) Handler {
	return func(s *State, cmd Command) error {
		if s.Config.CurrentUsername == "" {
			return fmt.Errorf("must be logged in to use '%s'", cmd.Name)
		}
		user, err := s.DB.GetUserByName(context.Background(), s.Config.CurrentUsername)
		if err != nil {
			return fmt.Errorf("could not find user %s: %w", s.Config.CurrentUsername, err)
		}
		return h(s, cmd, user)
	}
}
