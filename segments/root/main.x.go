// Managed by GoX v0.3.3

//line main.gox:1
// Package root contains the routes and page components for the "/" section.
// It is a "segment" — a self-contained group of related pages under one path model.
package root

import (
	"github.com/doors-dev/doors"
	"github.com/joeblew999/doors-try/path"
)

// Routes returns the route group for the Root path model.
// The app passes it to its top-level doors.Route call, so the segment's
// pages render in the same container as the rest of the app's routes.
//
// RouteModel[path.Root] matches when the URL decodes into path.Root,
// and the routes inside it work on the decoded model:
//   - RootLanding renders the Landing component
//   - RootAbout renders the About component
//
// RouteSource hands each page a writable doors.Source[path.Root];
// updating it encodes the new model back into the URL.
//
// A page renders once when its branch is entered and is replaced only when
// a different branch should show. If the URL decodes into path.Root but no
// route inside matches, the group falls through to the app's next route.
func Routes() doors.SourceRoute[doors.Location] {
	return doors.RouteModel[path.Root](
		doors.RouteMatch(
			func(p path.Root) bool {
				return p.Page == path.RootLanding
			},
			doors.RouteSource(Landing),
		),
		doors.RouteMatch(
			func(p path.Root) bool {
				return p.Page == path.RootAbout
			},
			doors.RouteSource(About),
		),
	)
}
