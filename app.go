package main

import (
	"log"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
	"github.com/joeblew999/doors-try/assets"
	"github.com/joeblew999/doors-try/components"
	"github.com/joeblew999/doors-try/h"
	"github.com/joeblew999/doors-try/segments/root"
	"neui.dev"
	"neui.dev/nekit"
)

// App is the page shell every page is drawn in: head, menu, the page the address asks for, footer, and Neui's chat.
// Written in plain Go (package h), not GoX.
type App struct {
	AI bool // an AI is set (main.go's provider), so the chat is on
}

func (a App) Main() gox.Elem {
	return gox.Elem(func(cur gox.Cursor) error {
		// Turns the AI on for this visitor's session. Fine for a try-out; a real app does it after sign-in.
		if a.AI {
			if err := neui.Enable(cur.Context()); err != nil {
				log.Printf("neui: %v", err)
			}
		}
		return cur.Many(
			h.Raw("<!doctype html>"),
			h.El("html", h.A("lang", "en"),
				h.El("head",
					h.Void("meta", h.A("charset", "utf-8")),
					h.Void("meta", h.A("name", "viewport"), h.A("content", "width=device-width, initial-scale=1")),
					h.Void("link", h.A("rel", "icon"), h.A("type", "image/png"), h.A("href", "/static/ico.png")),
					// Doors serves assets.Style at an address with its hash in it, so browsers can keep it.
					h.Void("link", h.A("rel", "stylesheet"), h.A("href", assets.Style), h.A("name", "main.css")),
				),
				h.El("body",
					components.TopNav(),
					// The pages, tried in order; NotFound is last and takes any address no page matches.
					doors.Route(root.Routes(), doors.RouteBind(components.NotFound)),
					components.Footer(),
					// The chat: a button in the corner that opens it. It shows only while Neui is on.
					nekit.Chat{},
				),
			),
		)
	})
}
