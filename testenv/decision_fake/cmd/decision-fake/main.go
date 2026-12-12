// Command decision-fake runs the fake decision model (testenv/decision_fake)
// for the test environment: the container decision-fake in
// testenv/compose.yaml.
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	decisionfake "github.com/miraassist/mira-app/testenv/decision_fake"
)

func main() {
	listen := flag.String("listen", ":8080", "address to listen on")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	log.Info("decision fake listening", "listen", *listen, "model", decisionfake.Model)
	// real time: a bound of reading a request's header; no test waits for it
	srv := &http.Server{Addr: *listen, Handler: decisionfake.New(), ReadHeaderTimeout: 10 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		log.Error("decision fake stopped", "error", err)
		os.Exit(1)
	}
}
