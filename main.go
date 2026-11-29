// main is the entry point for the Doors web application.
// It creates the app, attaches middleware, and starts the HTTP server.
package main

import (
	"cmp"
	"context"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
	"github.com/joeblew999/doors-try/assets"
	"neui.dev"
	"neui.dev/api"
	"neui.dev/provider/claude"
	"neui.dev/provider/generic"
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

// provider is the AI the chat talks to, from the environment you run the site in:
//
//	ANTHROPIC_API_KEY=...   Claude Haiku 5.5
//	GENERIC_URL=...         any server with OpenAI's chat API: llama.cpp or Ollama on your machine, or OpenRouter.
//	                        GENERIC_MODEL names the model, GENERIC_KEY is its key if it needs one, GENERIC_CONTEXT its
//	                        window in tokens. It works the page the way you do, one step at a time (Neui's assistant
//	                        tier), as small models do that best.
//
// With neither, it returns nil and the site runs with no chat. The key stays in your shell: nothing is saved.
func provider() ([]doors.With, error) {
	switch {
	case os.Getenv("GENERIC_URL") != "":
		window := 0
		if v := os.Getenv("GENERIC_CONTEXT"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, err
			}
			window = n
		}
		p, err := generic.New(generic.Conf{
			Model:   api.Model{Name: cmp.Or(os.Getenv("GENERIC_MODEL"), "local"), Context: window},
			BaseURL: os.Getenv("GENERIC_URL"),
		}, generic.WithAPIKey(os.Getenv("GENERIC_KEY")))
		if err != nil {
			return nil, err
		}
		return []doors.With{neui.WithProvider(p), neui.WithTier(neui.TierAssistant)}, nil
	case os.Getenv("ANTHROPIC_API_KEY") != "":
		p, err := claude.New(claude.Conf{Model: claude.Haiku55})
		if err != nil {
			return nil, err
		}
		return []doors.With{neui.WithProvider(p)}, nil
	default:
		log.Print("no AI set (ANTHROPIC_API_KEY or GENERIC_URL), so no chat")
		return nil, nil
	}
}
