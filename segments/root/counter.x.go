// Managed by GoX v0.4.0

//line counter.gox:1
// Package root contains the routes and page components for the "/" section.
package root

import (
	"context"
	"errors"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
	"neui.dev"
)

// counter is a number on the server that Add puts up by one. The AI sees it as the space "counter": it can press
// Add as you would, read the number, or set it with the set_counter tool.
type counter struct {
	state doors.Source[int]
}

type setCounterInput struct {
	Count int `json:"count" required:"true" description:"the number to show, 0 or more"`
}

type setCounterOutput struct {
	Count int `json:"count" description:"the number the counter shows now"`
}

//line counter.gox:27
func (c counter) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line counter.gox:28
		__e = (neui.Space{Name: "counter", Desc: "A counter. Add puts the number up by one."}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
			__e = __c.Init("div"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line counter.gox:29
				__e = __c.Any(neui.Tool[setCounterInput, setCounterOutput]{Name: "set_counter", Desc: "Set the counter to a number", Handler: c.set}); if __e != nil { return }
//line counter.gox:31
				__e = (neui.Use{Desc: "put the counter up by one"}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("button"); if __e != nil { return }
					{
//line counter.gox:32
						__e = __c.Modify(doors.AClick{
				On: func(ctx context.Context, rp doors.RequestPointer) bool {
					c.state.Mutate(ctx, func(i int) int {
						return i + 1
					})
					return false
				},
			}); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Text("Add"); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("span"); if __e != nil { return }
				{
//line counter.gox:43
					__e = __c.Set("id", "count"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line counter.gox:43
					__e = __c.Any(c.state.Bind(c.count)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		return })); if __e != nil { return }
	return })
//line counter.gox:45
}

// set is the set_counter tool: the AI sets the number directly.
func (c counter) set(ctx context.Context, in setCounterInput) (setCounterOutput, error) {
	if in.Count < 0 {
		return setCounterOutput{}, errors.New("the count can't be below 0")
	}
	c.state.Update(ctx, in.Count)
	return setCounterOutput{Count: in.Count}, nil
}

// count renders the current value, and tells the AI the number too.
// It shows " ← Click!" at zero, then the count after the first click.
//line counter.gox:58
func (c counter) count(i int) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line counter.gox:59
		__e = __c.Any(neui.Data{Text: "the number the counter shows", Object: i}); if __e != nil { return }
//line counter.gox:60
		if i == 0 {
			__e = __c.Text(" ← Click!"); if __e != nil { return }
		} else  {
//line counter.gox:63
			__e = __c.Many(" ", i); if __e != nil { return }
		}
	return })
//line counter.gox:65
}
