package command

import (
	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/hashes"
)

func init() {
	specs := []CommandSpec{
		{Name: "HSET", MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value { hashes.HSet(c.String(0), c.String(1), c.String(2)); return OK() }},
		{Name: "HGET", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			value, err := hashes.HGet(c.String(0), c.String(1))
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "HEXISTS", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			value, err := hashes.HExists(c.String(0), c.String(1))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(value)
		}},
		{Name: "HEXPIRE", MinArgs: 2, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			flag := ""
			if c.Len() == 3 {
				flag = c.String(2)
			}
			if err := hashes.HExpire(c.String(0), c.String(1), flag); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "HDEL", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			if err := hashes.HDel(c.String(0), c.String(1)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "HGETALL", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			result, err := hashes.HGetAll(c.String(0))
			if err != nil {
				return Error(err.Error())
			}
			values := make([]resp.Value, 0, len(result)*2)
			for field, value := range result {
				values = append(values, Bulk(field), Bulk(value))
			}
			return resp.Value{Typ: common.ARRAY_TYPE, Array: values}
		}},
	}
	for _, spec := range specs {
		spec.Doc = spec.Name
		RegisterCommandSpec(spec)
	}
}
