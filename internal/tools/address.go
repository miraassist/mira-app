package tools

import (
	"context"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/miraassist/mira-app/internal/homenet"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/prompt"
)

// The addresses a call has loaded (docs/spec/third-party-mark.md, Addresses):
// a prepared page can ask for one that carries what Mira knows, or for one
// that switches a device in the home network.

// Address is an address of a call as the hooks see it.
type Address struct {
	URL, Host string
	// Known: the user said it, a tool brought it from outside, or it is on
	// a server of an opened skill. Trusted: the user's, a skill's or Home
	// Assistant's. HomeNetwork: a device would load it from the home
	// network; only looked at when it is not trusted.
	Known, Trusted, HomeNetwork bool
}

// Loads says which argument of a tool holds an address that is loaded, and
// whether a device in the house loads it (a satellite, a speaker) rather than
// Mira.
type Loads struct {
	Arg    string
	Device bool
}

var (
	// inText finds addresses in a text; what can stand in no address, or
	// ends one in a sentence, ends it.
	inText = regexp.MustCompile("(?i)https?://[^\\s\"'<>\\\\^`{|}„“”»«…]+")
	// loaded begins what a player loads from a server; a URI such as
	// "library://" is no address.
	loaded = regexp.MustCompile(`(?i)(https?|rtsps?|rtmps?|rtp|udp|mmsh?|ftps?|smb|icy)://`)
	// domain is a server the user names without "https://".
	domain = regexp.MustCompile(`(?i)\b(?:[\p{L}\d](?:[\p{L}\d-]*[\p{L}\d])?\.)+\p{L}{2,}\b`)
	// JSON and HTML write some characters of an address differently.
	unescape = strings.NewReplacer(`\/`, `/`, `\u0026`, `&`, `\u003d`, `=`, `\u003D`, `=`, `&amp;`, `&`)
)

// canonical is an address as it is compared: without the scheme's s, the
// fragment, the default port and a slash at the end. ok is false for one that
// does not parse.
func canonical(address string) (key, host string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return "", "", false
	}
	scheme := strings.ToLower(u.Scheme)
	host = strings.ToLower(u.Host)
	switch {
	case scheme == "https":
		scheme, host = "http", strings.TrimSuffix(host, ":443")
	case scheme == "http":
		host = strings.TrimSuffix(host, ":80")
	}
	u.Scheme, u.Host, u.Fragment, u.RawFragment = scheme, host, "", ""
	return strings.TrimSuffix(u.String(), "/"), host, true
}

