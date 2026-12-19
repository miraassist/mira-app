// Package massapi talks to Music Assistant's own interface, a WebSocket at
// the server's address, for what Home Assistant does not offer: a podcast's
// episodes and an audiobook's chapters (docs/spec/music-players.md, part 12).
// A call connects, sends auth with the token, sends its commands and closes
// (decision 75).
package massapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/retry"
)

// Bound is how long one attempt of a call may take (connect, auth and the
// commands); the server answered within 0.7 s on live.
const Bound = 10 * time.Second

// readLimit bounds one message: an audiobook's chapters come in one answer
// (258 in the largest tried, a few dozen KB).
const readLimit = 8 << 20

// Policy is the retry of a call: a refused or lost connection and a timeout
// are tried again twice, after 0.5 s and 1 s; everything else is fatal
// (docs/spec/music-players.md, part 12, Its errors).
var Policy = retry.Policy{Attempts: 3, First: 500 * time.Millisecond, Growth: retry.Exponential}

// Client is Music Assistant's interface with a token of a user with the
// role user (decision 73).
type Client struct {
	Token string
	Log   *slog.Logger
	// Clock is what the retry waits on; nil is the real clock.
	Clock clock.Clock
	// Dial opens the WebSocket; nil is websocket.Dial.
	Dial func(ctx context.Context, url string) (*websocket.Conn, error)
}

// Error is an answer of Music Assistant with an error_code: fatal.
type Error struct {
	Command string
	Code    int
	Details string
}

func (e *Error) Error() string {
	return fmt.Sprintf("Music Assistant answered %s with error %d: %s", e.Command, e.Code, e.Details)
}

// Retryable says another attempt would not help.
func (e *Error) Retryable() bool { return false }

// AuthError is a refused token: fatal.
type AuthError struct {
	Server, Details string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("Music Assistant at %s refused the token: %s", e.Server, e.Details)
}

// Retryable says another attempt would not help.
func (e *AuthError) Retryable() bool { return false }

// ServerURL is the interface's address from a Music Assistant player's
// device configuration_url, "{server_url}/#/settings/editplayer/{id}"
// (decision 69): ws://host:port/ws, wss for https. False when it is none.
func ServerURL(configurationURL string) (string, bool) {
	base, _, _ := strings.Cut(strings.TrimSpace(configurationURL), "#")
	u, err := url.Parse(strings.TrimSuffix(base, "/"))
	if err != nil || u.Host == "" {
		return "", false
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	default:
		return "", false
	}
	u.Path = strings.TrimSuffix(u.Path, "/") + "/ws"
	u.RawQuery, u.Fragment = "", ""
	return u.String(), true
}

