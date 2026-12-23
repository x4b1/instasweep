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

// storyDays is how many days of the archive are asked for at once.
const storyDays = 50

func (c *Client) highlights(ctx context.Context) ([]Item, error) {
	path := "highlights/" + strconv.FormatInt(c.userID, 10) + "/highlights_tray/"
	body, err := c.get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	var res struct {
		Tray *[]struct {
			ID    string `json:"id"` // "highlight:<number>"
			Title string `json:"title"`
			Count int    `json:"media_count"`
			Cover struct {
				Image struct {
					URL string `json:"url"`
				} `json:"cropped_image_version"`
			} `json:"cover_media"`
		} `json:"tray"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.Tray == nil {
		return nil, fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}
	var items []Item
	for _, h := range *res.Tray {
		_, number, found := strings.Cut(h.ID, ":")
		if !found {
			return nil, fmt.Errorf("%s: unexpected id %q", path, h.ID)
		}
		items = append(items, Item{
			ID: h.ID, Title: h.Title, Subtitle: fmt.Sprintf("Stories: %d", h.Count),
			Picture: h.Cover.Image.URL, Full: h.Cover.Image.URL, URL: web + "stories/highlights/" + url.PathEscape(number) + "/",
		})
	}

	return items, nil
}

// stories reads the archive: first the days that have stories, then what is in them.
func (c *Client) stories(ctx context.Context, from string) ([]Item, string, error) {
	_, offset := time.Now().Zone()
	path := "archive/reel/day_shells_paginated/"
	var days []string
	q := url.Values{"timezone_offset": {strconv.Itoa(offset)}, "include_memories": {"0"}}
	if from != "" {
		q.Set("max_id", from)
	}
	next, err := c.paginate(ctx, path, q, batchPages,
		func(body []byte) (string, error) {
			var res struct {
				Items *[]struct {
					ID string `json:"id"`
				} `json:"items"`
				Next cursor `json:"max_id"`
			}
			if err := json.Unmarshal(body, &res); err != nil {
				return "", fmt.Errorf("%s: unexpected response: %w: %.200s", path, err, body)
			}
			if res.Items == nil {
				return "", fmt.Errorf("%s: unexpected response: %.200s", path, body)
			}
			for _, d := range *res.Items {
				days = append(days, d.ID)
			}

			return string(res.Next), nil
		})
	if err != nil {
		return nil, "", err
	}

	var items []Item
	for n := 0; n < len(days); n += storyDays {
		if n > 0 {
			if err := c.wait(ctx); err != nil {
				return nil, "", err
			}
		}
		found, err := c.storyReels(ctx, days[n:min(n+storyDays, len(days))])
		if err != nil {
			return nil, "", err
		}
		items = append(items, found...)
	}
	slices.SortStableFunc(items, func(a, b Item) int { return a.TakenAt.Compare(b.TakenAt) })

	return items, next, nil
}

func (c *Client) storyReels(ctx context.Context, days []string) ([]Item, error) {
	path := "feed/reels_media_stream/"
	body, err := c.signedPost(ctx, path, map[string]any{"reel_ids": days, "reason": "on_tap", "source": "archive", "batch_size": len(days)})
	if err != nil {
		return nil, err
	}

	// The reels come as an object, a list, or one field per day.
	var top map[string]json.RawMessage
	if err := json.Unmarshal(body, &top); err != nil {
		return nil, fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}
	var reels []json.RawMessage
	for key, value := range top {
		switch {
		case strings.HasPrefix(key, "archiveDay:"):
			reels = append(reels, value)
		case key == "reels" || key == "reels_media":
			var byID map[string]json.RawMessage
			var list []json.RawMessage
			if json.Unmarshal(value, &byID) == nil {
				for _, r := range byID {
					list = append(list, r)
				}
			} else if err := json.Unmarshal(value, &list); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			reels = append(reels, list...)
		}
	}
	// Days were asked for: an answer without any is not an empty archive.
	if len(reels) == 0 {
		return nil, fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	var items []Item
	seen := map[string]bool{}
	for _, raw := range reels {
		var reel struct {
			Items []mediaItem `json:"items"`
		}
		if err := json.Unmarshal(raw, &reel); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for _, m := range reel.Items {
			if !seen[m.ID] {
				seen[m.ID] = true
				it := m.item()
				it.URL, it.Subtitle = "", "" // archived stories have no page, and are ours
				items = append(items, it)
			}
		}
	}

	return items, nil
}
