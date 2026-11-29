// Managed by GoX v0.3.3

//line about.gox:1
// Package root contains the routes and page components for the "/" section.
package root

import (
	"github.com/doors-dev/doors"
	"github.com/joeblew999/doors-try/path"
	"github.com/doors-dev/gox"
)

// About renders the about page (matched on "/about").
// Receives the writable path source so it could update the URL if needed.
//line about.gox:12
func About(p doors.Source[path.Root]) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Text("About"); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("h1"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Text("About"); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line about.gox:15
}
