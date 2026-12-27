package main

import (
	"context"
	"database/sql"
	"example.com/gator/internal/database"
	"fmt"
	"github.com/google/uuid"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func publishedTime(text string) sql.NullTime {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC3339Nano, time.RFC822Z, time.RFC822, time.RFC850, "Mon, 2 Jan 2006 15:04:05 MST"} {
		if parsed, err := time.Parse(layout, strings.TrimSpace(text)); err == nil {
			return sql.NullTime{Time: parsed.UTC(), Valid: true}
		}
	}
	return sql.NullTime{}
}
func boundedText(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
func persistPosts(ctx context.Context, s *state, feed database.Feed, data *RSSFeed) (int64, error) {
	tx, err := s.rawDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("post transaction failed")
	}
	defer tx.Rollback()
	q := s.db.WithTx(tx)
	now := time.Now().UTC()
	var inserted int64
	for _, item := range data.Channel.Item {
		u, err := url.Parse(item.Link)
		if err != nil || safeURL(u) != nil || len(item.Link) > 2048 || strings.TrimSpace(item.Title) == "" {
			continue
		}
		u.Fragment = ""
		count, err := q.CreatePost(ctx, database.CreatePostParams{ID: uuid.New(), CreatedAt: now, UpdatedAt: now, Title: boundedText(item.Title, 500), Url: u.String(), Description: boundedText(item.Description, 16000), PublishedAt: publishedTime(item.PubDate), FeedID: feed.ID})
		if err != nil {
			return 0, fmt.Errorf("post insertion failed")
		}
		inserted += count
	}
	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("post commit failed")
	}
	return inserted, nil
}
func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) > 1 {
		return fmt.Errorf("browse takes at most one limit")
	}
	if len(cmd.args) == 1 {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil || n < 1 || n > 100 {
			return fmt.Errorf("limit must be 1-100")
		}
		limit = n
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	posts, err := s.db.GetPostsForUser(ctx, database.GetPostsForUserParams{UserID: user.ID, Limit: int32(limit)})
	if err != nil {
		return fmt.Errorf("post query failed")
	}
	for _, post := range posts {
		fmt.Printf("Title: %s\nURL: %s\n", plainTerminal(post.Title), plainTerminal(post.Url))
		if post.PublishedAt.Valid {
			fmt.Printf("Published: %s\n", post.PublishedAt.Time.UTC().Format(time.RFC3339))
		}
		fmt.Printf("%s\n---\n", plainTerminal(post.Description))
	}
	return nil
}
