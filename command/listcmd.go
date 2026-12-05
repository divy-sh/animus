package command

import (
	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/lists"
)

func init() {
	specs := []CommandSpec{
		{Name: "BLMOVE", MinArgs: 5, MaxArgs: 5, Handler: func(c *Context) resp.Value {
			timeout, err := c.Float(4)
			if err != nil {
				return Error(common.ERR_INVALID_TIME_SECONDS)
			}
			value, moved, err := lists.BLmove(c.String(0), c.String(1), c.String(2), c.String(3), timeout)
			if err != nil {
				return Error(err.Error())
			}
			if !moved {
				return Null()
			}
			return Bulk(value)
		}},
		{Name: "LINDEX", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			index, err := c.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			value, err := lists.Lindex(c.String(0), index)
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "LINSERT", MinArgs: 4, MaxArgs: 4, Handler: func(c *Context) resp.Value {
			length, err := lists.Linsert(c.String(0), c.String(1), c.String(2), c.String(3))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(length)
		}},
		{Name: "LLEN", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			length, err := lists.LLen(c.String(0))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(length)
		}},
		{Name: "LMOVE", MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			value, err := lists.Lmove(c.String(0), c.String(1), c.String(2))
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "LRANGE", Flags: []string{"readonly", "fast"}, MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			start, err := c.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			end, err := c.Integer(2)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			values, err := lists.Lrange(c.String(0), start, end)
			if err != nil {
				return Error(err.Error())
			}
			return Array(values)
		}},
		{Name: "LPOP", MinArgs: 1, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			count := "1"
			if c.Len() == 2 {
				count = c.String(1)
			}
			values, err := lists.LPop(c.String(0), count)
			if err != nil {
				return Error(err.Error())
			}
			return Array(values)
		}},
		{Name: "LPUSH", MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value { values := c.Strings(1); lists.LPush(c.String(0), &values); return OK() }},
		{Name: "RPOP", MinArgs: 1, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			count := "1"
			if c.Len() == 2 {
				count = c.String(1)
			}
			values, err := lists.RPop(c.String(0), count)
			if err != nil {
				return Error(err.Error())
			}
			return Array(values)
		}},
		{Name: "RPUSH", MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value { values := c.Strings(1); lists.RPush(c.String(0), &values); return OK() }},
	}
	for _, spec := range specs {
		spec.Doc = spec.Name
		RegisterCommandSpec(spec)
	}
}
