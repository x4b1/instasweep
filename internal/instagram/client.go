// Package instagram is a minimal client for Instagram's private mobile API.
//
// It ports instagrapi's login_by_sessionid, friendships, direct and media endpoints.
package instagram

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Values mirror instagrapi 3.2.26; bump them if Instagram answers "needs_upgrade".
const (
	apiBase    = "https://i.instagram.com/api/v1/"
	appID      = "567067343352427"
	bloksVerID = "799db3e387d7a21a19c72918b8698b6cd28a1516ade363792c100ed45a0f9f0b"
	userAgent  = "Instagram 449.0.0.52.84 Android (34/14; 480dpi; 1344x2992; Google/google; Pixel 8 Pro; husky; husky; en_US; 1079242191)"

	maxPages    = 500
	authFailMsg = "login_required"
)

// ErrAuth reports that Instagram does not accept the session.
var ErrAuth = errors.New("instagram: not authenticated")

var leadingDigits = regexp.MustCompile(`^\d+`)

// Client calls the API on behalf of one signed in account.
type Client struct {
	http      *http.Client
	userID    int64
	sessionID string
	deviceID  string
	pause     time.Duration // wait between inbox pages
}

// NewClient builds a client from the browser's `sessionid` cookie.
func NewClient(sessionID string) (*Client, error) {
	sid, err := url.QueryUnescape(strings.TrimSpace(sessionID))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAuth, err)
	}
	id, err := strconv.ParseInt(leadingDigits.FindString(sid), 10, 64)
	if len(sid) <= 30 || err != nil {
		return nil, fmt.Errorf("%w: invalid sessionid", ErrAuth)
	}

	return &Client{
		http:      &http.Client{Timeout: 30 * time.Second},
		userID:    id,
		sessionID: sid,
		deviceID:  newUUID(),
		pause:     3 * time.Second,
	}, nil
}

// Ping checks that the session is valid.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.get(ctx, fmt.Sprintf("users/%d/info/", c.userID), nil)

	return err
}

func (c *Client) get(ctx context.Context, path string, q url.Values) ([]byte, error) {
	if q != nil {
		path += "?" + q.Encode()
	}

	return c.do(ctx, http.MethodGet, path, nil)
}

func (c *Client) post(ctx context.Context, path string, form url.Values) ([]byte, error) {
	return c.do(ctx, http.MethodPost, path, strings.NewReader(form.Encode()))
}

// signedPost sends fields, plus the ones that identify us, as the app signs an action.
func (c *Client) signedPost(ctx context.Context, path string, fields map[string]any) ([]byte, error) {
	fields["_uid"] = strconv.FormatInt(c.userID, 10)
	fields["_uuid"] = c.deviceID
	fields["device_id"] = "android-" + strings.ReplaceAll(c.deviceID, "-", "")[:16]
	fields["radio_type"] = "wifi-none"
	data, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}

	return c.post(ctx, path, url.Values{"signed_body": {"SIGNATURE." + string(data)}})
}

func (c *Client) do(ctx context.Context, method, path string, payload io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, apiBase+path, payload)
	if err != nil {
		return nil, err
	}

	auth, err := json.Marshal(map[string]any{
		"ds_user_id":                     strconv.FormatInt(c.userID, 10),
		"sessionid":                      c.sessionID,
		"should_use_header_over_cookies": true,
	})
	if err != nil {
		return nil, err
	}
	h := req.Header
	if payload != nil {
		h.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	}
	h.Set("User-Agent", userAgent)
	h.Set("Authorization", "Bearer IGT:2:"+base64.StdEncoding.EncodeToString(auth))
	h.Set("Cookie", fmt.Sprintf("sessionid=%s; ds_user_id=%d", url.QueryEscape(c.sessionID), c.userID))
	h.Set("X-IG-App-ID", appID)
	h.Set("X-Bloks-Version-Id", bloksVerID)
	h.Set("X-IG-Device-ID", c.deviceID)
	h.Set("X-IG-App-Locale", "en_US")
	h.Set("X-IG-Capabilities", "3brTv10=")
	h.Set("X-IG-Connection-Type", "WIFI")
	h.Set("IG-INTENDED-USER-ID", strconv.FormatInt(c.userID, 10))
	h.Set("Accept-Language", "en-US")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusOK {
		return body, nil
	}

	var e struct {
		Message   string `json:"message"`
		ErrorType string `json:"error_type"`
	}
	_ = json.Unmarshal(body, &e) // best effort: the status is reported either way
	err = fmt.Errorf("%s: status %d: %s %s", path, resp.StatusCode, e.Message, e.ErrorType)
	if e.Message == authFailMsg || resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("%w: %w", ErrAuth, err)
	}

	return nil, err
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails since Go 1.24
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
