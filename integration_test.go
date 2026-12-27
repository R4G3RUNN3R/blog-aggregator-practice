package main

import (
	"context"
	"database/sql"
	"example.com/gator/internal/database"
	"github.com/google/uuid"
	"os"
	"testing"
	"time"
)

func TestResetBoundary(t *testing.T) {
	const dsn = "postgres://gator@127.0.0.1:55432/gator?sslmode=disable"
	if !resetAllowed(dsn, "1") {
		t.Fatal("isolated reset unexpectedly refused")
	}
	for _, candidate := range []string{dsn + "&host=external.example", dsn + "&port=5432", dsn + "&dbname=production", "postgres://gator@localhost:55432/gator?sslmode=disable", "postgres://gator@127.0.0.1:55432/other?sslmode=disable"} {
		if resetAllowed(candidate, "1") {
			t.Fatal("reset accepted unsafe configuration")
		}
	}
	if resetAllowed(dsn, "") {
		t.Fatal("reset accepted without explicit opt in")
	}
}
func TestPostPersistenceAndUserScope(t *testing.T) {
	if os.Getenv("GATOR_TEST_LOCAL") != "1" {
		t.Skip("set GATOR_TEST_LOCAL=1 for the isolated PostgreSQL test")
	}
	db, err := sql.Open("postgres", "postgres://gator@127.0.0.1:55432/gator?sslmode=disable")
	if err != nil {
		t.Fatal("DB open")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	q := database.New(db)
	s := &state{db: q, rawDB: db}
	now := time.Now().UTC()
	idA, idB := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{idA, idB} {
		_, err = q.CreateUser(ctx, database.CreateUserParams{ID: id, Name: "test-" + id.String(), CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal("fixture user")
		}
		defer db.ExecContext(context.Background(), "DELETE FROM users WHERE id=$1", id)
	}
	feed, err := q.CreateFeed(ctx, database.CreateFeedParams{ID: uuid.New(), CreatedAt: now, UpdatedAt: now, Name: "synthetic", Url: "https://example.com/" + idA.String(), UserID: idA})
	if err != nil {
		t.Fatal("fixture feed")
	}
	_, err = q.CreateFeedFollow(ctx, database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: now, UpdatedAt: now, UserID: idA, FeedID: feed.ID})
	if err != nil {
		t.Fatal("fixture follow")
	}
	var f RSSFeed
	f.Channel.Item = []RSSItem{{Title: "Newer", Link: feed.Url + "/new", PubDate: "2025-01-03T00:00:00Z"}, {Title: "Older", Link: feed.Url + "/old", PubDate: "2025-01-01T00:00:00Z"}}
	n, err := persistPosts(ctx, s, feed, &f)
	if n != 2 || err != nil {
		t.Fatalf("initial insert: %d %v", n, err)
	}
	n, err = persistPosts(ctx, s, feed, &f)
	if n != 0 || err != nil {
		t.Fatalf("duplicate insert: %d %v", n, err)
	}
	posts, err := q.GetPostsForUser(ctx, database.GetPostsForUserParams{UserID: idA, Limit: 1})
	if err != nil || len(posts) != 1 || posts[0].Title != "Newer" {
		t.Fatal("ranking or limit")
	}
	posts, err = q.GetPostsForUser(ctx, database.GetPostsForUserParams{UserID: idB, Limit: 10})
	if err != nil || len(posts) != 0 {
		t.Fatal("cross-user leak")
	}
	err = q.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{UserID: idA, FeedID: feed.ID})
	if err != nil {
		t.Fatal("unfollow")
	}
	posts, err = q.GetPostsForUser(ctx, database.GetPostsForUserParams{UserID: idA, Limit: 10})
	if err != nil || len(posts) != 0 {
		t.Fatal("unfollow did not hide posts")
	}
}
