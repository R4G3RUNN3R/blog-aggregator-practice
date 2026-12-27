package main

import (
	"context"
	"database/sql"
	"errors"
	"example.com/gator/internal/database"
	"fmt"
	"github.com/google/uuid"
	"strings"
	"time"
)

func username(args []string) (string, error) {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" || len(args[0]) > 128 || strings.ContainsAny(args[0], "\r\n\t\x1b") {
		return "", fmt.Errorf("username required")
	}
	return args[0], nil
}
func handlerLogin(s *state, cmd command) error {
	name, err := username(cmd.args)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = s.db.GetUser(ctx, name)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("unknown user")
	}
	if err != nil {
		return fmt.Errorf("user lookup failed")
	}
	if err := s.cfg.SetUser(name); err != nil {
		return fmt.Errorf("user selection update failed")
	}
	fmt.Printf("User set to %s\n", name)
	return nil
}
func handlerRegister(s *state, cmd command) error {
	name, err := username(cmd.args)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	now := time.Now().UTC()
	user, err := s.db.CreateUser(ctx, database.CreateUserParams{ID: uuid.New(), CreatedAt: now, UpdatedAt: now, Name: name})
	if err != nil {
		return fmt.Errorf("registration failed; user may already exist")
	}
	if err = s.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("user created but local selection update failed")
	}
	fmt.Printf("User created: %s (%s)\n", user.Name, user.ID)
	return nil
}
func handlerUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("users accepts no arguments")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("user list failed")
	}
	for _, u := range users {
		if u.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", u.Name)
		} else {
			fmt.Printf("* %s\n", u.Name)
		}
	}
	return nil
}
