package handler

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/rjpw/bootdev-gator/internal/app"
	"github.com/rjpw/bootdev-gator/internal/database"
	"github.com/rjpw/bootdev-gator/internal/integration"
)

func AddFeed(s *app.State, cmd app.Command, user database.User) error {
	if len(cmd.Args) < 2 {
		return errors.New("usage: addfeed <name> <url>")
	}

	ctx := context.Background()
	name := cmd.Args[0]
	url := cmd.Args[1]

	feed, err := s.DB.GetFeedByUrl(ctx, url)
	if err != nil {
		timeNow := time.Now()
		feed, err = s.DB.CreateFeed(ctx, database.CreateFeedParams{
			ID:        uuid.New(),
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

	err = Follow(s, app.Command{Name: "follow", Args: []string{url}}, user)
	if err != nil {
		return errors.New("Failed to follow newly registered feed for url " + url)
	}

	fmt.Println("Added feed with ID " + feed.ID.String())
	return nil
}

func Feeds(s *app.State, cmd app.Command, user database.User) error {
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

func Browse(s *app.State, cmd app.Command, user database.User) error {

	browseLimit := 2
	if len(cmd.Args) > 0 {
		n, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
		browseLimit = n
	}
	posts, err := s.DB.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		Name:  user.Name,
		Limit: int32(browseLimit),
	})
	if err != nil {
		return err
	}

	for i := range posts {
		post := posts[i]
		fmt.Print("Feed name: ", post.FeedName,
			"\n  Title: ", post.Title,
			"\n  Body:\n    ", post.Description.String, "\n")

	}

	return nil
}

func Agg(s *app.State, cmd app.Command, user database.User) error {

	if len(cmd.Args) < 1 {
		return errors.New("usage: agg <time_between_reqs> [max_duration]")
	}

	time_between_reqs, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	ticker := time.NewTicker(time_between_reqs)
	defer ticker.Stop()
	done := make(chan bool)

	// adds an optional safety net
	// that stop the program after max_duration
	if len(cmd.Args) > 1 {

		fmt.Println("Collecting feeds every " + cmd.Args[0] + " or until " + cmd.Args[1] + " has elapsed")

		max_duration, err := time.ParseDuration(cmd.Args[1])
		if err != nil {
			return err
		}

		go func() {
			time.Sleep(max_duration)
			done <- true
		}()

	} else {
		fmt.Println("Collecting feeds every " + cmd.Args[0])
	}

	// scrape first Feed immediately
	scrapeNextFeed(s, time.Now())

	for {
		select {
		case <-sig:
			fmt.Println("Interrupted!")
			return nil
		case <-done:
			fmt.Println("Done!")
			return nil
		case t := <-ticker.C:
			scrapeNextFeed(s, t)
		}
	}

	// ctx := context.Background()

	// feed, err := fetchFeed(ctx, "https://www.wagslane.dev/index.xml")
	// if err != nil {
	// 	return fmt.Errorf("Error aggregating feed: %w", err)
	// }
	// printFeed(feed)
	// return nil
}

func scrapeNextFeed(s *app.State, t time.Time) {
	fmt.Println("Current time: ", t)

	feed, err := s.DB.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Println(err.Error())
	}

	scrapeFeed(s, feed)

}

func scrapeFeed(s *app.State, feedRow database.GetNextFeedToFetchRow) {

	fmt.Fprintln(os.Stdout, "Fetching feed '", feedRow.Name, "' from ", feedRow.Url)

	err := s.DB.MarkFeedFetched(context.Background(), feedRow.ID)
	if err != nil {
		fmt.Println(err.Error())
	}

	rssFeed, err := fetchFeed(context.Background(), feedRow.Url)
	if err == nil {
		savePosts(s, rssFeed, feedRow)
	} else {
		fmt.Println(err.Error())
	}

}

func savePosts(s *app.State, feed *integration.RSSFeed, feedRow database.GetNextFeedToFetchRow) error {

	for i := range feed.Channel.Item {
		item := feed.Channel.Item[i]
		timeNow := time.Now()
		pubDate, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			return err
		}
		_, err = s.DB.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   timeNow,
			UpdatedAt:   timeNow,
			Title:       html.UnescapeString(item.Title),
			Description: sql.NullString{String: html.UnescapeString(item.Description), Valid: true},
			PublishedAt: pubDate,
			Url:         item.Link,
			FeedID:      feedRow.ID,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func printFeed(feed *integration.RSSFeed) error {

	fmt.Printf("RSS Feed Title: %#v\n", html.UnescapeString(feed.Channel.Title))
	fmt.Printf("    %#v\n", html.UnescapeString(feed.Channel.Description))
	fmt.Println("------------------------------------------")

	for i := range feed.Channel.Item {
		item := feed.Channel.Item[i]
		fmt.Printf(" -- %#v --\n", html.UnescapeString(item.Title))
		fmt.Printf("    PubDate: %#v\n", html.UnescapeString(item.PubDate))
		fmt.Printf("    %#v\n", html.UnescapeString(item.Description))
		fmt.Println("------------------------------------------")
	}

	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*integration.RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error retrieving feed: %w", err)
	}
	req.Header.Set("User-Agent", "gator")
	// req.Header.Set("accept", "application/xml")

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
