// Package githubfake is a fake GitHub for the test environment
// (docs/spec/fake-devices.md, The fake GitHub): the reading tools of GitHub's
// own MCP server at /mcp, and GitHub's endpoints for a comment on an issue
// (REST) and on a discussion (GraphQL), from a seed and from folders on disk.
// It records what was posted.
package githubfake

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// DefaultToken is the token the fake accepts unless told another.
const DefaultToken = "fake-github-token"

// maxFile is the largest file search_code reads, as GitHub's code search
// leaves out bigger files.
const maxFile = 1 << 20

//go:embed tools.json
var toolsJSON []byte

// Seed is what the fake knows besides the files.
type Seed struct {
	Issues      []Issue      `json:"issues"`
	Discussions []Discussion `json:"discussions"`
	Releases    []Release    `json:"releases"`
}

// Issue is an issue (or a pull request) with its comments.
type Issue struct {
	Owner     string    `json:"owner"`
	Repo      string    `json:"repo"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Author    string    `json:"author"`
	State     string    `json:"state"` // open (the default) or closed
	Labels    []string  `json:"labels"`
	CreatedAt string    `json:"created_at"`
	Comments  []Comment `json:"comments"`
}

// Comment is a comment on an issue or a discussion.
type Comment struct {
	Author    string `json:"author"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

// Discussion is a discussion with its comments.
type Discussion struct {
	Owner     string    `json:"owner"`
	Repo      string    `json:"repo"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Author    string    `json:"author"`
	Category  string    `json:"category"`
	CreatedAt string    `json:"created_at"`
	Comments  []Comment `json:"comments"`
}

// Release is a release of a repository.
type Release struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	Tag         string `json:"tag"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
}

// Post is a comment the fake received.
type Post struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Kind   string `json:"kind"` // issue or discussion
	Number int    `json:"number"`
	Body   string `json:"body"`
}

// Options configure the fake.
type Options struct {
	// Token is the bearer token it accepts; DefaultToken when empty.
	Token string
	// Repos are the folders of the repositories' files, by "owner/name".
	Repos  map[string]string
	Logger *slog.Logger
}

// Fake is the fake GitHub; it is an http.Handler.
type Fake struct {
	opts Options
	mux  *http.ServeMux

	mu    sync.Mutex
	seed  Seed
	posts []Post
}

// New makes the fake.
func New(opts Options) *Fake {
	if opts.Token == "" {
		opts.Token = DefaultToken
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	f := &Fake{opts: opts, mux: http.NewServeMux()}
	srv := sdk.NewServer(&sdk.Implementation{Name: "github-mcp-server", Version: "fake"}, nil)
	var tools []*sdk.Tool
	if err := json.Unmarshal(toolsJSON, &tools); err != nil {
		panic("tools.json: " + err.Error())
	}
	handlers := map[string]func(map[string]any) (any, error){
		"issue_read":              f.issueRead,
		"search_issues":           f.searchIssues,
		"get_discussion":          f.getDiscussion,
		"get_discussion_comments": f.getDiscussionComments,
		"get_latest_release":      f.getLatestRelease,
		"search_code":             f.searchCode,
	}
	for _, t := range tools {
		name := t.Name
		if name == "get_file_contents" {
			srv.AddTool(t, f.getFileContents)
			continue
		}
		h := handlers[name]
		if h == nil {
			panic("tools.json names a tool without a handler: " + name)
		}
		srv.AddTool(t, func(_ context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			args := map[string]any{}
			if len(req.Params.Arguments) > 0 {
				_ = json.Unmarshal(req.Params.Arguments, &args)
			}
			out, err := h(args)
			if err != nil {
				f.opts.Logger.Info("tool error", "tool", name, "error", err)
				return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: err.Error()}}, IsError: true}, nil
			}
			raw, _ := json.Marshal(out)
			return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(raw)}}}, nil
		})
	}
	mcpHandler := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return srv },
		&sdk.StreamableHTTPOptions{Stateless: true})
	f.mux.Handle("/mcp", f.auth(mcpHandler))
	f.mux.Handle("/mcp/", f.auth(mcpHandler))
	f.mux.Handle("POST /repos/{owner}/{repo}/issues/{number}/comments", f.auth(http.HandlerFunc(f.issueComment)))
	f.mux.Handle("POST /graphql", f.auth(http.HandlerFunc(f.graphql)))
	f.mux.HandleFunc("POST /fake/seed", f.seedHandler)
	f.mux.HandleFunc("POST /fake/reset", func(w http.ResponseWriter, _ *http.Request) { f.Reset(); w.WriteHeader(http.StatusNoContent) })
	f.mux.HandleFunc("GET /fake/posted", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, f.Posted()) })
	return f
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) { f.mux.ServeHTTP(w, r) }

