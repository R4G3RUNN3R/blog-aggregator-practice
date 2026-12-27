package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateConfigRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	p := filepath.Join(home, configFileName)
	if err := os.WriteFile(p, []byte(`{"db_url":"postgres://example"}`), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SetUser("alice"); err != nil {
		t.Fatal(err)
	}
	c, err = Read()
	if err != nil || c.CurrentUserName != "alice" || c.DBURL != "postgres://example" {
		t.Fatal("round-trip mismatch")
	}
	info, err := os.Stat(p)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("config not private")
	}
}
func TestRejectUnsafeConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	p := filepath.Join(home, configFileName)
	if err := os.WriteFile(p, []byte(`{"db_url":"postgres://example"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(); err == nil {
		t.Fatal("public file accepted")
	}
	if err := os.Chmod(p, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"db_url":"postgres://example"} {}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(); err == nil {
		t.Fatal("trailing JSON accepted")
	}
}
