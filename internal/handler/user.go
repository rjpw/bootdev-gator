package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rjpw/bootdev-gator/internal/app"
	"github.com/rjpw/bootdev-gator/internal/config"
	"github.com/rjpw/bootdev-gator/internal/database"
)

func Login(s *app.State, cmd app.Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("arg: username required")
	}

	ctx := context.Background()
	username := cmd.Args[0]

	user, err := s.DB.GetUserByName(ctx, username)
	if err != nil {
		return err
	}

	err = config.SetUser(s.Config, user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("Username set to %s\n", s.Config.CurrentUsername)
	return nil
}

func Register(s *app.State, cmd app.Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("arg: username required")
	}

	ctx := context.Background()
	username := cmd.Args[0]

	_, err := s.DB.GetUserByName(ctx, username)
	if err != nil {
		timeNow := time.Now()
		insertedUser, err := s.DB.CreateUser(ctx, database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: timeNow,
			UpdatedAt: timeNow,
			Name:      username,
		})
		if err != nil {
			return err
		}

		err = config.SetUser(s.Config, insertedUser.Name)
		if err != nil {
			return err
		}

		fmt.Printf("Inserted user %s created with ID %s\n",
			insertedUser.Name, insertedUser.ID)
		return nil
	}

	return errors.New("User " + username + " already exists")
}

func Reset(s *app.State, cmd app.Command, user database.User) error {
	return s.DB.DangerouslyResetUsers(context.Background())
}

func Users(s *app.State, cmd app.Command, user database.User) error {
	ctx := context.Background()
	users, err := s.DB.GetUsers(ctx)
	if err != nil {
		return err
	}

	for i := range users {
		u := users[i]
		if u.Name == s.Config.CurrentUsername {
			fmt.Printf("* %s (current)\n", u.Name)
		} else {
			fmt.Printf("* %s\n", u.Name)
		}
	}
	return nil
}
