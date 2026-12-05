package command

import (
	strings2 "strings"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/strings"
)

func init() {
	specs := []CommandSpec{
		{Name: "APPEND", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value { strings.Append(c.String(0), c.String(1)); return OK() }},
		{Name: "DECR", MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			if err := strings.Decr(c.String(0)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "DECRBY", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			if err := strings.DecrBy(c.String(0), c.String(1)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "DELEX", MinArgs: 1, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			if c.Len() == 2 {
				return Error(common.ERR_WRONG_ARGUMENT_COUNT)
			}
			expression, value := "", ""
			if c.Len() == 3 {
				expression, value = c.String(1), c.String(2)
			}
			if err := strings.DelEx(c.String(0), expression, value); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "GET", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			value, err := strings.Get(c.String(0))
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "GETDEL", MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			value, err := strings.GetDel(c.String(0))
			if err != nil {
				return Null()
			}
			return Bulk(value)
		}},
		{Name: "GETEX", MinArgs: 2, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			var value string
			var err error
			if c.Len() == 1 {
				value, err = strings.GetEx(c.String(0))
			} else if c.Len() == 2 {
				value, err = strings.GetEx(c.String(0), c.String(1))
			} else if c.Len() == 3 {
				value, err = strings.SetExOptions(c.String(0), c.Strings(1))
			} else {
				return Error("ERR syntax error")
			}
			if err != nil {
				if err.Error() == common.ERR_STRING_NOT_FOUND {
					return Null()
				}
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "GETRANGE", Flags: []string{"readonly", "fast"}, MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			value, err := strings.GetRange(c.String(0), c.String(1), c.String(2))
			if err != nil {
				return Null()
			}
			return Bulk(value)
		}},
		{Name: "SUBSTR", Flags: []string{"readonly", "fast"}, MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			value, err := strings.GetRange(c.String(0), c.String(1), c.String(2))
			if err != nil {
				return Null()
			}
			return Bulk(value)
		}},
		{Name: "GETSET", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			value, err := strings.GetSet(c.String(0), c.String(1))
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "INCR", MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			if err := strings.Incr(c.String(0)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "INCRBY", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			if err := strings.IncrBy(c.String(0), c.String(1)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "INCRBYFLOAT", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			if err := strings.IncrByFloat(c.String(0), c.String(1)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "LCS", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value {
			commands := c.Strings(2)
			value, err := strings.Lcs(c.String(0), c.String(1), commands)
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(value)
		}},
		{Name: "MGET", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: -1, Handler: func(c *Context) resp.Value {
			keys := c.Strings(0)
			values := strings.MGet(&keys)
			result := make([]resp.Value, len(*values))
			for i, value := range *values {
				if value == "" {
					result[i] = Null()
				} else {
					result[i] = Bulk(value)
				}
			}
			return resp.Value{Typ: common.ARRAY_TYPE, Array: result}
		}},
		{Name: "MSET", MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value {
			if c.Len()%2 != 0 {
				return Error(common.ERR_WRONG_ARGUMENT_COUNT)
			}
			pairs := map[string]string{}
			for i := 0; i < c.Len(); i += 2 {
				pairs[c.String(i)] = c.String(i + 1)
			}
			strings.MSet(&pairs)
			return OK()
		}},
		{Name: "MSETNX", MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value {
			if c.Len()%2 != 0 {
				return Error(common.ERR_WRONG_ARGUMENT_COUNT)
			}
			pairs := map[string]string{}
			for i := 0; i < c.Len(); i += 2 {
				pairs[c.String(i)] = c.String(i + 1)
			}
			if strings.MSetNx(&pairs) {
				return Integer(1)
			}
			return Integer(0)
		}},
		{Name: "PSETEX", MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			milliseconds, err := c.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_TIME_SECONDS)
			}
			if err := strings.PSetEx(c.String(0), c.String(2), milliseconds); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "SET", MinArgs: 2, MaxArgs: -1, Handler: func(c *Context) resp.Value {
			oldValue, oldExists := strings.Get(c.String(0))
			_ = oldExists
			modified, err := strings.SetOptions(c.String(0), c.String(1), c.Strings(2))
			if err != nil {
				return Error(err.Error())
			}
			wantOldValue := false
			for _, option := range c.Strings(2) {
				if strings2.ToUpper(option) == "GET" {
					wantOldValue = true
					break
				}
			}
			if wantOldValue {
				if oldExists != nil {
					return Null()
				}
				return Bulk(oldValue)
			}
			if !modified {
				return Null()
			}
			return OK()
		}},
		{Name: "SETEX", MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			if err := strings.SetEx(c.String(0), c.String(1), c.String(2)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "SETNX", MinArgs: 2, MaxArgs: 2, Handler: func(c *Context) resp.Value {
			modified, err := strings.SetNx(c.String(0), c.String(1))
			if err != nil {
				return Error(err.Error())
			}
			if modified {
				return Integer(1)
			}
			return Integer(0)
		}},
		{Name: "SETRANGE", MinArgs: 3, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			if err := strings.SetRange(c.String(0), c.String(1), c.String(2)); err != nil {
				return Error(err.Error())
			}
			return OK()
		}},
		{Name: "STRLEN", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			length, err := strings.StrLen(c.String(0))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(length)
		}},
	}
	for _, spec := range specs {
		spec.Doc = spec.Name
		RegisterCommandSpec(spec)
	}
}
