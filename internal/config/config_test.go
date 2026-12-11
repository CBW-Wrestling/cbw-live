package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const base = "ARENA_CLIENT_ID=a\nARENA_CLIENT_SECRET=b\nARENA_API_KEY=c\nMERCURE_JWT_KEY=d\n"

func load(t *testing.T, env string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(p, []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestTeamsSourceIsOptional(t *testing.T) {
	c, err := load(t, base)
	if err != nil || c.TeamsURL != "" {
		t.Fatalf("sem TEAMS_URL: %v %q", err, c.TeamsURL)
	}
}

func TestTeamsSource(t *testing.T) {
	c, err := load(t, base+"TEAMS_URL=http://x:8890/\nTEAMS_CLIENT_ID=i\nTEAMS_CLIENT_SECRET=s\nTEAMS_API_KEY=k\n")
	if err != nil {
		t.Fatal(err)
	}
	if c.TeamsURL != "http://x:8890" || c.TeamsClientID != "i" || c.TeamsClientSecret != "s" || c.TeamsAPIKey != "k" {
		t.Fatalf("%+v", c)
	}
	if _, err := load(t, base+"TEAMS_URL=http://x\n"); err == nil || !strings.Contains(err.Error(), "TEAMS_API_KEY") {
		t.Fatalf("faltando credenciais: %v", err)
	}
}
