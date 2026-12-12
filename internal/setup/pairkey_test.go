package setup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/clock"
)

// PM-34 A key that does not read is refused at the pairing
func TestPM34_AKeyThatDoesNotReadIsRefusedAtThePairing(t *testing.T) {
	models := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			w.Write([]byte(`{"data":[{"id":"qwen3"}]}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"tool_calls":[{"id":"1"}]}}]}`))
	}))
	t.Cleanup(models.Close)
	ctx := context.Background()
	st := newStore(t)
	s, _ := Load(ctx, st)
	clk := clock.NewFake(time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC))
	h := &Handler{Store: st, Token: s.Token, ID: "id1", Version: "t", Pairing: true, SetupMode: true,
		Restart: func() {}, Log: slog.Default(), Clock: clk, Config: newFile(t)}
	mux := api.NewMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	post := func(body any) (int, map[string]any) {
		raw, _ := json.Marshal(body)
		resp, err := http.Post(srv.URL+"/v1/pair", "application/json", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	llm := LLM{Kind: KindCustom, BaseURL: models.URL, Model: "qwen3"}
	pinned := func() bool {
		_, err := st.GetKV(ctx, "access.key.integration")
		return err == nil
	}
	// Given a pairing with a public_key that is no Ed25519 key
	// When it comes
	code, out := post(map[string]any{"ha_url": "http://ha", "ha_token": "x", "llm": llm, "public_key": "kein-schluessel"})
	// Then it is 400 naming public_key, and nothing is pinned
	if code != http.StatusBadRequest || pinned() {
		t.Fatalf("%d %v, pinned %v", code, out, pinned())
	}
	if msg, _ := out["error"].(string); !bytes.Contains([]byte(msg), []byte("public_key")) {
		t.Fatalf("error %v", out)
	}
	// A key that reads is pinned with the pairing.
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	code, out = post(map[string]any{"ha_url": "http://ha", "ha_token": "x", "llm": llm,
		"public_key": base64.RawURLEncoding.EncodeToString(pub)})
	if code != http.StatusOK || !pinned() {
		t.Fatalf("%d %v, pinned %v", code, out, pinned())
	}
	_ = access.KeyID(pub)
}
