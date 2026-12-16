package githubfake

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// bearer adds a token to each request.
type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if b.token != "" {
		r.Header.Set("Authorization", "Bearer "+b.token)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func seed() Seed {
	return Seed{
		Issues: []Issue{{Owner: "acme", Repo: "app", Number: 17, Title: "Voice training for person",
			Body: "The button to train a voice is missing.", Author: "someone", CreatedAt: "2026-12-14T18:17:41Z",
			Labels:   []string{"bug"},
			Comments: []Comment{{Author: "maintainer", Body: "Is speaker recognition set up?", CreatedAt: "2026-12-14T18:31:00Z"}}},
			{Owner: "acme", Repo: "app", Number: 18, Title: "Closed one", Body: "voice", State: "closed"}},
		Discussions: []Discussion{{Owner: "acme", Repo: "integration", Number: 12, Title: "Local model", Body: "The cache is cold.",
			Author: "thomas", Category: "General", CreatedAt: "2026-12-01T10:00:00Z",
			Comments: []Comment{{Author: "maintainer", Body: "Fixed in 0.47."}}}},
		Releases: []Release{{Owner: "acme", Repo: "app", Tag: "v0.50.0", Name: "0.50.0", PublishedAt: "2026-12-10T00:00:00Z"},
			{Owner: "acme", Repo: "app", Tag: "v0.51.1", Name: "0.51.1: Adding works again", Body: "## Fixes", PublishedAt: "2026-12-15T00:00:00Z"}},
	}
}

// start runs the fake with a repository folder and connects a client with
// the token.
func start(t *testing.T) (*Fake, *httptest.Server, *sdk.ClientSession) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs", "guide"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "guide", "de.md"), []byte("# Anleitung\n\n## Stimmen\nEine Stimme lernt Mira unter Personen.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Mira, a voice assistant.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := New(Options{Repos: map[string]string{"acme/app": dir}})
	f.Seed(seed())
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "0"}, nil)
	cs, err := c.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: srv.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearer{DefaultToken}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return f, srv, cs
}

// call calls a tool and returns its first text and whether it is an error.
func call(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) (string, bool, *sdk.CallToolResult) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	text := ""
	if tc, ok := res.Content[0].(*sdk.TextContent); ok {
		text = tc.Text
	}
	return text, res.IsError, res
}

func decode(t *testing.T, text string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), v); err != nil {
		t.Fatalf("not JSON: %v: %s", err, text)
	}
}

