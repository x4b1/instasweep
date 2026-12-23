package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

// confirm fails unless Instagram confirmed the action.
func confirm(path string, body []byte, err error) error {
	if err != nil {
		return err
	}
	var res struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.Status != "ok" {
		return fmt.Errorf("%s: unexpected response: %.200s", path, body)
	}

	return nil
}

func (c *Client) action(ctx context.Context, path string, fields map[string]any) error {
	body, err := c.signedPost(ctx, path, fields)

	return confirm(path, body, err)
}

// cursor is where the next page starts. Instagram sends it as a number or as any string.
type cursor string

func (c *cursor) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, (*string)(c))
	}
	if string(b) != "null" {
		*c = cursor(b) // as written: a float would round large numbers
	}

	return nil
}

// paginate hands each page to read, which returns the cursor after it, until there is
// none or the page limit is reached. next is where to go on from.
func (c *Client) paginate(ctx context.Context, path string, q url.Values, limit int, read func([]byte) (string, error)) (next string, err error) {
	for n := range limit {
		if n > 0 {
			if err := c.wait(ctx); err != nil {
				return "", err
			}
		}
		body, err := c.get(ctx, path, q)
		if err != nil {
			return "", err
		}
		next, err = read(body)
		if err != nil || next == "" {
			return "", err
		}
		q.Set("max_id", next)
	}

	return next, nil
}

func (c *Client) wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(c.pause):
		return nil
	}
}
