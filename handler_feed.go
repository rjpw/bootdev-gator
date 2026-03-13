package main

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/rjpw/bootdev-gator/internal/database"
	"github.com/rjpw/bootdev-gator/internal/integration"
)

func handleAddFeed(s *state, cmd command) error {

	if len(cmd.args) < 2 {
		return errors.New("usage: addfeed <name> <url>")
	}

	ctx := context.Background()

	name := cmd.args[0]
	url := cmd.args[1]

	feed, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {

		// there is no feed at that url, so add it

		timeNow := time.Now()
		feedID := uuid.New()
		user, err := s.db.GetUserByName(ctx, s.config.CurrentUsername)
		if err != nil {
			return errors.New("Cannot add feed for unregistered user " + s.config.CurrentUsername)
		}

		feed, err = s.db.CreateFeed(ctx, database.CreateFeedParams{
			ID:        feedID,
			CreatedAt: timeNow,
			UpdatedAt: timeNow,
			Name:      name,
			Url:       url,
			UserID:    user.ID,
		})
	}

	// follow your own feed
	followArgs := []string{url}
	err = handleFollow(s, command{name: "follow", args: followArgs})
	if err != nil {
		return errors.New("Failed to follow newly registered feed for url" + url)
	}

	fmt.Println("Added feed with ID " + feed.ID.String())
	return nil

}

func handleAgg(s *state, cmd command) error {

	ctx := context.Background()

	// default to wagslane for first tests only
	// and presumably use cmd.args[0] when proven
	feed, err := fetchFeed(ctx, "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("Error aggregating feed: %w", err)
	}

	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)

	for i := range feed.Channel.Item {
		item := feed.Channel.Item[i]
		item.Description = html.UnescapeString(item.Description)
		item.Title = html.UnescapeString(item.Title)
	}

	fmt.Printf("%v", feed)
	return nil

}

func handleFeeds(s *state, cmd command) error {
	ctx := context.Background()
	feeds, err := s.db.GetFeeds(ctx)
	if err != nil {
		return fmt.Errorf("error retrieving feeds: %w", err)
	}

	for i := range feeds {
		feed := feeds[i]
		fmt.Print("Feed name: ", feed.Name,
			"\n  URL: ", feed.Url,
			"\n  Created By: ",
			feed.CreatedBy, "\n")
	}
	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*integration.RSSFeed, error) {

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error retrieving feed: %w", err)
	}
	req.Header.Set("User-Agent", "gator")
	req.Header.Set("accept", "application/xml")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	feed := integration.RSSFeed{}
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, fmt.Errorf("error parsing feed XML: %w", err)
	}

	return &feed, nil
}
