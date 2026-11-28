package liveops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// AccountOptions configures the game-side account client.
type AccountOptions struct {
	URL           string
	SecretsKey    string
	HTTP          *http.Client
	RefreshMargin time.Duration
}

// Account keeps the long-lived session in NSGo's secure secret store and refreshes short-lived bearer tokens safely across goroutines.
type Account struct {
	mu             sync.Mutex
	url, key       string
	http           *http.Client
	margin         time.Duration
	secrets        core.Secrets
	session, token string
	expires        time.Time
}

// NewAccount restores a session from cx.Secrets. It never writes a session to plain storage.
func NewAccount(cx *core.Scope, opts AccountOptions) (*Account, error) {
	if cx == nil || strings.TrimSpace(opts.URL) == "" {
		return nil, errors.New("liveops: account URL and scope are required")
	}
	key := opts.SecretsKey
	if key == "" {
		key = "liveops.account.session"
	}
	a := &Account{url: strings.TrimRight(opts.URL, "/"), key: key, http: opts.HTTP, margin: opts.RefreshMargin, secrets: cx.Secrets()}
	if a.margin <= 0 {
		a.margin = time.Minute
	}
	if session, ok, err := a.secrets.Get(key); err != nil {
		return nil, err
	} else if ok {
		a.session = session
	}
	return a, nil
}

// Token returns a current token, refreshing once when it expires within the configured margin.
func (a *Account) Token(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token != "" && time.Until(a.expires) > a.margin {
		return a.token, nil
	}
	if a.session == "" {
		return "", errors.New("liveops: account is signed out")
	}
	c, err := a.post(ctx, "/v1/refresh", map[string]string{"session": a.session})
	if err != nil {
		if errors.Is(err, ErrAccountInvalidSession) {
			a.clearLocked()
		}
		return "", err
	}
	a.session, a.token, a.expires = c.Session, c.Token, c.Expires
	if err := a.secrets.Set(a.key, a.session); err != nil {
		return "", err
	}
	return a.token, nil
}

// SignOut revokes the session and removes it from secure storage.
func (a *Account) SignOut(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == "" {
		return nil
	}
	_, err := a.post(ctx, "/v1/signout", map[string]string{"session": a.session})
	a.clearLocked()
	return err
}

var ErrAccountInvalidSession = errors.New("liveops: account session is invalid")

type accountCredentials struct {
	Session, Token string
	Expires        time.Time
}

func (a *Account) clearLocked() {
	a.session, a.token, a.expires = "", "", time.Time{}
	_ = a.secrets.Delete(a.key)
}
func (a *Account) post(ctx context.Context, path string, req any) (accountCredentials, error) {
	body, _ := json.Marshal(req)
	h := a.http
	if h == nil {
		h = http.DefaultClient
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url+path, bytes.NewReader(body))
	if err != nil {
		return accountCredentials{}, err
	}
	r.Header.Set("Content-Type", "application/json")
	resp, err := h.Do(r)
	if err != nil {
		return accountCredentials{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return accountCredentials{}, ErrAccountInvalidSession
	}
	if resp.StatusCode >= 300 {
		return accountCredentials{}, fmt.Errorf("liveops: account request %s: %s", path, resp.Status)
	}
	if path == "/v1/signout" {
		return accountCredentials{}, nil
	}
	var wire struct{ Session, Token, Expires string }
	if err := json.NewDecoder(resp.Body).Decode(&wire); err != nil {
		return accountCredentials{}, err
	}
	exp, err := time.Parse(time.RFC3339, wire.Expires)
	if err != nil {
		return accountCredentials{}, err
	}
	return accountCredentials{Session: wire.Session, Token: wire.Token, Expires: exp}, nil
}
