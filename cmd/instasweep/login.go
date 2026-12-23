package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	"github.com/x4b1/instasweep/internal/browser"
	"github.com/x4b1/instasweep/internal/instagram"
)

// login reuses the stored session, or opens a browser window to sign in.
func login(ctx context.Context, path string) (*instagram.Client, error) {
	client, err := restore(ctx, path)
	if err != nil || client != nil {
		return client, err
	}

	slog.Info("sign in to Instagram in the Chrome window that opens")
	sessionID, err := browser.SessionID(ctx)
	if err != nil {
		return nil, err
	}

	return instagram.Login(ctx, sessionID, path)
}

// restore returns a nil client when there is no usable stored session.
func restore(ctx context.Context, path string) (*instagram.Client, error) {
	client, err := instagram.LoadSession(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("restoring session from %s: %w", path, err)
	}
	slog.Info("restoring session", "file", path)

	switch err := client.Ping(ctx); {
	case errors.Is(err, instagram.ErrAuth):
		return nil, os.Remove(path)
	case err != nil:
		// The session may still be good: don't discard it over a passing failure.
		slog.Warn("could not check the session", "error", err)
	}

	return client, nil
}
