package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rjpw/bootdev-gator/internal/app"
	"github.com/rjpw/bootdev-gator/internal/database"
)

func Follow(s *app.State, cmd app.Command, user database.User) error {
	if len(cmd.Args) < 1 {
		return errors.New("usage: follow <url>")
	}

	ctx := context.Background()
	url := cmd.Args[0]

	feed, err := s.DB.GetFeedByUrl(ctx, url)
	if err != nil {
		return errors.New("Cannot find feed for url " + url)
	}

	_, err = s.DB.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Println("Following feed " + url)
	return nil
}

func Following(s *app.State, cmd app.Command, user database.User) error {
	ctx := context.Background()
	follows, err := s.DB.GetFollowing(ctx, s.Config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("error retrieving follows: %w", err)
	}

	for i := range follows {
		fmt.Print("Feed name: ", follows[i].FeedName, "\n")
	}
	return nil
}

func Unfollow(s *app.State, cmd app.Command, user database.User) error {

	if len(cmd.Args) < 1 {
		return errors.New("usage: unfollow <url>")
	}

	ctx := context.Background()
	url := cmd.Args[0]

	return s.DB.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
		Url:    url,
		UserID: user.ID,
	})
}
