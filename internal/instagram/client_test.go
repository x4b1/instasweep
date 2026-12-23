package instagram

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type transport func(*http.Request) (int, string)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	code, body := f(r)

	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func testClient(t *testing.T, f transport) *Client {
	t.Helper()
	c, err := NewClient("123" + strings.Repeat("x", 40))
	if err != nil {
		t.Fatal(err)
	}
	c.http, c.pause = &http.Client{Transport: f}, 0

	return c
}

func TestChats(t *testing.T) {
	c := testClient(t, func(r *http.Request) (int, string) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/pending_inbox/"):
			return 200, `{"inbox":{"threads":[{"thread_id":"req","users":[{"username":"a"},{"username":"b"}]}]}}`
		case strings.HasSuffix(r.URL.Path, "/spam_inbox/"):
			return 200, `{"inbox":{"threads":[]}}`
		case r.URL.Query().Get("cursor") == "":
			return 200, `{"inbox":{"threads":[{"thread_id":"req"}],"has_older":true,"oldest_cursor":"next"}}`
		}

		return 200, `{"inbox":{"threads":[{"thread_id":"old","thread_title":"t","last_activity_at":1000000}]}}`
	})

	chats, err := c.Chats(context.Background())
	if err != nil || len(chats) != 2 {
		t.Fatalf("chats: %+v %v", chats, err)
	}
	if r := chats[0]; !r.Request || r.Name != "a, b" {
		t.Errorf("request: %+v", r)
	}
	if o := chats[1]; o.Request || o.Name != "t" || o.LastActivity.Unix() != 1 {
		t.Errorf("inbox: %+v", o)
	}
}

func TestErrors(t *testing.T) {
	code, body := 400, `{"message":"login_required"}`
	c := testClient(t, func(*http.Request) (int, string) { return code, body })

	if err := c.Ping(context.Background()); !errors.Is(err, ErrAuth) {
		t.Errorf("login_required: %v", err)
	}
	body = `{"message":"feedback_required"}`
	if err := c.DeleteChat(context.Background(), "1"); err == nil || errors.Is(err, ErrAuth) {
		t.Errorf("feedback_required: %v", err)
	}
	code, body = 200, `{"status":"fail"}`
	if err := c.DeleteChat(context.Background(), "1"); err == nil {
		t.Error("delete accepted a failed status")
	}
}

func TestUnfollow(t *testing.T) {
	body := `{"following":true,"followed_by":false}`
	c := testClient(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil || r.URL.Path != "/api/v1/friendships/destroy/7/" ||
				!strings.HasPrefix(r.PostForm.Get("signed_body"), `SIGNATURE.{`) {
				t.Errorf("request: %s %v", r.URL.Path, r.PostForm)
			}
		}

		return 200, body
	})

	if following, followedBy, err := c.Friendship(context.Background(), 7); err != nil || !following || followedBy {
		t.Errorf("friendship: %v %v %v", following, followedBy, err)
	}
	for _, body = range []string{`{}`, `{"following":true}`} {
		if _, _, err := c.Friendship(context.Background(), 7); err == nil {
			t.Errorf("friendship accepted %s", body)
		}
	}
	body = `{"friendship_status":{"following":false}}`
	if err := c.Unfollow(context.Background(), 7); err != nil {
		t.Error(err)
	}
	for _, body = range []string{`{"status":"ok"}`, `{"friendship_status":{"following":true}}`} {
		if err := c.Unfollow(context.Background(), 7); err == nil {
			t.Errorf("unfollow accepted %s", body)
		}
	}
}

func TestPosts(t *testing.T) {
	body := `{"status":"ok"}`
	c := testClient(t, func(r *http.Request) (int, string) {
		switch {
		case r.Method == http.MethodPost:
			if err := r.ParseForm(); err != nil || (r.URL.Path != "/api/v1/media/5_123/only_me/" && r.URL.Path != "/api/v1/media/5_123/delete/") ||
				!strings.Contains(r.PostForm.Get("signed_body"), `"media_id":"5_123"`) {
				t.Errorf("request: %s %v", r.URL.Path, r.PostForm)
			}

			return 200, body
		case r.URL.Query().Get("max_id") == "":
			return 200, `{"items":[{"id":"1","taken_at":1,"caption":null,"carousel_media":[{"image_versions2":{"candidates":[{"url":"big"},{"url":"small"}]}}]}],"more_available":true,"next_max_id":"1"}`
		}

		return 200, `{"items":[{"id":"2","caption":{"text":"hi"}}],"more_available":false}`
	})

	posts, err := c.Posts(context.Background())
	if err != nil || len(posts) != 2 || posts[0].Picture != "small" || posts[0].TakenAt.Unix() != 1 || posts[1].Caption != "hi" {
		t.Fatalf("posts: %+v %v", posts, err)
	}
	if err := c.ArchivePost(context.Background(), "5_123"); err != nil {
		t.Error(err)
	}
	body = `{"status":"fail"}`
	if err := c.ArchivePost(context.Background(), "5_123"); err == nil {
		t.Error("archive accepted a failed status")
	}
	for _, body = range []string{`{"status":"ok"}`, `{"did_delete":false}`} {
		if err := c.DeletePost(context.Background(), "5_123"); err == nil {
			t.Errorf("delete accepted %s", body)
		}
	}
	body = `{"did_delete":true}`
	if err := c.DeletePost(context.Background(), "5_123"); err != nil {
		t.Error(err)
	}
}