// AddressesIn are the addresses of a text, as they are compared.
func AddressesIn(text string) []string {
	if !strings.Contains(text, "//") && !strings.Contains(text, `\/`) {
		return nil
	}
	var out []string
	for _, a := range inText.FindAllString(unescape.Replace(text), -1) {
		// A sentence's end is no part of it; a bracket is one only when it
		// was opened in it.
		for a != "" {
			last := a[len(a)-1]
			if strings.IndexByte(".,;:!?*", last) >= 0 ||
				last == ')' && strings.Count(a, "(") < strings.Count(a, ")") ||
				last == ']' && strings.Count(a, "[") < strings.Count(a, "]") {
				a = a[:len(a)-1]
				continue
			}
			break
		}
		if key, _, ok := canonical(a); ok && !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	return out
}

// HostsIn are the servers a text names with http:// or https://.
func HostsIn(text string) []string {
	var out []string
	for _, a := range inText.FindAllString(unescape.Replace(text), -1) {
		if _, host, ok := canonical(a); ok && !slices.Contains(out, host) {
			out = append(out, host)
		}
	}
	return out
}

// addresses are what a turn or a run knows of addresses.
type addresses struct {
	mu sync.Mutex
	// said are the user's, seen those a tool brought from outside, wrote
	// those the model wrote without their being known.
	said, seen, wrote map[string]bool
}

func put(m *map[string]bool, keys []string) {
	if *m == nil {
		*m = map[string]bool{}
	}
	for _, k := range keys {
		(*m)[k] = true
	}
}

// UserSaid notes the addresses of what the user said; a bare domain is its
// home page.
func (t *TurnState) UserSaid(text string) {
	if t == nil || text == "" {
		return
	}
	keys := AddressesIn(text)
	for _, d := range domain.FindAllString(text, -1) {
		if key, _, ok := canonical("https://" + d); ok {
			keys = append(keys, key)
			if www, _, ok := canonical("https://www." + d); ok {
				keys = append(keys, www)
			}
		}
	}
	t.addr.mu.Lock()
	defer t.addr.mu.Unlock()
	put(&t.addr.said, keys)
}

// Know notes addresses that were found known elsewhere: a thread's, those of a
// helper's answer.
func (t *TurnState) Know(keys []string) {
	if t == nil || len(keys) == 0 {
		return
	}
	t.addr.mu.Lock()
	defer t.addr.mu.Unlock()
	put(&t.addr.seen, keys)
}

// ModelWrote notes the addresses of what the model wrote that are not known:
// a list that gives them back later does not make them known.
func (t *TurnState) ModelWrote(text string) {
	keys := AddressesIn(text)
	if t == nil || len(keys) == 0 {
		return
	}
	t.addr.mu.Lock()
	defer t.addr.mu.Unlock()
	for _, k := range keys {
		if !t.addr.said[k] && !t.addr.seen[k] {
			put(&t.addr.wrote, []string{k})
		}
	}
}

// ToolReturned notes the addresses of a tool's result. Only a tool that reads
// from outside brings any; never one its own call carried, and only web
// content brings one the model wrote before.
func (t *TurnState) ToolReturned(spec Spec, args, result string) {
	if t == nil || spec.ByModel || spec.Internal && !spec.WebContent && !spec.ThirdParty {
		return
	}
	keys := AddressesIn(result)
	if len(keys) == 0 {
		return
	}
	own := AddressesIn(args)
	t.addr.mu.Lock()
	defer t.addr.mu.Unlock()
	for _, k := range keys {
		if slices.Contains(own, k) || !spec.WebContent && t.addr.wrote[k] {
			continue
		}
		put(&t.addr.seen, []string{k})
	}
}

// KnownIn are the known addresses of a text, sorted.
func (t *TurnState) KnownIn(text string) []string {
	if t == nil {
		return nil
	}
	var out []string
	keys := AddressesIn(text)
	t.addr.mu.Lock()
	defer t.addr.mu.Unlock()
	for _, k := range keys {
		if t.addr.said[k] || t.addr.seen[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func (t *TurnState) knows(key string) (known, said bool) {
	t.addr.mu.Lock()
	defer t.addr.mu.Unlock()
	return t.addr.said[key] || t.addr.seen[key], t.addr.said[key]
}

// Remember notes the addresses of a history the turn runs in, message by
// message, so that it knows what the turns before knew.
func (t *TurnState) Remember(history []llm.Message, lookup func(name string) (Spec, bool)) {
	args := map[string]string{}
	for _, m := range history {
		switch m.Role {
		case llm.RoleUser:
			t.UserSaid(prompt.UserWords(m.Content))
		case llm.RoleAssistant:
			t.ModelWrote(m.Content)
			for _, c := range m.ToolCalls {
				t.ModelWrote(c.Function.Arguments)
				args[c.ID] = c.Function.Arguments
			}
		case llm.RoleTool:
			if spec, ok := lookup(m.Name); ok {
				t.ToolReturned(spec, args[m.ToolCallID], m.Content)
			}
		}
	}
}

// WithSkillServers names the servers a call may load from without the address
// being known: those of the skills open to the turn, and those the
// descriptions of all skills name.
func WithSkillServers(f func(ctx context.Context, ts *TurnState) []string) GuardOption {
	return func(g *Guard) { g.skillServers = f }
}

// WithHomeAssistant names Home Assistant's own servers.
func WithHomeAssistant(f func(ctx context.Context) []string) GuardOption {
	return func(g *Guard) { g.haServers = f }
}

// WithLookup resolves names, to tell whether one is in the home network;
// without it only the name itself counts.
func WithLookup(f homenet.Lookup) GuardOption { return func(g *Guard) { g.lookup = f } }

// addressHook is the hook that refuses addresses.
const addressHook = "system/address.star"

// playMedia is Home Assistant's tool that plays an address or an item.
const playMedia = "play_media"

// addressesOf are the addresses a call has loaded, with what the turn knows of
// them.
func (g *Guard) addressesOf(ctx context.Context, ts *TurnState, spec Spec, args map[string]any) []Address {
	loads, values := spec.Loads, []string(nil)
	switch {
	case loads.Arg != "":
		values = stringsOf(args[loads.Arg])
	case !spec.Internal && spec.Server == haServer && spec.BareName() == playMedia:
		loads.Device, values = true, stringsOf(args)
	}
	var out []Address
	var servers []string
	asked := false
	for _, v := range values {
		at := loaded.FindStringIndex(v)
		if at == nil {
			continue
		}
		a := Address{URL: strings.TrimSpace(v[at[0]:])}
		key, host, ok := canonical(a.URL)
		a.Host = host
		if ok {
			a.Known, a.Trusted = ts.knows(key)
			if !a.Trusted {
				if !asked {
					servers, asked = g.trustedServers(ctx, ts), true
				}
				if slices.Contains(servers, host) {
					a.Known, a.Trusted = true, true
				}
			}
		}
		if loads.Device && !a.Trusted {
			a.HomeNetwork = !ok || g.inHomeNetwork(ctx, a.URL)
		}
		out = append(out, a)
	}
	return out
}

func (g *Guard) trustedServers(ctx context.Context, ts *TurnState) []string {
	out := slices.Clone(ts.Servers)
	if g.skillServers != nil {
		out = append(out, g.skillServers(ctx, ts)...)
	}
	if g.haServers != nil {
		out = append(out, g.haServers(ctx)...)
	}
	return out
}

func (g *Guard) inHomeNetwork(ctx context.Context, address string) bool {
	u, err := url.Parse(address)
	if err != nil {
		return true
	}
	if g.lookup == nil {
		home, _ := homenet.Name(u.Hostname())
		return home
	}
	home, err := homenet.Host(ctx, g.lookup, u.Hostname())
	if err != nil {
		slog.Warn("a server's name cannot be resolved; it counts as one of the home network", "host", u.Hostname(), "error", err)
	}
	return home
}

// stringsOf are all strings in an argument.
func stringsOf(v any) []string {
	switch x := v.(type) {
	case string:
		// A model may give an object as JSON text.
		return []string{unescape.Replace(x)}
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, stringsOf(e)...)
		}
		return out
	case map[string]any:
		var out []string
		for _, e := range x {
			out = append(out, stringsOf(e)...)
		}
		return out
	}
	return nil
}

// logRefused says which server a refused call wanted; the whole address may
// carry something personal or a token.
func logRefused(spec Spec, c Call, by string) {
	for _, a := range c.Addresses {
		slog.Warn("an address is not loaded", "tool", spec.QualifiedName(), "by", by, "host", a.Host,
			"known", a.Known, "home_network", a.HomeNetwork)
	}
}
