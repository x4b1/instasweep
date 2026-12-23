package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

const pageSize = 200

// User is an Instagram account.
type User struct {
	ID         int64  `json:"id,string"` // a string: JavaScript numbers would round large IDs
	Username   string `json:"username"`
	Fullname   string `json:"fullname"`
	ProfilePic string `json:"picture"`
}

// Followers returns the accounts that follow us, by ID.
func (c *Client) Followers(ctx context.Context) (map[int64]User, error) {
	return c.friendships(ctx, "followers")
}

// Following returns the accounts we follow, by ID.
func (c *Client) Following(ctx context.Context) (map[int64]User, error) {
	return c.friendships(ctx, "following")
}

func (c *Client) friendships(ctx context.Context, kind string) (map[int64]User, error) {
	users := make(map[int64]User)
	q := url.Values{
		"count":          {strconv.Itoa(pageSize)},
		"rank_token":     {fmt.Sprintf("%d_%s", c.userID, c.deviceID)},
		"search_surface": {"follow_list_page"},
		"query":          {""},
		"enable_groups":  {"true"},
		"order":          {"date_followed_latest"}, // stable order; the ranked default shifts between requests
	}
	path := fmt.Sprintf("friendships/%d/%s/", c.userID, kind)
	next, err := c.paginate(ctx, path, q, maxPages, func(body []byte) (string, error) {
		var res struct {
			Users *[]struct {
				PK            json.Number `json:"pk"`
				Username      string      `json:"username"`
				FullName      string      `json:"full_name"`
				ProfilePicURL string      `json:"profile_pic_url"`
			} `json:"users"`
			NextMaxID cursor `json:"next_max_id"`
		}
		if err := json.Unmarshal(body, &res); err != nil {
			return "", fmt.Errorf("%s: %w", kind, err)
		}
		if res.Users == nil {
			return "", fmt.Errorf("%s: unexpected response: %.200s", kind, body)
		}

		for _, u := range *res.Users {
			id, err := u.PK.Int64()
			if err != nil {
				return "", fmt.Errorf("%s: %w", kind, err)
			}
			users[id] = User{ID: id, Username: u.Username, Fullname: u.FullName, ProfilePic: u.ProfilePicURL}
		}

		return string(res.NextMaxID), nil
	})
	if err != nil {
		return nil, err
	}
	// A partial list would make followers look like strangers.
	if next != "" {
		return nil, fmt.Errorf("%s: too many pages", kind)
	}

	return users, nil
}

// Friendship reports whether we follow the account and whether it follows us.
func (c *Client) Friendship(ctx context.Context, id int64) (following, followedBy bool, err error) {
	path := fmt.Sprintf("friendships/show/%d/", id)
	body, err := c.get(ctx, path, url.Values{"is_external_deeplink_profile_view": {"false"}})
	if err != nil {
		return false, false, err
	}

	var res struct {
		Following  *bool `json:"following"`
		FollowedBy *bool `json:"followed_by"`
	}
	// A missing field must not read as "does not follow us".
	if err := json.Unmarshal(body, &res); err != nil || res.Following == nil || res.FollowedBy == nil {
		return false, false, fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	return *res.Following, *res.FollowedBy, nil
}

// Unfollow stops following the account.
func (c *Client) Unfollow(ctx context.Context, id int64) error {
	target := strconv.FormatInt(id, 10)
	path := "friendships/destroy/" + target + "/"
	body, err := c.signedPost(ctx, path, map[string]any{"user_id": target, "container_module": "profile"})
	if err != nil {
		return err
	}

	var res struct {
		Status *struct {
			Following *bool `json:"following"`
		} `json:"friendship_status"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.Status == nil || res.Status.Following == nil || *res.Status.Following {
		return fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	return nil
}

func (c *Client) removeFollower(ctx context.Context, id string) error {
	path := "friendships/remove_follower/" + url.PathEscape(id) + "/"
	body, err := c.signedPost(ctx, path, map[string]any{"user_id": id})
	if err != nil {
		return err
	}
	var res struct {
		Status *struct {
			FollowedBy *bool `json:"followed_by"`
		} `json:"friendship_status"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.Status == nil || res.Status.FollowedBy == nil || *res.Status.FollowedBy {
		return fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	return nil
}
