package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/x4b1/instasweep/internal/chats"
	"github.com/x4b1/instasweep/internal/collections"
	"github.com/x4b1/instasweep/internal/follows"
	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/posts"
	"github.com/x4b1/instasweep/internal/selection"
)

func TestProtect(t *testing.T) {
	h := protect(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, tc := range []struct {
		host, site string
		want       int
	}{
		{"localhost:3000", "same-origin", 200},
		{"127.0.0.1:3000", "", 200},
		{"localhost:3000", "cross-site", 403},
		{"evil.example:3000", "same-origin", 403},
	} {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/chats", nil)
		r.Host = tc.host
		r.Header.Set("Sec-Fetch-Site", tc.site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%+v: got %d", tc, w.Code)
		}
	}
}

type fake struct{}

func (fake) Chats(context.Context) ([]instagram.Chat, error) {
	return []instagram.Chat{{ID: "1", Name: "a", Request: true}}, nil
}
func (fake) DeleteChat(context.Context, string) error { return nil }

func (fake) Posts(context.Context) ([]instagram.Post, error) {
	return []instagram.Post{{ID: "9"}}, nil
}
func (fake) ArchivePost(context.Context, string) error { return nil }
func (fake) DeletePost(context.Context, string) error  { return nil }

func (fake) Friendship(context.Context, int64) (bool, bool, error) { return true, false, nil }
func (fake) Unfollow(context.Context, int64) error                 { return nil }

func (fake) Followers(context.Context) (map[int64]instagram.User, error) {
	return nil, instagram.ErrAuth
}

func (fake) Following(context.Context) (map[int64]instagram.User, error) { return nil, nil }

func (fake) List(context.Context, instagram.Collection, string) ([]instagram.Item, string, error) {
	return []instagram.Item{{ID: "5"}}, "next", nil
}
func (fake) IsPrivate(context.Context) (bool, error)                    { return true, nil }
func (fake) Remove(context.Context, instagram.Collection, string) error { return nil }
func (fake) UnlinkContacts(context.Context) error                       { return nil }
func (fake) SetPrivate(context.Context) error                           { return instagram.ErrAuth }

func TestProtectReads(t *testing.T) {
	h := protect(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for site, want := range map[string]int{"same-origin": 200, "none": 200, "cross-site": 403, "same-site": 403} {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/items/likes?refresh=1", nil)
		r.Host = "localhost:3000"
		r.Header.Set("Sec-Fetch-Site", site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: got %d", site, w.Code)
		}
	}
}

func TestAPI(t *testing.T) {
	store := selection.NewStore(t.TempDir() + "/state.json")
	h := NewHandler(fstest.MapFS{}, Services{
		Chats:       chats.NewService(fake{}, store),
		Posts:       posts.NewService(fake{}, store),
		Follows:     follows.NewService(fake{}, store),
		Collections: collections.NewService(fake{}, store),
		Jobs:        job.NewRunner(nil, store.Check),
		Privacy:     fake{},
	})
	call := func(method, path, body string) (int, string) {
		r := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
		r.Host = "localhost:3000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		return w.Code, w.Body.String()
	}

	if code, _ := call("POST", "/api/chats/select", `{"ids":["1"],"selected":true}`); code != 204 {
		t.Fatalf("select: %d", code)
	}
	if code, body := call("GET", "/api/chats", ""); code != 200 || !strings.Contains(body, `"selected":true`) {
		t.Fatalf("chats: %d %s", code, body)
	}
	if code, _ := call("POST", "/api/posts/select", `{"ids":["9"],"selected":true}`); code != 204 {
		t.Fatalf("select post: %d", code)
	}
	if code, body := call("GET", "/api/posts", ""); code != 200 || !strings.Contains(body, `"selected":true`) {
		t.Fatalf("posts: %d %s", code, body)
	}
	if code, _ := call("POST", "/api/job", `nope`); code != 400 {
		t.Fatalf("bad body: %d", code)
	}
	if code, _ := call("POST", "/api/job", `{"tasks":[{"kind":"nope","ids":["1"]}]}`); code != 400 {
		t.Fatalf("unknown kind: %d", code)
	}
	if code, _ := call("POST", "/api/job", `{"tasks":[]}`); code != 400 {
		t.Fatalf("empty queue: %d", code)
	}
	if code, _ := call("POST", "/api/items/likes/select", `{"ids":["5"],"selected":true}`); code != 204 {
		t.Fatalf("select item: %d", code)
	}
	if code, body := call("GET", "/api/items/likes", ""); code != 200 || !strings.Contains(body, `"selected":true`) || !strings.Contains(body, `"more":true`) {
		t.Fatalf("items: %d %s", code, body)
	}
	if code, body := call("GET", "/api/selection", ""); code != 200 || !strings.Contains(body, `"likes":{"ids":["5"],"read":1,"more":true}`) || !strings.Contains(body, `"saved":{"ids":[],"read":null,"more":false}`) {
		t.Fatalf("selection: %d %s", code, body)
	}
	if code, _ := call("GET", "/api/items/nope", ""); code != 404 {
		t.Fatalf("unknown collection: %d", code)
	}
	if code, body := call("GET", "/api/privacy", ""); code != 200 || !strings.Contains(body, `"private":true`) {
		t.Fatalf("privacy: %d %s", code, body)
	}
	if code, _ := call("POST", "/api/privacy/contacts", ""); code != 204 {
		t.Fatalf("unlink: %d", code)
	}
	if code, _ := call("POST", "/api/privacy/private", ""); code != 401 {
		t.Fatalf("private: %d", code)
	}
	if code, _ := call("POST", "/api/follows/plan", `{"ids":["1"],"action":"nope"}`); code != 400 {
		t.Fatalf("unknown action: %d", code)
	}
	if code, _ := call("POST", "/api/follows/plan", `{"ids":["1"],"action":"keep"}`); code != 401 {
		t.Fatalf("plan with an expired session: %d", code)
	}
	if code, _ := call("GET", "/api/follows", ""); code != 401 {
		t.Fatalf("expired session: %d", code)
	}
}

func TestPhotoRejectsForeignURLs(t *testing.T) {
	for _, src := range []string{"http://x.fbcdn.net/a", "https://evil.example/a", "https://fbcdn.net.evil.example/a"} {
		w := httptest.NewRecorder()
		newPhotoProxy().ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/profile-photo?url="+src, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d", src, w.Code)
		}
	}
}
