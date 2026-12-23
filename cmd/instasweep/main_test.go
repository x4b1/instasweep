package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateKeepsSessionAndTicks(t *testing.T) {
	for _, ticks := range []string{".instadiff-chats.json", ".instadiff-selection.json"} {
		dir := t.TempDir()
		for name, content := range map[string]string{".instadiff": "session", ticks: "ticks"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		session := filepath.Join(dir, ".instasweep")
		cfg := config{sessionFile: session, defaultSessionFile: session}
		// The second time round there is nothing to move.
		for range 2 {
			selectionFile, err := migrate(cfg)
			if err != nil {
				t.Fatal(err)
			}
			for path, want := range map[string]string{session: "session", selectionFile: "ticks"} {
				if b, err := os.ReadFile(path); err != nil || string(b) != want {
					t.Fatalf("%s from %s: %q %v", path, ticks, b, err)
				}
			}
		}
	}
}