// Seed replaces what the fake knows; the posts stay.
func (f *Fake) Seed(s Seed) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seed = s
}

// Reset forgets the seed and the posts.
func (f *Fake) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seed = Seed{}
	f.posts = nil
}

// Posted are the comments received, in order.
func (f *Fake) Posted() []Post {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Post{}, f.posts...)
}

func (f *Fake) auth(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+f.opts.Token {
			f.opts.Logger.Info("refused: no or a wrong token", "path", r.URL.Path)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Bad credentials"})
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (f *Fake) seedHandler(w http.ResponseWriter, r *http.Request) {
	var s Seed
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(&s); err != nil {
		http.Error(w, "the seed is no JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	f.Seed(s)
	w.WriteHeader(http.StatusNoContent)
}

// --- the reading tools ---

func str(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return v
}

func num(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(v)
		return n
	}
	return 0
}

func (f *Fake) issue(owner, repo string, n int) (Issue, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, i := range f.seed.Issues {
		if i.Owner == owner && i.Repo == repo && i.Number == n {
			return i, true
		}
	}
	return Issue{}, false
}

func (f *Fake) discussion(owner, repo string, n int) (Discussion, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.seed.Discussions {
		if d.Owner == owner && d.Repo == repo && d.Number == n {
			return d, true
		}
	}
	return Discussion{}, false
}

func issueURL(i Issue) string {
	return fmt.Sprintf("https://github.com/%s/%s/issues/%d", i.Owner, i.Repo, i.Number)
}

func issueJSON(i Issue) map[string]any {
	state := i.State
	if state == "" {
		state = "open"
	}
	labels := []map[string]any{}
	for _, l := range i.Labels {
		labels = append(labels, map[string]any{"name": l})
	}
	return map[string]any{"number": i.Number, "title": i.Title, "body": i.Body, "state": state,
		"user": map[string]any{"login": i.Author}, "labels": labels, "comments": len(i.Comments),
		"created_at": i.CreatedAt, "html_url": issueURL(i), "author_association": "NONE"}
}

func (f *Fake) issueRead(args map[string]any) (any, error) {
	owner, repo, n := str(args, "owner"), str(args, "repo"), num(args, "issue_number")
	i, ok := f.issue(owner, repo, n)
	if !ok {
		return nil, fmt.Errorf("failed to get issue: GET https://api.github.com/repos/%s/%s/issues/%d: 404 Not Found []", owner, repo, n)
	}
	switch m := str(args, "method"); m {
	case "get":
		return issueJSON(i), nil
	case "get_comments":
		out := []map[string]any{}
		for k, c := range i.Comments {
			out = append(out, map[string]any{"id": i.Number*1000 + k + 1, "body": c.Body,
				"html_url": fmt.Sprintf("%s#issuecomment-%d", issueURL(i), i.Number*1000+k+1),
				"user":     map[string]any{"login": c.Author}, "author_association": "NONE",
				"created_at": c.CreatedAt})
		}
		return out, nil
	default:
		return nil, fmt.Errorf("the fake GitHub has no method %q of issue_read", m)
	}
}

// query splits a search query into its words and its qualifiers.
func query(q string) (words []string, quals map[string]string) {
	quals = map[string]string{}
	for _, w := range strings.Fields(q) {
		if k, v, ok := strings.Cut(w, ":"); ok && (k == "repo" || k == "is" || k == "state" || k == "path") {
			quals[k] = v
			continue
		}
		words = append(words, strings.ToLower(strings.Trim(w, `"`)))
	}
	return words, quals
}

func holdsAll(text string, words []string) bool {
	text = strings.ToLower(text)
	for _, w := range words {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

func (f *Fake) searchIssues(args map[string]any) (any, error) {
	words, quals := query(str(args, "query"))
	if o, r := str(args, "owner"), str(args, "repo"); o != "" && r != "" {
		quals["repo"] = o + "/" + r
	}
	f.mu.Lock()
	issues := append([]Issue{}, f.seed.Issues...)
	f.mu.Unlock()
	items := []map[string]any{}
	for _, i := range issues {
		if r := quals["repo"]; r != "" && r != i.Owner+"/"+i.Repo {
			continue
		}
		state := i.State
		if state == "" {
			state = "open"
		}
		if s := quals["state"]; s != "" && s != state {
			continue
		}
		if s := quals["is"]; (s == "open" || s == "closed") && s != state {
			continue
		}
		text := i.Title + "\n" + i.Body
		for _, c := range i.Comments {
			text += "\n" + c.Body
		}
		if holdsAll(text, words) {
			items = append(items, issueJSON(i))
		}
	}
	return map[string]any{"total_count": len(items), "incomplete_results": false, "items": items}, nil
}

func (f *Fake) getDiscussion(args map[string]any) (any, error) {
	owner, repo, n := str(args, "owner"), str(args, "repo"), num(args, "discussionNumber")
	d, ok := f.discussion(owner, repo, n)
	if !ok {
		return nil, fmt.Errorf("Could not resolve to a Discussion with the number of %d.", n)
	}
	return map[string]any{"body": d.Body, "category": map[string]any{"name": d.Category}, "closed": false,
		"createdAt": d.CreatedAt, "isAnswered": false, "number": d.Number, "title": d.Title,
		"url": fmt.Sprintf("https://github.com/%s/%s/discussions/%d", d.Owner, d.Repo, d.Number)}, nil
}

func (f *Fake) getDiscussionComments(args map[string]any) (any, error) {
	owner, repo, n := str(args, "owner"), str(args, "repo"), num(args, "discussionNumber")
	d, ok := f.discussion(owner, repo, n)
	if !ok {
		return nil, fmt.Errorf("Could not resolve to a Discussion with the number of %d.", n)
	}
	comments := []map[string]any{}
	for k, c := range d.Comments {
		comments = append(comments, map[string]any{"id": fmt.Sprintf("DC_%s_%d_%d", d.Repo, d.Number, k+1), "body": c.Body})
	}
	return map[string]any{"comments": comments, "totalCount": len(comments),
		"pageInfo": map[string]any{"endCursor": "", "hasNextPage": false, "hasPreviousPage": false, "startCursor": ""}}, nil
}

func (f *Fake) getLatestRelease(args map[string]any) (any, error) {
	owner, repo := str(args, "owner"), str(args, "repo")
	f.mu.Lock()
	var latest *Release
	for k, r := range f.seed.Releases {
		if r.Owner == owner && r.Repo == repo && (latest == nil || r.PublishedAt > latest.PublishedAt) {
			latest = &f.seed.Releases[k]
		}
	}
	f.mu.Unlock()
	if latest == nil {
		return nil, fmt.Errorf("failed to get latest release: GET https://api.github.com/repos/%s/%s/releases/latest: 404 Not Found []", owner, repo)
	}
	return map[string]any{"tag_name": latest.Tag, "name": latest.Name, "body": latest.Body, "draft": false,
		"prerelease": false, "published_at": latest.PublishedAt,
		"html_url": fmt.Sprintf("https://github.com/%s/%s/releases/tag/%s", owner, repo, latest.Tag)}, nil
}

// file resolves a path below a repository's folder; ok is false for a path
// that climbs out or a repository without a folder.
func (f *Fake) file(owner, repo, p string) (string, bool) {
	root, ok := f.opts.Repos[owner+"/"+repo]
	if !ok {
		return "", false
	}
	clean := path.Clean("/" + p)
	if strings.Contains(p, "..") {
		return "", false
	}
	return filepath.Join(root, filepath.FromSlash(clean)), true
}

func (f *Fake) getFileContents(_ context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
	args := map[string]any{}
	if len(req.Params.Arguments) > 0 {
		_ = json.Unmarshal(req.Params.Arguments, &args)
	}
	owner, repo, p := str(args, "owner"), str(args, "repo"), strings.TrimPrefix(str(args, "path"), "/")
	fail := func(msg string) (*sdk.CallToolResult, error) {
		f.opts.Logger.Info("tool error", "tool", "get_file_contents", "error", msg)
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: msg}}, IsError: true}, nil
	}
	full, ok := f.file(owner, repo, p)
	if !ok {
		return fail(fmt.Sprintf("failed to get file contents for %s/%s/%s: 404 Not Found", owner, repo, p))
	}
	st, err := os.Stat(full)
	if err != nil {
		return fail(fmt.Sprintf("failed to get file contents for %s/%s/%s: 404 Not Found", owner, repo, p))
	}
	if st.IsDir() {
		entries, err := os.ReadDir(full)
		if err != nil {
			return fail(err.Error())
		}
		out := []map[string]any{}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			kind := "file"
			if e.IsDir() {
				kind = "dir"
			}
			out = append(out, map[string]any{"name": e.Name(), "path": path.Join(p, e.Name()), "type": kind})
		}
		raw, _ := json.Marshal(out)
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(raw)}}}, nil
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return fail(err.Error())
	}
	return &sdk.CallToolResult{Content: []sdk.Content{
		&sdk.TextContent{Text: "successfully downloaded text file (SHA: fake)"},
		&sdk.EmbeddedResource{Resource: &sdk.ResourceContents{
			URI: fmt.Sprintf("repo://%s/%s/contents/%s", owner, repo, p), MIMEType: "text/plain; charset=utf-8", Text: string(data)}},
	}}, nil
}

