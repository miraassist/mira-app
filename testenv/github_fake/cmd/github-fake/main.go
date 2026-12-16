// Command github-fake runs the fake GitHub (testenv/github_fake) for the test
// environment: the container github-fake in testenv/compose.yaml.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	githubfake "github.com/miraassist/mira-app/testenv/github_fake"
)

// repoFlags collects -repo owner/name=/path.
type repoFlags map[string]string

func (r repoFlags) String() string { return fmt.Sprint(map[string]string(r)) }

func (r repoFlags) Set(v string) error {
	name, dir, ok := strings.Cut(v, "=")
	if !ok || !strings.Contains(name, "/") || dir == "" {
		return fmt.Errorf("-repo wants owner/name=/path, not %q", v)
	}
	r[name] = dir
	return nil
}

func main() {
	listen := flag.String("listen", ":8080", "address to listen on")
	token := flag.String("token", githubfake.DefaultToken, "the bearer token the fake accepts")
	repos := repoFlags{}
	flag.Var(repos, "repo", "a repository's files: owner/name=/path (repeatable)")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	f := githubfake.New(githubfake.Options{Token: *token, Repos: repos, Logger: log})
	log.Info("github fake listening", "listen", *listen, "repos", repos)
	srv := &http.Server{Addr: *listen, Handler: f, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		log.Error("github fake stopped", "error", err)
		os.Exit(1)
	}
}
