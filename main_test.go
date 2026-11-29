package main

import (
	"net/http/httptest"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

// TestCounter opens the home page in Google Chrome, clicks Add twice, and waits for the page to show 2.
// The click goes to the Go server and the new count comes back from it, so this tests Doors end to end.
func TestCounter(t *testing.T) {
	site := httptest.NewServer(newApp())
	defer site.Close()

	chrome, found := launcher.LookPath()
	if !found {
		t.Fatal("Google Chrome not found: install it from https://www.google.com/chrome/")
	}
	browser := rod.New().ControlURL(launcher.New().Bin(chrome).MustLaunch()).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(site.URL).MustWaitLoad()
	page.MustElementR("h1", "Landing")

	add := page.MustElementR("button", "Add")
	add.MustClick()
	page.MustElementR("body", "Add 1")
	add.MustClick()
	page.MustElementR("body", "Add 2")
}
