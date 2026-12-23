package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Chat is a direct message thread.
type Chat struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Username     string    `json:"username"` // the other person in a one-to-one chat
	LastActivity time.Time `json:"lastActivity"`
	Group        bool      `json:"-"`
	Members      []string  `json:"-"` // the others in the thread
	Request      bool      `json:"request"`
}

type inboxPage struct {
	Inbox *struct {
		Threads  []thread `json:"threads"`
		HasOlder bool     `json:"has_older"`
		Cursor   string   `json:"oldest_cursor"`
	} `json:"inbox"`
}

type thread struct {
	ID       string      `json:"thread_id"`
	Title    string      `json:"thread_title"`
	Group    bool        `json:"is_group"`
	Activity json.Number `json:"last_activity_at"` // microseconds
	Users    []struct {
		Username string `json:"username"`
	} `json:"users"`
}

func (t thread) chat(request bool) Chat {
	c := Chat{ID: t.ID, Name: t.Title, Group: t.Group, Request: request}
	if len(t.Users) == 1 {
		c.Username = t.Users[0].Username
	}
	for _, u := range t.Users {
		c.Members = append(c.Members, u.Username)
	}
	if c.Name == "" {
		c.Name = strings.Join(c.Members, ", ")
	}
	if us, err := t.Activity.Int64(); err == nil && us > 0 {
		c.LastActivity = time.UnixMicro(us)
	}

	return c
}

// Chats lists the inbox, the message requests and the hidden requests.
func (c *Client) Chats(ctx context.Context) ([]Chat, error) {
	var chats []Chat
	seen := map[string]bool{}

	// Requests go first so a thread present in two boxes counts as a request.
	for _, box := range []string{"pending_inbox", "spam_inbox", "inbox"} {
		threads, err := c.threads(ctx, box)
		if err != nil {
			return nil, err
		}
		for _, t := range threads {
			if !seen[t.ID] {
				seen[t.ID] = true
				chats = append(chats, t.chat(box != "inbox"))
			}
		}
	}

	return chats, nil
}

func (c *Client) threads(ctx context.Context, box string) ([]thread, error) {
	q := url.Values{"visual_message_return_type": {"unseen"}, "persistentBadging": {"true"}}
	if box == "inbox" {
		q.Set("limit", "20")
		q.Set("thread_message_limit", "1")
	}

	var threads []thread
	for range maxPages {
		body, err := c.get(ctx, "direct_v2/"+box+"/", q)
		if err != nil {
			return nil, err
		}
		var res inboxPage
		if err := json.Unmarshal(body, &res); err != nil {
			return nil, fmt.Errorf("%s: %w", box, err)
		}
		if res.Inbox == nil {
			return nil, fmt.Errorf("%s: unexpected response", box)
		}
		threads = append(threads, res.Inbox.Threads...)

		if !res.Inbox.HasOlder || res.Inbox.Cursor == "" {
			return threads, nil
		}
		q.Set("cursor", res.Inbox.Cursor)
		q.Set("direction", "older")

		if err := c.wait(ctx); err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf("%s: too many pages", box)
}

// DeleteChat removes the chat from our side only.
func (c *Client) DeleteChat(ctx context.Context, id string) error {
	path := "direct_v2/threads/" + url.PathEscape(id) + "/hide/"
	body, err := c.post(ctx, path, url.Values{
		"should_move_future_requests_to_spam": {"false"},
		"_uuid":                               {c.deviceID},
	})

	return confirm(path, body, err)
}

// leaveGroup takes us out of a group chat.
func (c *Client) leaveGroup(ctx context.Context, id string) error {
	path := "direct_v2/threads/" + url.PathEscape(id) + "/leave/"
	body, err := c.post(ctx, path, url.Values{"_uuid": {c.deviceID}})

	return confirm(path, body, err)
}
