package instagram

import (
	"context"
	"encoding/json"
	"fmt"
)

// UnlinkContacts deletes the address book uploaded to Instagram.
func (c *Client) UnlinkContacts(ctx context.Context) error {
	return c.action(ctx, "address_book/unlink/", map[string]any{})
}

// IsPrivate reports whether only approved people see the account.
func (c *Client) IsPrivate(ctx context.Context) (bool, error) {
	path := fmt.Sprintf("users/%d/info/", c.userID)
	body, err := c.get(ctx, path, nil)
	if err != nil {
		return false, err
	}
	var res struct {
		User struct {
			Private *bool `json:"is_private"`
		} `json:"user"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.User.Private == nil {
		return false, fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	return *res.User.Private, nil
}

// SetPrivate makes the account private.
func (c *Client) SetPrivate(ctx context.Context) error {
	return c.action(ctx, "accounts/set_private/", map[string]any{})
}
