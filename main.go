package main

import (
	"context"
	"database/sql"
	"example.com/gator/internal/config"
	"example.com/gator/internal/database"
	"fmt"
	_ "github.com/lib/pq"
	"os"
	"time"
)

type state struct {
	cfg   *config.Config
	db    *database.Queries
	rawDB *sql.DB
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("command required")
	}
	cfg, err := config.Read()
	if err != nil {
		return fmt.Errorf("configuration error")
	}
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		return fmt.Errorf("database configuration invalid")
	}
	defer db.Close()
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		return fmt.Errorf("database connection failed")
	}
	s := &state{cfg: &cfg, db: database.New(db), rawDB: db}
	registry := commands{handlers: make(map[string]func(*state, command) error)}
	registry.register("login", handlerLogin)
	registry.register("register", handlerRegister)
	registry.register("reset", handlerReset)
	registry.register("users", handlerUsers)
	registry.register("agg", handlerAgg)
	registry.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	registry.register("feeds", handlerFeeds)
	registry.register("follow", middlewareLoggedIn(handlerFollow))
	registry.register("following", middlewareLoggedIn(handlerFollowing))
	registry.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	registry.register("browse", middlewareLoggedIn(handlerBrowse))
	return registry.run(s, command{name: args[0], args: args[1:]})
}
