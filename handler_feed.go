package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"

	"github.com/rjpw/bootdev-gator/internal/integration"
)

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
