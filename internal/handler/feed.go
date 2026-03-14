package handler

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
	"github.com/rjpw/bootdev-gator/internal/app"
	"github.com/rjpw/bootdev-gator/internal/database"
	"github.com/rjpw/bootdev-gator/internal/integration"
)

func AddFeed(s *app.State, cmd app.Command) error {
	if len(cmd.Args) < 2 {
		return errors.New("usage: addfeed <name> <url>")
	}

	ctx := context.Background()
	name := cmd.Args[0]
	url := cmd.Args[1]

	feed, err := s.DB.GetFeedByUrl(ctx, url)
	if err != nil {
		timeNow := time.Now()
		feedID := uuid.New()
		user, err := s.DB.GetUserByName(ctx, s.Config.CurrentUsername)
		if err != nil {
			return errors.New("Cannot add feed for unregistered user " + s.Config.CurrentUsername)
		}

		feed, err = s.DB.CreateFeed(ctx, database.CreateFeedParams{
			ID:        feedID,
			CreatedAt: timeNow,
			UpdatedAt: timeNow,
			Name:      name,
			Url:       url,
			UserID:    user.ID,
		})
		if err != nil {
			return err
		}
	}

	err = Follow(s, app.Command{Name: "follow", Args: []string{url}})
	if err != nil {
		return errors.New("Failed to follow newly registered feed for url " + url)
	}

	fmt.Println("Added feed with ID " + feed.ID.String())
	return nil
}

func Agg(s *app.State, cmd app.Command) error {
	ctx := context.Background()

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

func Feeds(s *app.State, cmd app.Command) error {
	ctx := context.Background()
	feeds, err := s.DB.GetFeeds(ctx)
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
