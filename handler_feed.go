package main

import (
	"context"
	"example.com/gator/internal/database"
	"fmt"
	"github.com/google/uuid"
	"net/url"
	"strings"
	"time"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 || strings.TrimSpace(cmd.args[0]) == "" || len(cmd.args[0]) > 200 || len(cmd.args[1]) > 2048 {
		return fmt.Errorf("addfeed requires name and URL")
	}
	name := cmd.args[0]
	if plainTerminal(name) != name || strings.ContainsAny(name, "\n\r\t") {
		return fmt.Errorf("invalid feed name")
	}
	u, err := url.Parse(cmd.args[1])
	if err != nil || safeURL(u) != nil {
		return fmt.Errorf("invalid feed URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	now := time.Now().UTC()
	tx, err := s.rawDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("feed transaction failed")
	}
	defer tx.Rollback()
	queries := s.db.WithTx(tx)
	feed, err := queries.CreateFeed(ctx, database.CreateFeedParams{ID: uuid.New(), CreatedAt: now, UpdatedAt: now, Name: name, Url: u.String(), UserID: user.ID})
	if err != nil {
		return fmt.Errorf("feed creation failed; URL may already exist")
	}
	_, err = queries.CreateFeedFollow(ctx, database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: now, UpdatedAt: now, UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("automatic follow failed")
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("feed commit failed")
	}
	fmt.Printf("Feed: %s\nURL: %s\nID: %s\nUser: %s\nCreated: %s\nUpdated: %s\n", feed.Name, feed.Url, feed.ID, user.Name, feed.CreatedAt, feed.UpdatedAt)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("feeds accepts no arguments")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	feeds, err := s.db.GetFeeds(ctx)
	if err != nil {
		return fmt.Errorf("feed list failed")
	}
	for _, f := range feeds {
		fmt.Printf("%s\n  URL: %s\n  Creator: %s\n", plainTerminal(f.Name), plainTerminal(f.Url), plainTerminal(f.CreatorName))
	}
	return nil
}