// ServerOf is the interface's address from the first device, by its id,
// whose configuration_url is a Music Assistant player's
// ("{server_url}/#/settings/editplayer/{id}"); false when there is none.
func ServerOf(configurationURLs map[string]string) (string, bool) {
	ids := make([]string, 0, len(configurationURLs))
	for id, u := range configurationURLs {
		if strings.Contains(u, "/#/settings/editplayer/") {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		if u, ok := ServerURL(configurationURLs[id]); ok {
			return u, true
		}
	}
	return "", false
}

// Check connects to server and sends auth: whether the token is taken
// (docs/spec/music-players.md, decision 77).
func (c *Client) Check(ctx context.Context, server string) error {
	return c.Do(ctx, server, func(context.Context, *Session) error { return nil })
}

// Session is one connection after auth; Call sends a command on it.
type Session struct {
	conn   *websocket.Conn
	server string
	next   int
}

// Call sends command with args and reads its answer's result into out (nil
// skips it). Messages without its message_id (events) are passed over.
func (s *Session) Call(ctx context.Context, command string, args map[string]any, out any) error {
	s.next++
	id := strconv.Itoa(s.next)
	msg, err := json.Marshal(map[string]any{"message_id": id, "command": command, "args": args})
	if err != nil {
		return retry.Fatal(fmt.Errorf("the arguments of %s do not encode: %w", command, err))
	}
	if err := s.conn.Write(ctx, websocket.MessageText, msg); err != nil {
		return fmt.Errorf("sending %s to %s: %w", command, s.server, err)
	}
	for {
		_, data, err := s.conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("reading the answer to %s from %s: %w", command, s.server, err)
		}
		var ans struct {
			MessageID json.RawMessage `json:"message_id"`
			Result    json.RawMessage `json:"result"`
			ErrorCode *int            `json:"error_code"`
			Details   string          `json:"details"`
		}
		if err := json.Unmarshal(data, &ans); err != nil {
			return retry.Fatal(fmt.Errorf("the answer to %s from %s does not parse: %w (%.200q)", command, s.server, err, string(data)))
		}
		if strings.Trim(string(ans.MessageID), `"`) != id {
			continue
		}
		if ans.ErrorCode != nil {
			return &Error{Command: command, Code: *ans.ErrorCode, Details: ans.Details}
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(ans.Result, out); err != nil {
			return retry.Fatal(fmt.Errorf("the result of %s from %s does not parse: %w (%.200q)", command, s.server, err, string(ans.Result)))
		}
		return nil
	}
}

// Do connects to server, sends auth and runs fn on the session; a
// retryable failure is tried again (Policy), each attempt bounded by Bound.
func (c *Client) Do(ctx context.Context, server string, fn func(context.Context, *Session) error) error {
	log := c.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	p := Policy
	p.Clock = c.Clock
	return retry.Do(ctx, p, func(ctx context.Context) error {
		return c.attempt(ctx, server, fn)
	}, retry.Warn(log, "Music Assistant's interface", p, "server", server))
}

func (c *Client) attempt(ctx context.Context, server string, fn func(context.Context, *Session) error) error {
	// A safety net against another server; no test waits for it (the fakes
	// answer at once). real time: a bound of one attempt.
	ctx, cancel := context.WithTimeout(ctx, Bound)
	defer cancel()
	dial := c.Dial
	if dial == nil {
		dial = func(ctx context.Context, u string) (*websocket.Conn, error) {
			conn, _, err := websocket.Dial(ctx, u, nil)
			return conn, err
		}
	}
	conn, err := dial(ctx, server)
	if err != nil {
		return fmt.Errorf("connecting to Music Assistant at %s: %w", server, err)
	}
	defer func() { _ = conn.CloseNow() }() // after a normal close a no-op; its error says nothing more
	conn.SetReadLimit(readLimit)
	// The server sends its info first.
	if _, _, err := conn.Read(ctx); err != nil {
		return fmt.Errorf("reading Music Assistant's greeting at %s: %w", server, err)
	}
	s := &Session{conn: conn, server: server}
	var auth struct {
		Authenticated bool `json:"authenticated"`
	}
	if err := s.Call(ctx, "auth", map[string]any{"token": c.Token}, &auth); err != nil {
		var e *Error
		if errors.As(err, &e) {
			return &AuthError{Server: server, Details: e.Details}
		}
		return err
	}
	if !auth.Authenticated {
		return &AuthError{Server: server, Details: "not authenticated"}
	}
	if err := fn(ctx, s); err != nil {
		return err
	}
	_ = conn.Close(websocket.StatusNormalClosure, "")
	return nil
}

// Podcast is a show found by its name.
type Podcast struct {
	ItemID   string `json:"item_id"`
	Provider string `json:"provider"`
	Name     string `json:"name"`
	URI      string `json:"uri"`
}

// Episode is one of a show's episodes.
type Episode struct {
	Name string `json:"name"`
	URI  string `json:"uri"`
}

// Newest is the part that asks for a show's newest episode: no search.
const Newest = "newest"

// Episodes finds the show by its name (music/search, the first hit) and its
// episodes for part (music/podcasts/podcast_episodes with search; Newest
// without, one): rows A2 to A6. A show not found is the zero Podcast.
func (c *Client) Episodes(ctx context.Context, server, show, part string, limit int) (Podcast, []Episode, error) {
	var pod Podcast
	var eps []Episode
	err := c.Do(ctx, server, func(ctx context.Context, s *Session) error {
		pod, eps = Podcast{}, nil
		var found struct {
			Podcasts []Podcast `json:"podcasts"`
		}
		if err := s.Call(ctx, "music/search", map[string]any{"search_query": show, "media_types": []string{"podcast"}, "limit": 5}, &found); err != nil {
			return err
		}
		if len(found.Podcasts) == 0 {
			return nil
		}
		pod = found.Podcasts[0]
		args := map[string]any{"item_id": pod.ItemID, "provider_instance_id_or_domain": pod.Provider, "limit": limit}
		if strings.EqualFold(strings.TrimSpace(part), Newest) {
			args["limit"] = 1
		} else {
			args["search"] = part
		}
		return s.Call(ctx, "music/podcasts/podcast_episodes", args, &eps)
	})
	return pod, eps, err
}

// Chapter is one of an audiobook's chapters, in seconds from its start.
type Chapter struct {
	Position int     `json:"position"`
	Name     string  `json:"name"`
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
}

// Item is a Music Assistant URI's provider and id: "library://audiobook/12"
// is library and 12 (decision: part 12, What changes, 5). False when uri
// is no item of kind.
func Item(uri, kind string) (provider, id string, ok bool) {
	provider, rest, found := strings.Cut(uri, "://")
	if !found || provider == "" {
		return "", "", false
	}
	id, found = strings.CutPrefix(rest, kind+"/")
	if !found || id == "" {
		return "", "", false
	}
	return provider, id, true
}

// Chapters are the chapters of the audiobook uri (music/audiobooks/get,
// metadata.chapters; row C1), in their order.
func (c *Client) Chapters(ctx context.Context, server, uri string) ([]Chapter, error) {
	provider, id, ok := Item(uri, "audiobook")
	if !ok {
		return nil, retry.Fatal(fmt.Errorf("%q is no audiobook of Music Assistant", uri))
	}
	var book struct {
		Chapters []Chapter `json:"chapters"`
		Metadata struct {
			Chapters []Chapter `json:"chapters"`
		} `json:"metadata"`
	}
	err := c.Do(ctx, server, func(ctx context.Context, s *Session) error {
		return s.Call(ctx, "music/audiobooks/get", map[string]any{"item_id": id, "provider_instance_id_or_domain": provider}, &book)
	})
	if err != nil {
		return nil, err
	}
	if len(book.Metadata.Chapters) > 0 {
		return book.Metadata.Chapters, nil
	}
	return book.Chapters, nil
}
