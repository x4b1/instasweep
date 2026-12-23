package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// Post is one of our posts or reels.
type Post struct {
	ID       string    `json:"id"`
	Code     string    `json:"code"` // the address: instagram.com/p/<code>
	Caption  string    `json:"caption"`
	Picture  string    `json:"picture"`
	TakenAt  time.Time `json:"takenAt"`
	Likes    int       `json:"likes"`
	Comments int       `json:"comments"`
	Full     string    `json:"full"` // the largest picture, to look before removing
	Video    bool      `json:"video"`
}

type images struct {
	Candidates []struct {
		URL   string `json:"url"`
		Width int    `json:"width"`
	} `json:"candidates"`
}

// thumbWidth is enough for a tile on a dense screen.
const thumbWidth = 320

const videoType = 2

type mediaItem struct {
	ID        string `json:"id"`
	MediaType int    `json:"media_type"`
	Code      string `json:"code"`
	TakenAt   int64  `json:"taken_at"` // seconds
	Caption   *struct {
		Text string `json:"text"`
	} `json:"caption"`
	Images   images `json:"image_versions2"`
	Carousel []struct {
		Images images `json:"image_versions2"`
	} `json:"carousel_media"`
	Likes    int `json:"like_count"`
	Comments int `json:"comment_count"`
	User     struct {
		Username string `json:"username"`
	} `json:"user"`
}

func (m mediaItem) post() Post {
	p := Post{ID: m.ID, Code: m.Code, Likes: m.Likes, Comments: m.Comments}
	if m.TakenAt > 0 {
		p.TakenAt = time.Unix(m.TakenAt, 0)
	}
	if m.Caption != nil {
		p.Caption = m.Caption.Text
	}
	p.Video = m.MediaType == videoType
	img := m.cover()
	// Largest first: take the smallest that is wide enough, or else the last.
	if n := len(img.Candidates); n > 0 {
		p.Full = img.Candidates[0].URL
		p.Picture = img.Candidates[n-1].URL
		for i := n - 1; i >= 0; i-- {
			if img.Candidates[i].Width >= thumbWidth {
				p.Picture = img.Candidates[i].URL
				break
			}
		}
	}

	return p
}

// Posts lists what is on our profile.
func (c *Client) Posts(ctx context.Context) ([]Post, error) {
	q := url.Values{
		"count":          {"33"},
		"rank_token":     {fmt.Sprintf("%d_%s", c.userID, c.deviceID)},
		"ranked_content": {"true"},
	}
	var posts []Post
	seen := map[string]bool{}
	path := "feed/user/" + strconv.FormatInt(c.userID, 10) + "/"
	next, err := c.paginate(ctx, path, q, maxPages, func(body []byte) (string, error) {
		var res struct {
			Items *[]mediaItem `json:"items"`
			More  bool         `json:"more_available"`
			Next  cursor       `json:"next_max_id"`
		}
		if err := json.Unmarshal(body, &res); err != nil || res.Items == nil {
			return "", fmt.Errorf("posts: unexpected response: %.200s", body)
		}
		for _, m := range *res.Items {
			if !seen[m.ID] {
				seen[m.ID] = true
				posts = append(posts, m.post())
			}
		}
		if !res.More {
			return "", nil
		}

		return string(res.Next), nil
	})
	if err != nil {
		return nil, err
	}
	// A partial profile must not pass for the whole one.
	if next != "" {
		return nil, fmt.Errorf("posts: too many pages")
	}

	return posts, nil
}

// ArchivePost hides a post from the profile. It can be restored from Instagram's archive.
func (c *Client) ArchivePost(ctx context.Context, id string) error {
	return c.action(ctx, "media/"+url.PathEscape(id)+"/only_me/", map[string]any{"media_id": id})
}

// DeletePost removes a post for good.
func (c *Client) DeletePost(ctx context.Context, id string) error {
	path := "media/" + url.PathEscape(id) + "/delete/"
	body, err := c.signedPost(ctx, path, map[string]any{"media_id": id})
	if err != nil {
		return err
	}

	var res struct {
		Deleted bool `json:"did_delete"`
	}
	if err := json.Unmarshal(body, &res); err != nil || !res.Deleted {
		return fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	return nil
}

// cover is the images of the post, or of the first picture of a carousel.
func (m mediaItem) cover() images {
	if len(m.Images.Candidates) == 0 && len(m.Carousel) > 0 {
		return m.Carousel[0].Images
	}

	return m.Images
}
