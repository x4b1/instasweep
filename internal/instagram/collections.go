package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Collection is something on the account that can be listed and emptied item by item.
type Collection string

// Possible collections.
const (
	Followers  Collection = "followers"
	Likes      Collection = "likes"
	Saved      Collection = "saved"
	Tagged     Collection = "tagged"
	Highlights Collection = "highlights"
	Stories    Collection = "stories"
	Groups     Collection = "groups"
)

// Item is one entry of a collection.
type Item struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Subtitle string    `json:"subtitle"`
	Picture  string    `json:"picture"`
	Full     string    `json:"full"` // the largest picture, to look before removing
	Video    bool      `json:"video"`
	URL      string    `json:"url"` // the page on instagram.com, when there is one
	TakenAt  time.Time `json:"takenAt"`
}

const (
	// batchPages is what one read takes (about 20 items), so a list shows at once and fills as it is paged.
	batchPages = 1
	web        = "https://www.instagram.com/"
)

// List returns a batch of the collection, starting at from. next is empty when there is nothing after it.
func (c *Client) List(ctx context.Context, col Collection, from string) (items []Item, next string, err error) {
	// Going on with a list is paced like the pages within one read.
	if from != "" {
		if err := c.wait(ctx); err != nil {
			return nil, "", err
		}
	}
	switch col {
	case Likes:
		return c.mediaList(ctx, "feed/liked/", from)
	case Saved:
		return c.mediaList(ctx, "feed/saved/posts/", from)
	case Tagged:
		return c.mediaList(ctx, "usertags/"+strconv.FormatInt(c.userID, 10)+"/feed/", from)
	case Highlights:
		items, err = c.highlights(ctx)
	case Stories:
		return c.stories(ctx, from)
	case Groups:
		items, err = c.groups(ctx)
	default:
		err = fmt.Errorf("unknown collection %q", col)
	}

	return items, "", err
}

// Remove takes one item out of the collection: unlikes, unsaves, untags, leaves or deletes it.
func (c *Client) Remove(ctx context.Context, col Collection, id string) error {
	eid := url.PathEscape(id)
	switch col {
	case Followers:
		return c.removeFollower(ctx, id)
	case Likes:
		return c.action(ctx, "media/"+eid+"/unlike/", map[string]any{"media_id": id, "container_module": "feed_timeline"})
	case Saved:
		// Unsaving takes the media number, without the owner's.
		pk, _, _ := strings.Cut(id, "_")
		return c.action(ctx, "media/"+url.PathEscape(pk)+"/unsave/", map[string]any{"module_name": "feed_timeline"})
	case Tagged:
		return c.action(ctx, "usertags/"+eid+"/remove/", map[string]any{})
	case Highlights:
		return c.action(ctx, "highlights/"+eid+"/delete_reel/", map[string]any{})
	case Stories:
		return c.DeletePost(ctx, id)
	case Groups:
		return c.leaveGroup(ctx, id)
	}

	return fmt.Errorf("unknown collection %q", col)
}

func (c *Client) groups(ctx context.Context) ([]Item, error) {
	chats, err := c.Chats(ctx)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, ch := range chats {
		if ch.Group {
			items = append(items, Item{ID: ch.ID, Title: ch.Name, Subtitle: members(ch.Members), TakenAt: ch.LastActivity})
		}
	}
	slices.SortStableFunc(items, func(a, b Item) int { return a.TakenAt.Compare(b.TakenAt) })

	return items, nil
}

// members says who is in a group: names are often repeated or empty.
func members(names []string) string {
	const shown = 3
	if len(names) > shown {
		return fmt.Sprintf("%s and %d more", strings.Join(names[:shown], ", "), len(names)-shown)
	}

	return strings.Join(names, ", ")
}

func (m mediaItem) item() Item {
	p := m.post()
	owner := m.User.Username
	title, _, _ := strings.Cut(p.Caption, "\n")
	it := Item{ID: p.ID, Title: title, Subtitle: owner, Picture: p.Picture, Full: p.Full, Video: p.Video, TakenAt: p.TakenAt}
	if p.Code != "" {
		it.URL = web + "p/" + url.PathEscape(p.Code) + "/"
	}

	return it
}

// mediaList reads a paginated list of posts, in Instagram's order.
func (c *Client) mediaList(ctx context.Context, path, from string) ([]Item, string, error) {
	var items []Item
	seen := map[string]bool{}
	q := url.Values{}
	if from != "" {
		q.Set("max_id", from)
	}
	next, err := c.paginate(ctx, path, q, batchPages, func(body []byte) (string, error) {
		var res struct {
			// Saved posts come wrapped in "media".
			Items *[]struct {
				mediaItem
				Media *mediaItem `json:"media"`
			} `json:"items"`
			More *bool  `json:"more_available"`
			Next cursor `json:"next_max_id"`
		}
		if err := json.Unmarshal(body, &res); err != nil {
			return "", fmt.Errorf("%s: unexpected response: %w: %.200s", path, err, body)
		}
		if res.Items == nil {
			return "", fmt.Errorf("%s: unexpected response: %.200s", path, body)
		}
		for _, entry := range *res.Items {
			m := entry.mediaItem
			if entry.Media != nil {
				m = *entry.Media
			}
			if m.ID != "" && !seen[m.ID] {
				seen[m.ID] = true
				items = append(items, m.item())
			}
		}
		if res.More != nil && !*res.More {
			return "", nil
		}

		return string(res.Next), nil
	})

	return items, next, err
}
