package main

import (
	"net/http/httptest"
	"os"
	"testing"

	"github.com/doors-dev/doors"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"neui.dev"
	"neui.dev/provider/claude"
)

// TestCounter opens the home page in Google Chrome, clicks Add twice, and waits for the page to show 2.
// The click goes to the Go server and the new count comes back from it, so this tests Doors end to end.
func TestCounter(t *testing.T) {
	page := open(t, nil)
	page.MustElementR("h1", "Landing")

	add := page.MustElementR("button", "Add")
	add.MustClick()
	page.MustElementR("body", "Add 1")
	add.MustClick()
	page.MustElementR("body", "Add 2")
}

// TestChat runs the site with Claude set, and checks Neui's chat button is on the page and opens the chat. No message
// is sent, so Claude is never asked anything and the key and address needn't work.
func TestChat(t *testing.T) {
	ai, err := claude.New(claude.Conf{Model: claude.Haiku55}, claude.WithAPIKey("unused"), claude.WithBaseURL("http://127.0.0.1:9"))
	if err != nil {
		t.Fatal(err)
	}
	page := open(t, []doors.With{neui.WithProvider(ai)})

	page.MustElement(".nechat-launcher").MustClick()
	page.MustElementR("body", "How can I help?")
}

// TestAgent asks Claude, in the chat, to set the counter to 10, and waits for the page to show 10. It runs when
// ANTHROPIC_API_KEY is set (mise run test takes it from fnox), and is skipped otherwise, as in CI.
func TestAgent(t *testing.T) {
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		t.Skip("no ANTHROPIC_API_KEY: fnox set ANTHROPIC_API_KEY")
	}
	ai, err := provider()
	if err != nil {
		t.Fatal(err)
	}
	page := open(t, ai)
	page.MustElementR("body", "Click!")

	page.MustElement(".nechat-launcher").MustClick()
	page.MustElement(`textarea[aria-label="Message"]`).MustInput("Set the counter to 10.")
	page.MustElement(`button[aria-label="Send"]:not([disabled])`).MustClick()
	page.MustElementR("body", "Add 10")
}

// open serves the site and opens its home page in Google Chrome. Both close when the test ends.
func open(t *testing.T, ai []doors.With) *rod.Page {
	t.Helper()
	site := httptest.NewServer(newApp(ai))
	t.Cleanup(site.Close)

	chrome, found := launcher.LookPath()
	if !found {
		t.Fatal("Google Chrome not found: install it from https://www.google.com/chrome/")
	}
	browser := rod.New().ControlURL(launcher.New().Bin(chrome).MustLaunch()).MustConnect()
	t.Cleanup(browser.MustClose)
	return browser.MustPage(site.URL).MustWaitLoad()
}
