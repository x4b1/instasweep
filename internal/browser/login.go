// Package browser gets an Instagram session by letting the user sign in on the real site.
package browser

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

const (
	loginURL = "https://www.instagram.com/accounts/login/"
	timeout  = 10 * time.Minute
)

// SessionID opens a Chrome window with a throwaway profile and returns the
// `sessionid` cookie once the user has signed in.
func SessionID(ctx context.Context) (string, error) {
	// Not chromedp's defaults: they run headless and mark the browser as automated.
	return sessionID(ctx, loginURL, chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck)
}

func sessionID(ctx context.Context, url string, opts ...chromedp.ExecAllocatorOption) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ctx, cancel = chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	if _, err := chromedp.Run(ctx, chromedp.Navigate(url)); err != nil {
		return "", fmt.Errorf("opening Chrome: %w", err)
	}

	for {
		id, err := readCookie(ctx, url)
		if err != nil {
			return "", fmt.Errorf("login window closed before signing in: %w", err)
		}
		if id != "" {
			return id, nil
		}

		select {
		case <-ctx.Done():
			return "", fmt.Errorf("waiting for sign in: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

// readCookie returns an empty string while there is no session yet.
func readCookie(ctx context.Context, url string) (string, error) {
	// A closed window can leave the call unanswered.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res, err := chromedp.Call(ctx, network.GetCookies, network.GetCookiesParams{URLs: []string{url}})
	if err != nil {
		return "", err
	}
	for _, c := range res.Cookies {
		if c.Name == "sessionid" {
			return c.Value, nil
		}
	}

	return "", nil
}
