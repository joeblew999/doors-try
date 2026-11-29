// Managed by GoX v0.4.0

//line app.gox:1
// App is the page shell every page is drawn in: head, menu, the page the address asks for, footer, and Neui's chat.
// Routing happens inside Main() with doors.Route, not in the page factory.
package main

import (
	"log"

	"github.com/joeblew999/doors-try/assets"
	"github.com/joeblew999/doors-try/components"
	"github.com/joeblew999/doors-try/segments/root"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
	"neui.dev"
	"neui.dev/nekit"
)

type App struct {
	AI bool // an AI is set (main.go's provider), so the chat is on
}

//line app.gox:22
func (a App) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line app.gox:25
		if a.AI {
		if err := neui.Enable(ctx); err != nil {
			log.Printf("neui: %v", err)
		}
	}

		__e = __c.Raw("<!doctype html>"); if __e != nil { return }
		__e = __c.Init("html"); if __e != nil { return }
		{
//line app.gox:32
			__e = __c.Set("lang", "en"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("head"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("meta"); if __e != nil { return }
				{
//line app.gox:34
					__e = __c.Set("charset", "utf-8"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("meta"); if __e != nil { return }
				{
//line app.gox:35
					__e = __c.Set("name", "viewport"); if __e != nil { return }
//line app.gox:35
					__e = __c.Set("content", "width=device-width, initial-scale=1"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("link"); if __e != nil { return }
				{
//line app.gox:38
					__e = __c.Set("rel", "icon"); if __e != nil { return }
//line app.gox:39
					__e = __c.Set("type", "image/png"); if __e != nil { return }
//line app.gox:40
					__e = __c.Set("href", "/static/ico.png"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("link"); if __e != nil { return }
				{
//line app.gox:44
					__e = __c.Set("rel", "stylesheet"); if __e != nil { return }
//line app.gox:45
					__e = __c.Set("href", assets.Style); if __e != nil { return }
//line app.gox:46
					__e = __c.Set("name", "main.css"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("body"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line app.gox:49
				__e = __c.Any(components.TopNav()); if __e != nil { return }
//line app.gox:51
				__e = __c.Any(doors.Route(
				root.Routes(),
				doors.RouteBind(components.NotFound),
			)); if __e != nil { return }
//line app.gox:55
				__e = __c.Any(components.Footer()); if __e != nil { return }
//line app.gox:57
				__e = __c.Any(nekit.Chat{}); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line app.gox:60
}
