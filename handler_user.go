package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rjpw/bootdev-gator/internal/config"
	"github.com/rjpw/bootdev-gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("arg: username required")
	}

	ctx := context.Background()
	username := cmd.args[0]

	user, err := s.db.GetUserByName(ctx, username)
	if err != nil {
		return err
	}

	err = config.SetUser(s.config, user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("Username set to %s\n", s.config.CurrentUsername)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("arg: username required")
	}

	ctx := context.Background()
	username := cmd.args[0]

	_, err := s.db.GetUserByName(ctx, username)
	if err != nil {
		// missing user means we can proceed

		timeNow := time.Now()
		userID := uuid.New()

		insertedUser, err := s.db.CreateUser(ctx, database.CreateUserParams{
			ID:        userID,
			CreatedAt: timeNow,
			UpdatedAt: timeNow,
			Name:      username,
		})
		if err != nil {
			return err
		}

		err = config.SetUser(s.config, insertedUser.Name)
		if err != nil {
			return err
		}

		fmt.Printf("Inserted user %s created with ID %s\n",
			insertedUser.Name, insertedUser.ID)
		return nil
	}

	return errors.New("User " + username + " already exists")

}

func handleReset(s *state, cmd command) error {
	ctx := context.Background()

	err := s.db.DangerouslyResetUsers(ctx)
	if err != nil {
		return err
	}

	return nil
}

func handleUsers(s *state, cmd command) error {

	ctx := context.Background()
	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return err
	}

	for i := range users {
		user := users[i]
		if user.Name == s.config.CurrentUsername {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil

}
