package main

import (
	"context"
	"example.com/gator/internal/database"
	"fmt"
	"time"
)

func middlewareLoggedIn(handler func(*state, command, database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		user, err := s.db.GetUser(ctx, s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("select an existing user first")
		}
		return handler(s, cmd, user)
	}
}