// FG-45 The fake GitHub answers the reading tools from its seed
func TestFG45_TheFakeGitHubAnswersTheReadingToolsFromItsSeed(t *testing.T) {
	// Given the fake GitHub seeded with an issue with a comment, a discussion with a comment and a release
	_, _, cs := start(t)
	// When a client calls issue_read (get, get_comments), get_discussion, get_discussion_comments and get_latest_release
	text, isErr, _ := call(t, cs, "issue_read", map[string]any{"method": "get", "owner": "acme", "repo": "app", "issue_number": 17})
	var issue struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		State  string `json:"state"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
		Comments int    `json:"comments"`
		HTMLURL  string `json:"html_url"`
	}
	decode(t, text, &issue)
	// Then each answers in GitHub's field names from the seed
	if isErr || issue.Number != 17 || issue.Title != "Voice training for person" || issue.State != "open" ||
		issue.User.Login != "someone" || issue.Comments != 1 || issue.HTMLURL != "https://github.com/acme/app/issues/17" {
		t.Errorf("issue %+v", issue)
	}
	text, _, _ = call(t, cs, "issue_read", map[string]any{"method": "get_comments", "owner": "acme", "repo": "app", "issue_number": 17})
	var comments []struct {
		Body string `json:"body"`
		User struct {
			Login string `json:"login"`
		} `json:"user"`
	}
	decode(t, text, &comments)
	if len(comments) != 1 || comments[0].Body != "Is speaker recognition set up?" || comments[0].User.Login != "maintainer" {
		t.Errorf("comments %+v", comments)
	}
	text, _, _ = call(t, cs, "get_discussion", map[string]any{"owner": "acme", "repo": "integration", "discussionNumber": 12})
	var d struct {
		Title    string `json:"title"`
		Body     string `json:"body"`
		Category struct {
			Name string `json:"name"`
		} `json:"category"`
		URL string `json:"url"`
	}
	decode(t, text, &d)
	if d.Title != "Local model" || d.Category.Name != "General" || d.URL != "https://github.com/acme/integration/discussions/12" {
		t.Errorf("discussion %+v", d)
	}
	text, _, _ = call(t, cs, "get_discussion_comments", map[string]any{"owner": "acme", "repo": "integration", "discussionNumber": 12})
	var dc struct {
		Comments []struct {
			Body string `json:"body"`
		} `json:"comments"`
		TotalCount int `json:"totalCount"`
	}
	decode(t, text, &dc)
	if dc.TotalCount != 1 || dc.Comments[0].Body != "Fixed in 0.47." {
		t.Errorf("discussion comments %+v", dc)
	}
	text, _, _ = call(t, cs, "get_latest_release", map[string]any{"owner": "acme", "repo": "app"})
	var rel struct {
		TagName string `json:"tag_name"`
		Name    string `json:"name"`
	}
	decode(t, text, &rel)
	if rel.TagName != "v0.51.1" || rel.Name != "0.51.1: Adding works again" {
		t.Errorf("release %+v", rel)
	}
	// And an issue or discussion it does not have is the tool's error in GitHub's words
	if text, isErr, _ := call(t, cs, "get_discussion", map[string]any{"owner": "acme", "repo": "integration", "discussionNumber": 9}); !isErr ||
		text != "Could not resolve to a Discussion with the number of 9." {
		t.Errorf("unknown discussion: %v %q", isErr, text)
	}
	if text, isErr, _ := call(t, cs, "issue_read", map[string]any{"method": "get", "owner": "acme", "repo": "app", "issue_number": 99}); !isErr ||
		!strings.Contains(text, "404 Not Found") {
		t.Errorf("unknown issue: %v %q", isErr, text)
	}
	if _, isErr, _ := call(t, cs, "get_latest_release", map[string]any{"owner": "acme", "repo": "integration"}); !isErr {
		t.Error("a repository without a release answers one")
	}
	if text, isErr, _ := call(t, cs, "issue_read", map[string]any{"method": "get_labels", "owner": "acme", "repo": "app", "issue_number": 17}); !isErr ||
		!strings.Contains(text, "get_labels") {
		t.Errorf("another method: %v %q", isErr, text)
	}
}

// FG-46 The fake GitHub searches issues and files
func TestFG46_TheFakeGitHubSearchesIssuesAndFiles(t *testing.T) {
	// Given the fake GitHub with a seeded issue and a folder for a repository
	_, _, cs := start(t)
	// When a client calls search_issues and search_code with words and qualifiers, and get_file_contents
	type found struct {
		TotalCount int `json:"total_count"`
		Items      []struct {
			Number      int    `json:"number"`
			Path        string `json:"path"`
			Repository  string `json:"repository"`
			TextMatches []struct {
				Fragment string `json:"fragment"`
			} `json:"text_matches"`
		} `json:"items"`
	}
	var fi found
	text, _, _ := call(t, cs, "search_issues", map[string]any{"query": "speaker VOICE", "owner": "acme", "repo": "app"})
	decode(t, text, &fi)
	// Then it finds what holds every word, filtered by the qualifiers, and a file's text as GitHub's server gives it
	if fi.TotalCount != 1 || fi.Items[0].Number != 17 {
		t.Errorf("search_issues %+v", fi)
	}
	fi = found{}
	text, _, _ = call(t, cs, "search_issues", map[string]any{"query": "voice is:closed repo:acme/app"})
	decode(t, text, &fi)
	if fi.TotalCount != 1 || fi.Items[0].Number != 18 {
		t.Errorf("search_issues closed %+v", fi)
	}
	var fc found
	text, _, _ = call(t, cs, "search_code", map[string]any{"query": "repo:acme/app path:docs/guide stimme personen"})
	decode(t, text, &fc)
	if fc.TotalCount != 1 || fc.Items[0].Path != "docs/guide/de.md" || fc.Items[0].Repository != "acme/app" ||
		fc.Items[0].TextMatches[0].Fragment != "## Stimmen" {
		t.Errorf("search_code %+v", fc)
	}
	fc = found{}
	text, _, _ = call(t, cs, "search_code", map[string]any{"query": "path:docs/guide voice"})
	decode(t, text, &fc)
	if fc.TotalCount != 0 {
		t.Errorf("search_code outside the path %+v", fc)
	}
	text, isErr, res := call(t, cs, "get_file_contents", map[string]any{"owner": "acme", "repo": "app", "path": "docs/guide/de.md"})
	if isErr || !strings.HasPrefix(text, "successfully downloaded text file") || len(res.Content) != 2 {
		t.Fatalf("get_file_contents %v %q %d", isErr, text, len(res.Content))
	}
	r, ok := res.Content[1].(*sdk.EmbeddedResource)
	if !ok || !strings.Contains(r.Resource.Text, "## Stimmen") || r.Resource.URI != "repo://acme/app/contents/docs/guide/de.md" {
		t.Errorf("resource %+v", res.Content[1])
	}
	text, isErr, _ = call(t, cs, "get_file_contents", map[string]any{"owner": "acme", "repo": "app", "path": "docs"})
	if isErr || !strings.Contains(text, `"path":"docs/guide"`) || !strings.Contains(text, `"type":"dir"`) {
		t.Errorf("a folder: %v %q", isErr, text)
	}
	// And a path that climbs out of the folder is refused
	for _, p := range []string{"../etc/passwd", "docs/../../x", "nope.md"} {
		if _, isErr, _ := call(t, cs, "get_file_contents", map[string]any{"owner": "acme", "repo": "app", "path": p}); !isErr {
			t.Errorf("%s was read", p)
		}
	}
}

func post(t *testing.T, url, token, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

// FG-47 The fake GitHub records a comment on an issue and on a discussion
func TestFG47_TheFakeGitHubRecordsACommentOnAnIssueAndOnADiscussion(t *testing.T) {
	// Given the fake GitHub with a seeded issue and discussion
	f, srv, _ := start(t)
	// When a comment is posted to the issue and, through GraphQL, to the discussion
	status, out := post(t, srv.URL+"/repos/acme/app/issues/17/comments", DefaultToken, `{"body":"Please set up speaker recognition."}`)
	if status != http.StatusCreated || !strings.HasPrefix(out["html_url"].(string), "https://github.com/acme/app/issues/17#issuecomment-") {
		t.Fatalf("issue comment %d %v", status, out)
	}
	status, out = post(t, srv.URL+"/graphql", DefaultToken,
		`{"query":"query($o:String!,$r:String!,$n:Int!){repository(owner:$o,name:$r){discussion(number:$n){id}}}","variables":{"o":"acme","r":"integration","n":12}}`)
	if status != http.StatusOK {
		t.Fatalf("discussion id %d %v", status, out)
	}
	id := out["data"].(map[string]any)["repository"].(map[string]any)["discussion"].(map[string]any)["id"].(string)
	status, out = post(t, srv.URL+"/graphql", DefaultToken,
		`{"query":"mutation($id:ID!,$b:String!){addDiscussionComment(input:{discussionId:$id,body:$b}){comment{url}}}","variables":{"id":"`+id+`","b":"Thanks!"}}`)
	url := out["data"].(map[string]any)["addDiscussionComment"].(map[string]any)["comment"].(map[string]any)["url"].(string)
	if status != http.StatusOK || !strings.HasPrefix(url, "https://github.com/acme/integration/discussions/12#discussioncomment-") {
		t.Fatalf("discussion comment %d %v", status, out)
	}
	// Then both are in what was posted, in order, with their bodies
	want := []Post{{Owner: "acme", Repo: "app", Kind: "issue", Number: 17, Body: "Please set up speaker recognition."},
		{Owner: "acme", Repo: "integration", Kind: "discussion", Number: 12, Body: "Thanks!"}}
	if got := f.Posted(); !reflect.DeepEqual(got, want) {
		t.Errorf("posted %+v", got)
	}
	// And an empty body gets 422 and an unknown issue 404, and nothing of them is recorded
	if status, _ := post(t, srv.URL+"/repos/acme/app/issues/17/comments", DefaultToken, `{"body":" "}`); status != http.StatusUnprocessableEntity {
		t.Errorf("empty body: %d", status)
	}
	if status, _ := post(t, srv.URL+"/repos/acme/app/issues/99/comments", DefaultToken, `{"body":"x"}`); status != http.StatusNotFound {
		t.Errorf("unknown issue: %d", status)
	}
	_, out = post(t, srv.URL+"/graphql", DefaultToken,
		`{"query":"query($o:String!,$r:String!,$n:Int!){repository(owner:$o,name:$r){discussion(number:$n){id}}}","variables":{"o":"acme","r":"integration","n":9}}`)
	if out["data"].(map[string]any)["repository"].(map[string]any)["discussion"] != nil {
		t.Errorf("unknown discussion: %v", out)
	}
	if got := f.Posted(); len(got) != 2 {
		t.Errorf("posted after the refusals %+v", got)
	}
	// Reset forgets the seed and the posts (the control of the spec)
	f.Reset()
	if len(f.Posted()) != 0 {
		t.Error("posts after reset")
	}
}

// FG-48 The fake GitHub wants its token
func TestFG48_TheFakeGitHubWantsItsToken(t *testing.T) {
	// Given the fake GitHub
	_, srv, _ := start(t)
	// When a request comes without the token or with another
	for _, tok := range []string{"", "wrong"} {
		// Then it gets 401 on MCP, the comment and GraphQL
		for _, p := range []string{"/mcp", "/repos/acme/app/issues/17/comments", "/graphql"} {
			if status, _ := post(t, srv.URL+p, tok, `{}`); status != http.StatusUnauthorized {
				t.Errorf("%s with %q: %d", p, tok, status)
			}
		}
	}
	// And the fake's own paths need none
	if status, _ := post(t, srv.URL+"/fake/seed", "", `{"issues":[]}`); status != http.StatusNoContent {
		t.Errorf("seed: %d", status)
	}
	res, err := http.Get(srv.URL + "/fake/posted")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Errorf("posted: %v %v", res, err)
	}
	res.Body.Close()
}

// FG-49 The fake GitHub offers GitHub's tool schemas
func TestFG49_TheFakeGitHubOffersGitHubsToolSchemas(t *testing.T) {
	// Given the fake GitHub
	_, _, cs := start(t)
	// When a client lists the tools
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Then it gets the seven reading tools with the names, descriptions and input schemas of GitHub's MCP server v2.3.0
	var want []struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		InputSchema json.RawMessage `json:"inputSchema"`
	}
	if err := json.Unmarshal(toolsJSON, &want); err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 7 || len(want) != 7 {
		t.Fatalf("%d tools, %d in tools.json", len(res.Tools), len(want))
	}
	got := map[string]*sdk.Tool{}
	for _, tl := range res.Tools {
		got[tl.Name] = tl
	}
	for _, w := range want {
		g := got[w.Name]
		if g == nil {
			t.Errorf("%s missing", w.Name)
			continue
		}
		var a, b any
		raw, _ := json.Marshal(g.InputSchema)
		_ = json.Unmarshal(raw, &a)
		_ = json.Unmarshal(w.InputSchema, &b)
		if g.Description != w.Description || !reflect.DeepEqual(a, b) {
			t.Errorf("%s differs from GitHub's", w.Name)
		}
		if g.Annotations == nil || !g.Annotations.ReadOnlyHint {
			t.Errorf("%s is not read only", w.Name)
		}
	}
}
