package main

import (
	"net/http/httptest"
	"testing"

	"github.com/doors-dev/doors"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"neui.dev"
	"neui.dev/api"
	"neui.dev/provider/generic"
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

// TestChat runs the site with an AI set, and checks Neui's chat button is on the page and opens the chat. No message
// is sent, so the AI is never asked anything and its address needn't answer.
func TestChat(t *testing.T) {
	ai, err := generic.New(generic.Conf{Model: api.Model{Name: "unused"}, BaseURL: "http://127.0.0.1:9/v1"})
	if err != nil {
		t.Fatal(err)
	}
	page := open(t, []doors.With{neui.WithProvider(ai), neui.WithTier(neui.TierAssistant)})

	page.MustElement(".nechat-launcher").MustClick()
	page.MustElementR("body", "How can I help?")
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
