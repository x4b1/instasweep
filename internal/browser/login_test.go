package browser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

func TestSessionID(t *testing.T) {
	// The cookie shows up on a later load, as it does after a real sign in.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/done" {
			http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "123%3Aabc", Path: "/", HttpOnly: true})
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<script>setTimeout(() => location.href = "/done", 1500)</script>`))
	}))
	defer srv.Close()

	if err := chromedp.Do(headless(t)); err != nil {
		t.Skipf("no usable Chrome: %v", err)
	}

	id, err := sessionID(context.Background(), srv.URL, chromedp.Headless, chromedp.NoSandbox)
	if err != nil || id != "123%3Aabc" {
		t.Fatalf("got %q, %v", id, err)
	}
}

func TestClosedWindow(t *testing.T) {
	ctx := headless(t)
	if err := chromedp.Do(ctx); err != nil {
		t.Skipf("no usable Chrome: %v", err)
	}
	if _, err := chromedp.Call(ctx, page.Close, cdp.Empty{}); err != nil {
		t.Fatal(err)
	}

	if _, err := readCookie(ctx, "http://localhost"); err == nil {
		t.Error("reading from a closed window succeeded")
	}
}

func headless(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := chromedp.NewExecAllocator(context.Background(), chromedp.Headless, chromedp.NoSandbox)
	t.Cleanup(cancel)
	ctx, cancel = chromedp.NewContext(ctx)
	t.Cleanup(cancel)

	return ctx
}
