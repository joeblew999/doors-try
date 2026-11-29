// Package h writes HTML in plain Go, for pages written without GoX's .gox files.
//
//	h.El("button", h.A("class", "big"), doors.AClick{On: add}, "Add")
//
// Each argument after the tag is one of: an attribute (h.A), a modifier such as doors.AClick (any gox.Modify), or
// what goes inside the element: text, a gox.Elem or a component (gox.Comp), in order. It is the same GoX cursor the
// .x.go files use, so Doors and Neui treat these elements exactly like GoX's.
package h

import "github.com/doors-dev/gox"

// Attr is one attribute of an element. A nil or false value leaves it out, true writes it with no value.
type Attr struct {
	Name  string
	Value any
}

// A is an attribute: h.A("href", "/about").
func A(name string, value any) Attr { return Attr{Name: name, Value: value} }

// El is an element with content and a closing tag: <tag ...>...</tag>.
func El(tag string, args ...any) gox.Elem {
	return gox.Elem(func(cur gox.Cursor) error {
		if err := cur.Init(tag); err != nil {
			return err
		}
		kids, err := head(cur, args)
		if err != nil {
			return err
		}
		if err := cur.Many(kids...); err != nil {
			return err
		}
		return cur.Close()
	})
}

// Void is an element with no content and no closing tag, such as meta, link or input.
func Void(tag string, args ...any) gox.Elem {
	return gox.Elem(func(cur gox.Cursor) error {
		if err := cur.InitVoid(tag); err != nil {
			return err
		}
		kids, err := head(cur, args)
		if err != nil {
			return err
		}
		if len(kids) > 0 {
			panic("h.Void: <" + tag + "> can't hold content")
		}
		return nil
	})
}

// Raw writes text as it is, unescaped: only for markup the code itself holds, such as "<!doctype html>".
func Raw(markup string) gox.Elem {
	return gox.Elem(func(cur gox.Cursor) error { return cur.Raw(markup) })
}

// Group is several things side by side with no element around them.
func Group(kids ...any) gox.Elem {
	return gox.Elem(func(cur gox.Cursor) error { return cur.Many(kids...) })
}

// Wrap renders el through a proxy: Neui's Space and Use, Doors' own proxies. In GoX it is ~>proxy <el>.
func Wrap(proxy gox.Proxy, el gox.Elem) gox.Elem {
	return gox.Elem(func(cur gox.Cursor) error { return proxy.Proxy(cur, el) })
}

// head sets the element's attributes and modifiers, ends its opening tag, and returns what goes inside it.
func head(cur gox.Cursor, args []any) ([]any, error) {
	var kids []any
	for _, arg := range args {
		var err error
		switch v := arg.(type) {
		case Attr:
			err = cur.Set(v.Name, v.Value)
		case gox.Modify:
			err = cur.Modify(v)
		default:
			kids = append(kids, v)
		}
		if err != nil {
			return nil, err
		}
	}
	return kids, cur.Submit()
}
