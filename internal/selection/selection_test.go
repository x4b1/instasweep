package selection

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	// The format older versions wrote.
	if err := os.WriteFile(path, []byte(`{"chats":{"1":true},"items":{"likes":{"5":true}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(path)
	if err := s.Set(Users, []string{"2"}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("saved", []string{"6", "7"}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("saved", []string{"7"}, false); err != nil {
		t.Fatal(err)
	}
	for list, id := range map[string]string{Chats: "1", Users: "2", "likes": "5", "saved": "6"} {
		if ids, err := NewStore(path).Ticked(list); err != nil || len(ids) != 1 || !ids[id] {
			t.Errorf("%s: %v %v", list, ids, err)
		}
	}
}

func TestCorruptFileIsNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(path)

	if err := s.Set(Chats, []string{"1"}, true); err == nil {
		t.Error("Set accepted a corrupt file")
	}
	if err := s.Check(); err == nil {
		t.Error("Check accepted a corrupt file")
	}
	if b, _ := os.ReadFile(path); string(b) != "{broken" {
		t.Errorf("file changed: %s", b)
	}
}
