package command

import (
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/sets"
)

func init() {
	specs := []CommandSpec{
		{Name: "SADD", MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value { return Integer(sets.Sadd(c.String(0), c.Strings(1))) }},
		{Name: "SCARD", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value { return Integer(sets.Scard(c.String(0))) }},
		{Name: "SDIFF", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value { return Array(sets.Sdiff(c.Strings(0))) }},
		{Name: "SDIFFSTORE", MinArgs: 3, MaxArgs: -1, Handler: func(c *Context) resp.Value { return Integer(sets.SdiffStore(c.String(0), c.Strings(1))) }},
		{Name: "SISMEMBER", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			if sets.Sismember(c.String(0), c.String(1)) {
				return Integer(1)
			}
			return Integer(0)
		}},
	}
	for _, spec := range specs {
		spec.Doc = spec.Name
		RegisterCommandSpec(spec)
	}
}
