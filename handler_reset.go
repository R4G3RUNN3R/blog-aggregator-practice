package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"
)

func resetAllowed(raw string, allow string) bool {
	u, err := url.Parse(raw)
	return err == nil && allow == "1" && u.Scheme == "postgres" && u.Host == "127.0.0.1:55432" && u.Path == "/gator" && u.User != nil && u.User.Username() == "gator" && u.RawQuery == "sslmode=disable" && u.Fragment == "" && u.User.String() == "gator"
}
func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("reset accepts no arguments")
	}
	if !resetAllowed(s.cfg.DBURL, os.Getenv("GATOR_ALLOW_RESET")) {
		return fmt.Errorf("reset refused outside explicit isolated training configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.db.ResetUsers(ctx); err != nil {
		return fmt.Errorf("database reset failed")
	}
	if err := s.cfg.SetUser(""); err != nil {
		return fmt.Errorf("database cleared; local user selection could not be cleared")
	}
	fmt.Println("Training database reset")
	return nil
}
