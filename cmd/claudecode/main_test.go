package main

import (
	"slices"
	"testing"
)

// TestSettings checks a settings file: {chat} becomes the address, comments and blank lines are skipped, and a
// setting that is already set is left alone.
func TestSettings(t *testing.T) {
	text := "# the coach\nAI_BASE_URL={chat}\n\n AI_API_KEY = local \nAI_MODEL=mine\n"
	isSet := func(name string) (string, bool) { return "", name == "AI_MODEL" }
	got, err := settings(text, "http://127.0.0.1:9/v1", isSet)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"AI_BASE_URL=http://127.0.0.1:9/v1", "AI_API_KEY=local"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := settings("no equals sign", "x", isSet); err == nil {
		t.Fatal("a line that isn't NAME=value should fail")
	}
}