func (f *Fake) searchCode(args map[string]any) (any, error) {
	words, quals := query(str(args, "query"))
	if len(words) == 0 {
		return nil, fmt.Errorf("search_code needs at least one word besides the qualifiers")
	}
	repos := make([]string, 0, len(f.opts.Repos))
	for r := range f.opts.Repos {
		if q := quals["repo"]; q == "" || q == r {
			repos = append(repos, r)
		}
	}
	sort.Strings(repos)
	items := []map[string]any{}
	for _, r := range repos {
		root := f.opts.Repos[r]
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".git" || d.Name() == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if pre := quals["path"]; pre != "" && !strings.HasPrefix(rel, strings.TrimPrefix(pre, "/")) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if info.Size() > maxFile {
				return nil
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if !holdsAll(string(data), words) {
				return nil
			}
			items = append(items, map[string]any{"name": path.Base(rel), "path": rel, "sha": "fake", "repository": r,
				"text_matches": []map[string]any{{"fragment": firstLine(string(data), words[0])}}})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("search_code in %s: %w", r, err)
		}
	}
	return map[string]any{"total_count": len(items), "incomplete_results": false, "items": items}, nil
}

func firstLine(text, word string) string {
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 0, 64*1024), maxFile)
	for sc.Scan() {
		if strings.Contains(strings.ToLower(sc.Text()), word) {
			return sc.Text()
		}
	}
	return ""
}

