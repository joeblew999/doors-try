package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/doors-dev/doors"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// Doors and Neui test themselves, so this repo tests only what it adds on top of them: the counter's markers for the
// AI (segments/root/counter.gox) and the Claude Code provider (neui-claudecode). Written as doors-skill's testing guide
// says (https://github.com/doors-dev/doors-skill, references/23-testing.md): a real app, a real browser, the user's
// actions, and a wait for what the page shows.

// TestAgent asks Claude, in Neui's chat, to set the counter to 10, and waits for the page to show 10. It runs when
// main.go's provider() finds Claude (an ANTHROPIC_API_KEY, or Claude Code signed in on this machine), and is skipped
// otherwise, as in CI.
func TestAgent(t *testing.T) {
	ai, err := provider()
	if err != nil {
		t.Fatal(err)
	}
	if ai == nil {
		t.Skip("no Claude: no ANTHROPIC_API_KEY and no Claude Code (claude)")
	}
	page := open(t, ai)
	page.Timeout(30 * time.Second).MustElement("#count").MustWait(`() => this.textContent.includes("Click!")`)

	page.MustElement(".nechat-launcher").MustClick()
	page.MustElement(`textarea[aria-label="Message"]`).MustInput("Set the counter to 10.")
	page.MustElement(`button[aria-label="Send"]:not([disabled])`).MustClick()

	// Each chat turn is one model call (about 4 s through Claude Code), and the AI may take a few.
	page.Timeout(3 * time.Minute).MustElement("#count").MustWait(`() => this.textContent.trim() === "10"`)
}

// open serves the site with a random Doors server ID, so tests never share cookies, and opens its home page in the
// Chromium Rod downloads on first use (about 300 MB, in ~/.cache/rod). Both close when the test ends.
func open(t *testing.T, ai []doors.With) *rod.Page {
	t.Helper()
	site := httptest.NewServer(newApp(append(ai, doors.WithID(doors.IDRand()))))
	t.Cleanup(site.Close)

	l := launcher.New()
	if os.Getenv("CI") != "" {
		l = l.NoSandbox(true) // Linux CI has no sandbox for Chromium
	}
	browser := rod.New().ControlURL(l.MustLaunch()).MustConnect()
	t.Cleanup(browser.MustClose)

	page := browser.MustPage("")
	var failed string
	wait := page.Timeout(30*time.Second).EachEvent(
		func(e *proto.NetworkResponseReceived) bool {
			if e.Response.URL == site.URL+"/" && e.Response.Status >= 400 {
				failed = fmt.Sprintf("http %d: %s", e.Response.Status, e.Response.URL)
				return true
			}
			return false
		},
		// Only the page itself: Doors' own script cancels some of its fetches on every load (net::ERR_ABORTED).
		func(e *proto.NetworkLoadingFailed) bool {
			if e.Type != proto.NetworkResourceTypeDocument {
				return false
			}
			failed = "page failed: " + e.ErrorText
			return true
		},
		func(*proto.PageLoadEventFired) bool { return true },
	)
	page.MustNavigate(site.URL + "/")
	wait()
	if failed != "" {
		t.Fatal(failed)
	}
	return page
}
