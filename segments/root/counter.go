package root

import (
	"context"
	"errors"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
	"github.com/joeblew999/doors-try/h"
	"neui.dev"
)

// counter is a number on the server that Add puts up by one. The AI sees it as the space "counter": it can press
// Add as you would, read the number, or set it with the set_counter tool. Written in plain Go (package h), not GoX.
type counter struct {
	state doors.Source[int]
}

type setCounterInput struct {
	Count int `json:"count" required:"true" description:"the number to show, 0 or more"`
}

type setCounterOutput struct {
	Count int `json:"count" description:"the number the counter shows now"`
}

func (c counter) Main() gox.Elem {
	return h.Wrap(neui.Space{Name: "counter", Desc: "A counter. Add puts the number up by one."},
		h.El("div",
			neui.Tool[setCounterInput, setCounterOutput]{
				Name: "set_counter",
				Desc: "Set the counter to a number",
				Handler: func(ctx context.Context, in setCounterInput) (setCounterOutput, error) {
					if in.Count < 0 {
						return setCounterOutput{}, errors.New("the count can't be below 0")
					}
					c.state.Update(ctx, in.Count)
					return setCounterOutput{Count: in.Count}, nil
				},
			},
			h.Wrap(neui.Use{Desc: "put the counter up by one"},
				h.El("button", doors.AClick{
					On: func(ctx context.Context, _ doors.RequestPointer) bool {
						c.state.Mutate(ctx, func(i int) int { return i + 1 })
						return false
					},
				}, "Add"),
			),
			// Drawn again each time the number changes, and only this part of the page.
			c.state.Bind(c.count),
		),
	)
}

// count is the number, with a hint to click before the first click. The AI is told the number too.
func (c counter) count(i int) gox.Elem {
	shown := any(gox.Elem(func(cur gox.Cursor) error { return cur.Many(" ", i) }))
	if i == 0 {
		shown = " ← Click!"
	}
	return h.Group(neui.Data{Text: "the number the counter shows", Object: i}, shown)
}