// --- the comments ---

func (f *Fake) issueComment(w http.ResponseWriter, r *http.Request) {
	owner, repo := r.PathValue("owner"), r.PathValue("repo")
	n, _ := strconv.Atoi(r.PathValue("number"))
	var in struct {
		Body string `json:"body"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in)
	i, ok := f.issue(owner, repo, n)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}
	if strings.TrimSpace(in.Body) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": "Validation Failed",
			"errors": []map[string]string{{"resource": "IssueComment", "code": "missing_field", "field": "body"}}})
		return
	}
	f.mu.Lock()
	f.posts = append(f.posts, Post{Owner: owner, Repo: repo, Kind: "issue", Number: n, Body: in.Body})
	id := len(f.posts)
	f.mu.Unlock()
	f.opts.Logger.Info("comment posted", "repo", owner+"/"+repo, "issue", n)
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "body": in.Body,
		"html_url": fmt.Sprintf("%s#issuecomment-%d", issueURL(i), id)})
}

func (f *Fake) graphql(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Problems parsing JSON"})
		return
	}
	switch {
	case strings.Contains(in.Query, "addDiscussionComment"):
		id, _ := in.Variables["id"].(string)
		body, _ := in.Variables["b"].(string)
		var owner, repo string
		var n int
		f.mu.Lock()
		for _, d := range f.seed.Discussions {
			if discussionID(d) == id {
				owner, repo, n = d.Owner, d.Repo, d.Number
			}
		}
		f.mu.Unlock()
		if n == 0 {
			writeJSON(w, http.StatusOK, map[string]any{"data": nil, "errors": []map[string]string{{"type": "NOT_FOUND",
				"message": fmt.Sprintf("Could not resolve to a node with the global id of '%s'", id)}}})
			return
		}
		if strings.TrimSpace(body) == "" {
			writeJSON(w, http.StatusOK, map[string]any{"data": nil, "errors": []map[string]string{{"message": "Body can't be blank"}}})
			return
		}
		f.mu.Lock()
		f.posts = append(f.posts, Post{Owner: owner, Repo: repo, Kind: "discussion", Number: n, Body: body})
		k := len(f.posts)
		f.mu.Unlock()
		f.opts.Logger.Info("comment posted", "repo", owner+"/"+repo, "discussion", n)
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"addDiscussionComment": map[string]any{
			"comment": map[string]any{"url": fmt.Sprintf("https://github.com/%s/%s/discussions/%d#discussioncomment-%d", owner, repo, n, k)}}}})
	case strings.Contains(in.Query, "discussion(number"):
		owner, _ := in.Variables["o"].(string)
		repo, _ := in.Variables["r"].(string)
		n := num(in.Variables, "n")
		var disc any
		if d, ok := f.discussion(owner, repo, n); ok {
			disc = map[string]any{"id": discussionID(d)}
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"discussion": disc}}})
	default:
		writeJSON(w, http.StatusOK, map[string]any{"data": nil, "errors": []map[string]string{{"message": "the fake GitHub answers only a discussion's id and addDiscussionComment"}}})
	}
}

func discussionID(d Discussion) string { return fmt.Sprintf("D_%s_%s_%d", d.Owner, d.Repo, d.Number) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
