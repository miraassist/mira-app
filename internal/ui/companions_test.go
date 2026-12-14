package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/companions"
)

// listedCompanions answers the page's list of companions; it passes nothing on.
type listedCompanions []companions.Companion

func (l listedCompanions) List(context.Context) ([]companions.Companion, error) { return l, nil }
func (listedCompanions) PassPage(w http.ResponseWriter, r *http.Request)        { http.NotFound(w, r) }
func (listedCompanions) PassData(w http.ResponseWriter, r *http.Request)        { http.NotFound(w, r) }
func (listedCompanions) Requests() []companions.OpenRequest                     { return nil }
func (listedCompanions) Allow(context.Context, string, string) error            { return companions.ErrNoRequest }
func (listedCompanions) Decline(context.Context, string, string) error {
	return companions.ErrNoRequest
}

func TestBS24_MirasPageShowsTheSkillsPageAsATabInFaehigkeiten(t *testing.T) {
	h := New(Options{Token: "secret", Companions: listedCompanions{{Name: "pro", Title: "Pro", SkillsPage: "skills/"}, {Name: "plain", Title: "Plain"}}})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	// The page learns of the skills page from the list of companions.
	code, body := asHA(t, srv, "GET", "/v1/ui/companions", "u-admin", true, "")
	if code != 200 || !strings.Contains(body, `{"name":"pro","title":"Pro","skills_page":"skills/"}`) ||
		!strings.Contains(body, `{"name":"plain","title":"Plain"}`) {
		t.Errorf("list %d %s", code, body)
	}
	// It makes a tab "<title> Skills" in the group "abilities" holding an
	// iframe of companion/<name>/<skills_page>, as the first page's tab in
	// "setup" holds companion/<name>/; it draws nothing of the page itself.
	resp, err := http.Get(srv.URL + "/ui")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	page := string(raw)
	for _, want := range []string{
		`abilities = GROUPS.find(g => g.id === "abilities")`,
		`add(setup, "companion-" + c.name, c.title);`,
		`add(abilities, "companion-" + c.name + ":skills", c.title + " Skills");`,
		`companionPages[c.name] = c.skills_page;`,
		`const page = part === "skills" ? companionPages[name] || "" : "";`,
		`src="${esc(url("/ui/companion/" + encodeURIComponent(name) + "/" + page))}"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

func TestBS26_TheTabSkillsIsGroupedByCategory(t *testing.T) {
	srv, _, _ := setup(t)
	get := func(path string) string {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return string(raw)
	}
	script, page := get("/ui/js/app.js"), get("/ui")
	for _, want := range []string{
		// Each state's skills by category: a heading per category, those without one last.
		`${this.byCategory(of("active"))}`, `${this.byCategory(of("problem"))}`, `${this.byCategory(of("available"))}`,
		`const cats = [...new Set(list.map(s => s.category || ""))].sort((a, b) => (a === "") - (b === "") || a.localeCompare(b));`,
		`<h3 class="skill-category">${c ? named(c) : T.cat_more}</h3>`,
		// No headings while no skill names a category.
		`if (!this.data.skills.some(x => x.category)) return`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the tab lacks %s", want)
		}
	}
	// "Weitere" in German, "More" in English, as the page's other texts.
	if !strings.Contains(page, `"cat_more": "Weitere",`) || !strings.Contains(page, `"cat_more": "More",`) {
		t.Error("the page lacks the label of the skills without a category in German or English")
	}
}

// answering records the answers to pairing requests.
type answering struct {
	listedCompanions
	allowed, declined []string
}

func (a *answering) Requests() []companions.OpenRequest {
	return []companions.OpenRequest{{ID: "r1", Name: "pro", Title: "Mira Pro", URL: "http://pro:8792", Code: "4711", Replaces: true}}
}
func (a *answering) Allow(_ context.Context, id, by string) error {
	a.allowed = append(a.allowed, id+"|"+by)
	return nil
}
func (a *answering) Decline(_ context.Context, id, by string) error {
	a.declined = append(a.declined, id+"|"+by)
	return nil
}

func TestBS40_OnlyAnAdminAnswersARequest(t *testing.T) {
	a := &answering{}
	srv := httptest.NewServer(New(Options{Token: "secret", Companions: a}))
	t.Cleanup(srv.Close)
	for _, path := range []string{"/v1/ui/companions/requests/r1/allow", "/v1/ui/companions/requests/r1/decline"} {
		if code, _ := asHA(t, srv, "POST", path, "u-user", false, ""); code != http.StatusForbidden {
			t.Errorf("a non-admin %s: %d", path, code)
		}
		if code, _ := call(t, srv, "POST", path, "", ""); code != http.StatusUnauthorized {
			t.Errorf("without the integration's token %s: %d", path, code)
		}
	}
	if code, _ := asHA(t, srv, "GET", "/v1/ui/companions/requests", "u-user", false, ""); code != http.StatusForbidden {
		t.Errorf("a non-admin lists: %d", code)
	}
	if len(a.allowed)+len(a.declined) != 0 {
		t.Fatalf("answered %v %v", a.allowed, a.declined)
	}
	// An admin: the Home Assistant user goes with the answer, for the log
	if code, body := asHA(t, srv, "POST", "/v1/ui/companions/requests/r1/allow", "u-admin", true, ""); code != http.StatusOK {
		t.Errorf("an admin: %d %s", code, body)
	}
	if len(a.allowed) != 1 || a.allowed[0] != "r1|u-admin" {
		t.Errorf("allowed %v", a.allowed)
	}
}

func TestBS47_ThePageShowsOpenRequestsAndPairedCompanions(t *testing.T) {
	a := &answering{}
	srv := httptest.NewServer(New(Options{Token: "secret", Companions: a}))
	t.Cleanup(srv.Close)
	code, body := asHA(t, srv, "GET", "/v1/ui/companions/requests", "u-admin", true, "")
	if code != http.StatusOK || !strings.Contains(body, `"code":"4711"`) || !strings.Contains(body, `"replaces":true`) || strings.Contains(body, "token") {
		t.Fatalf("list %d %s", code, body)
	}
	resp, err := http.Get(srv.URL + "/ui")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	page := string(raw)
	for _, want := range []string{
		`requests = (await api("GET", "/v1/ui/companions/requests")).requests || [];`,
		`T.pair_short.replace("%s", q.url).replace("%c", q.code)`,
		`onclick="pairingAnswer('${esc(q.id)}', true)">${T.pair_allow}</button>`,
		`onclick="pairingAnswer('${esc(q.id)}', false)">${T.pair_decline}</button>`,
		`const del = comp ? T.comp_disconnect : T.tok_delete;`,
		`T.comp_since.replace("%s", localTime(t.created))`,
		`"pair_allow": "Erlauben"`, `"pair_allow": "Allow"`, `"comp_disconnect": "Trennen"`, `"comp_disconnect": "Disconnect"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}
