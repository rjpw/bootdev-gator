package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rjpw/bootdev-gator/internal/database"
)

func handleFollow(s *state, cmd command) error {

	if len(cmd.args) < 1 {
		return errors.New("usage: follow <url>")
	}

	ctx := context.Background()

	url := cmd.args[0]

	followID := uuid.New()
	timeNow := time.Now()

	user, err := s.db.GetUserByName(ctx, s.config.CurrentUsername)
	if err != nil {
		return errors.New("Cannot add feed for unregistered user " + s.config.CurrentUsername)
	}

	feed, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {
		return errors.New("Cannot find feed for url " + url)
	}

	_, err = s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        followID,
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
		UserID:    user.ID,
		FeedID:    feed.ID,
	})

	if err != nil {
		return err
	}

	fmt.Println("Following feed " + url)
	return nil

}

func handleFollowing(s *state, cmd command) error {
	ctx := context.Background()
	follows, err := s.db.GetFollowing(ctx, s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("error retrieving follows: %w", err)
	}

	for i := range follows {
		follow := follows[i]
		fmt.Print("Feed name: ", follow.FeedName, "\n")
	}
	return nil
}
