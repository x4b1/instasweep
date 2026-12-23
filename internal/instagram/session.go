package instagram

import (
	"context"
	"os"
)

// LoadSession builds a client from a session file written by Login.
func LoadSession(path string) (*Client, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return NewClient(string(b))
}

// Login validates the sessionid and stores it in path.
func Login(ctx context.Context, sessionID, path string) (*Client, error) {
	c, err := NewClient(sessionID)
	if err != nil {
		return nil, err
	}
	if err := c.Ping(ctx); err != nil {
		return nil, err
	}

	return c, os.WriteFile(path, []byte(c.sessionID), 0o600)
}