func TestCollections(t *testing.T) {
	ctx := context.Background()
	reply := `{"status":"ok"}`
	var posted []string
	c := testClient(t, func(r *http.Request) (int, string) {
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
		switch {
		case r.Method == http.MethodPost && path == "feed/reels_media_stream/":
			return 200, `{"reels":{"archiveDay:1":{"items":[{"id":"7_123","code":"x","taken_at":5}]}}}`
		case r.Method == http.MethodPost:
			posted = append(posted, path)

			return 200, reply
		case path == "feed/liked/" && r.URL.Query().Get("max_id") == "":
			return 200, `{"items":[{"id":"1_9","code":"abc","caption":{"text":"one\ntwo"},"user":{"username":"bo"}}],"more_available":true,"next_max_id":12345678901234567}`
		case path == "feed/liked/":
			if got := r.URL.Query().Get("max_id"); got != "12345678901234567" {
				t.Errorf("cursor: %s", got)
			}

			return 200, `{"items":[{"id":"2_9"}],"more_available":false}`
		case path == "feed/saved/posts/":
			return 200, `{"items":[{"media":{"id":"3_9"}}],"more_available":false}`
		case strings.HasSuffix(path, "highlights_tray/"):
			return 200, `{"tray":[{"id":"highlight:4","title":"trip","media_count":2}]}`
		case path == "archive/reel/day_shells_paginated/":
			return 200, `{"items":[{"id":"archiveDay:1"}]}`
		}

		return 200, `{}`
	})

	for col, want := range map[Collection]string{Likes: "1_9 2_9", Saved: "3_9", Highlights: "highlight:4", Stories: "7_123"} {
		items, next, err := listAll(ctx, c, col)
		var ids []string
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		if err != nil || next != "" || strings.Join(ids, " ") != want {
			t.Errorf("%s: %v %q %v", col, ids, next, err)
		}
		if col == Likes && len(items) > 0 && (items[0].Title != "one" || items[0].Subtitle != "bo" || items[0].URL != web+"p/abc/") {
			t.Errorf("item: %+v", items[0])
		}
	}
	// An answer we do not understand is not an empty collection.
	if _, _, err := c.List(ctx, Tagged, ""); err == nil {
		t.Error("tagged accepted an empty answer")
	}

	for col, id := range map[Collection]string{Likes: "1_9", Saved: "3_9", Tagged: "5_9", Highlights: "highlight:4", Groups: "88"} {
		if err := c.Remove(ctx, col, id); err != nil {
			t.Errorf("%s: %v", col, err)
		}
	}
	slices.Sort(posted)
	want := []string{"direct_v2/threads/88/leave/", "highlights/highlight:4/delete_reel/", "media/1_9/unlike/", "media/3/unsave/", "usertags/5_9/remove/"}
	if !slices.Equal(posted, want) {
		t.Errorf("posted: %v", posted)
	}
	if err := c.Remove(ctx, Followers, "6"); err == nil {
		t.Error("remove follower accepted a reply without the friendship")
	}
	reply = `{"friendship_status":{"followed_by":false}}`
	if err := c.Remove(ctx, Followers, "6"); err != nil {
		t.Error(err)
	}
	reply = `{"status":"fail"}`
	if err := c.SetPrivate(ctx); err == nil {
		t.Error("set private accepted a failed status")
	}
}

func TestFollowersAndPrivacy(t *testing.T) {
	ctx := context.Background()
	info := `{"user":{"is_private":true}}`
	c := testClient(t, func(*http.Request) (int, string) {
		return 200, info
	})

	if private, err := c.IsPrivate(ctx); err != nil || !private {
		t.Errorf("private: %v %v", private, err)
	}
	info = `{"user":{}}`
	if _, err := c.IsPrivate(ctx); err == nil {
		t.Error("a missing field read as public")
	}
}

// The cursor is not always a number: the archive sends text, or nothing.
func TestStoryCursor(t *testing.T) {
	var cursors []string
	c := testClient(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodPost {
			return 200, `{"reels":{"archiveDay:1":{"items":[{"id":"7"}]}}}`
		}
		cursors = append(cursors, r.URL.Query().Get("max_id"))
		if len(cursors) == 1 {
			return 200, `{"memories":{"items":[]},"items":[{"id":"archiveDay:1"}],"max_id":"abc=="}`
		}

		return 200, `{"items":[],"max_id":""}`
	})

	items, next, err := listAll(context.Background(), c, Stories)
	if err != nil || next != "" || len(items) != 1 || !slices.Equal(cursors, []string{"", "abc=="}) {
		t.Fatalf("stories: %+v %q %v %q", items, next, err, cursors)
	}
}

func TestFollowersRejectsUnknownReply(t *testing.T) {
	c := testClient(t, func(*http.Request) (int, string) { return 200, `{"status":"fail"}` })

	if users, err := c.Followers(context.Background()); err == nil {
		t.Errorf("read as empty: %v", users)
	}
}

func TestMembers(t *testing.T) {
	for names, want := range map[string]string{"": "", "a b": "a, b", "a b c d e": "a, b, c and 2 more"} {
		if got := members(strings.Fields(names)); got != want {
			t.Errorf("members(%q) = %q, want %q", names, got, want)
		}
	}
}

// listAll reads a collection batch after batch.
func listAll(ctx context.Context, c *Client, col Collection) (items []Item, next string, err error) {
	for {
		var batch []Item
		batch, next, err = c.List(ctx, col, next)
		items = append(items, batch...)
		if err != nil || next == "" {
			return items, next, err
		}
	}
}
