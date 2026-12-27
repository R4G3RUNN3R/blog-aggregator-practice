package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func scrapeFeeds(ctx context.Context, s *state) error {
	feed, err := s.db.GetNextFeedToFetch(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("select feed failed")
	}
	if err = s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		return fmt.Errorf("mark feed failed")
	}
	fmt.Printf("Fetching %s\n", plainTerminal(feed.Name))
	data, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return fmt.Errorf("fetch failed for %s", plainTerminal(feed.Name))
	}
	inserted, err := persistPosts(ctx, s, feed, data)
	if err != nil {
		return err
	}
	fmt.Printf("Stored %d new posts\n", inserted)
	return nil
}
func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("agg requires an interval")
	}
	interval, err := time.ParseDuration(cmd.args[0])
	if err != nil || interval < time.Minute {
		return errors.New("interval must be at least 1m to avoid excess requests")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	conn, err := s.rawDB.Conn(ctx)
	if err != nil {
		return errors.New("collector connection failed")
	}
	defer conn.Close()
	var locked bool
	if err = conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(742190530)").Scan(&locked); err != nil || !locked {
		return errors.New("another collector is running")
	}
	defer conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock(742190530)")
	fmt.Printf("Collecting feeds every %s\n", interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		attempt, stop := context.WithTimeout(ctx, 25*time.Second)
		if err := scrapeFeeds(attempt, s); err != nil && ctx.Err() == nil {
			fmt.Fprintln(os.Stderr, err)
		}
		stop()
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
