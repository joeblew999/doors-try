// main is the entry point for the Doors web application.
// It creates the app, attaches middleware, and starts the HTTP server.
package main

import (
	"cmp"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
	"github.com/joeblew999/doors-try/assets"
	"neui.dev"
	"neui.dev/provider/claude"
)

func main() {
	ai, err := provider()
	if err != nil {
		log.Fatal(err)
	}
	addr := ":" + cmp.Or(os.Getenv("PORT"), "8080")
	log.Printf("doors-try on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, newApp(ai)); err != nil {
		log.Fatal(err)
	}
}

// newApp is the whole site as one http.Handler: main serves it, and the tests serve the same one. ai is the model
// the chat talks to; nil runs the site with no chat.
func newApp(ai []doors.With) http.Handler {
	// The factory runs once per new page instance (first load, reload, new tab,
	// external link — not for dynamic in-app navigation which updates the
	// existing instance's URL in place) and returns the root component.
	app := doors.NewApp(func(ctx context.Context, r doors.Request) gox.Comp {
		return App{AI: ai != nil}
	}, ai...)

	// Embedded static files in assets/static/ are served under the /static URL prefix.
	app.Use(
		doors.UseFS("/static", assets.Static(), doors.CacheControlStatic),
	)
	return app
}

// provider is the AI the chat talks to: Claude Haiku 5.5 when ANTHROPIC_API_KEY is set (mise run dev and mise run
// test take it from fnox), and nil with no key, so the site runs with no chat.
func provider() ([]doors.With, error) {
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		log.Print("no ANTHROPIC_API_KEY (fnox set ANTHROPIC_API_KEY), so no chat")
		return nil, nil
	}
	p, err := claude.New(claude.Conf{Model: claude.Haiku55})
	if err != nil {
		return nil, err
	}
	return []doors.With{neui.WithProvider(p)}, nil
}
