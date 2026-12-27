package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil
}
func Read() (Config, error) {
	var c Config
	p, err := path()
	if err != nil {
		return c, err
	}
	info, err := os.Lstat(p)
	if err != nil {
		return c, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return c, fmt.Errorf("config must be a private regular file")
	}
	f, err := os.Open(p)
	if err != nil {
		return c, err
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 65536))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return c, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return c, fmt.Errorf("invalid config trailing data")
	}
	if c.DBURL == "" {
		return c, fmt.Errorf("database URL required")
	}
	return c, nil
}
func (c *Config) SetUser(user string) error {
	updated := *c
	updated.CurrentUserName = user
	p, err := path()
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".gatorconfig-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(updated); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), p); err != nil {
		return err
	}
	*c = updated
	return nil
}
