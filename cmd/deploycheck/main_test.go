package main

import (
	"slices"
	"testing"
)

// TestStaticFiles checks the scripts and stylesheets are found in a Doors page, each once, and that links to pages
// and to other hosts are left out.
func TestStaticFiles(t *testing.T) {
	page := `<link rel="stylesheet" href="/~/abc/r/Nji3.main.css" name="main.css">
		<script src="/~/abc/r/Bv9X.doors.js"></script><script src="/~/abc/r/Bv9X.doors.js"></script>
		<a href="/about">About</a><script src="https://cdn.example.com/x.js"></script><link rel="icon" href="/static/ico.png">`
	want := []string{"/~/abc/r/Nji3.main.css", "/~/abc/r/Bv9X.doors.js"}
	if got := staticFiles(page); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
