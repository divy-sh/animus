package command

import (
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/generics"
)

func init() {
	specs := []CommandSpec{
		{Name: "COPY", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			value, err := generics.Copy(c.String(0), c.String(1))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(value)
		}},
		{Name: "DEL", MinArgs: 1, MaxArgs: -1, Handler: func(c *Context) resp.Value { keys := c.Strings(0); generics.Delete(&keys); return OK() }},
		{Name: "EXISTS", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: -1, Handler: func(c *Context) resp.Value { keys := c.Strings(0); return Integer(generics.Exists(&keys)) }},
		{Name: "EXPIRE", MinArgs: 2, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			flag := ""
			if c.Len() == 3 {
				flag = c.String(2)
			}
			if err := generics.Expire(c.String(0), c.String(1), flag); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "EXPIREAT", MinArgs: 2, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			flag := ""
			if c.Len() == 3 {
				flag = c.String(2)
			}
			if err := generics.ExpireAt(c.String(0), c.String(1), flag); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "EXPIRETIME", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			value, err := generics.ExpireTime(c.String(0))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(value)
		}},
		{Name: "KEYS", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			values, err := generics.Keys(c.String(0))
			if err != nil {
				return Error(err.Error())
			}
			return Array(*values)
		}},
	}
	for _, spec := range specs {
		spec.Doc = spec.Name
		RegisterCommandSpec(spec)
	}
}
