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
)

func main() {
	addr := ":" + cmp.Or(os.Getenv("PORT"), "8080")
	log.Printf("doors-try on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, newApp()); err != nil {
		log.Fatal(err)
	}
}

// newApp is the whole site as one http.Handler: main serves it, and the tests serve the same one.
func newApp() http.Handler {
	// The factory runs once per new page instance (first load, reload, new tab,
	// external link — not for dynamic in-app navigation which updates the
	// existing instance's URL in place) and returns the root component.
	app := doors.NewApp(func(ctx context.Context, r doors.Request) gox.Comp {
		return App{}
	})

	// Embedded static files in assets/static/ are served under the /static URL prefix.
	app.Use(
		doors.UseFS("/static", assets.Static(), doors.CacheControlStatic),
	)
	return app
}
