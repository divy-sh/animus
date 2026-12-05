package command

import (
	"fmt"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/arrays"
)

func init() {
	specs := []CommandSpec{{
		Name: "ARCOUNT", Doc: "ARCOUNT [KEY]\n\tReturns the number...", Flags: []string{"readonly", "fast"}, MinArgs: 1, MaxArgs: 1,
		Handler: func(ctx *Context) resp.Value {
			count, err := arrays.ArCount(ctx.String(0))
			if err != nil {
				return Error(err.Error())
			}
			return Integer(count)
		},
	}, {
		Name: "ARDEL", Doc: "ARDEL [KEY] [INDEX]\n\tDeletes an element.", MinArgs: 2, MaxArgs: 2,
		Handler: func(ctx *Context) resp.Value {
			index, err := ctx.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			if err := arrays.ArDel(ctx.String(0), index); err != nil {
				return Error(err.Error())
			}
			return Bulk("OK")
		},
	}, {
		Name: "ARDELRANGE", Doc: "ARDELRANGE [KEY] [START] [END]\n\tDeletes a range.", MinArgs: 3, MaxArgs: 3,
		Handler: func(ctx *Context) resp.Value {
			start, err := ctx.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			end, err := ctx.Integer(2)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			if err := arrays.ArDelRange(ctx.String(0), start, end); err != nil {
				return Error(err.Error())
			}
			return Bulk("OK")
		},
	}, {
		Name: "ARGET", Doc: "ARGET [KEY] [INDEX]\n\tGets an element.", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: 2,
		Handler: func(ctx *Context) resp.Value {
			index, err := ctx.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			value, err := arrays.ArGet(ctx.String(0), index)
			if err != nil {
				return Error(err.Error())
			}
			return Bulk(fmt.Sprint(value))
		},
	}, {
		Name: "ARGETRANGE", Doc: "ARGETRANGE [KEY] [START] [END]\n\tGets a range.", MinArgs: 3, MaxArgs: 3,
		Handler: func(ctx *Context) resp.Value {
			start, err := ctx.Integer(1)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			end, err := ctx.Integer(2)
			if err != nil {
				return Error(common.ERR_INVALID_INTEGER)
			}
			values, err := arrays.ArGetRange(ctx.String(0), start, end)
			if err != nil {
				return Error(err.Error())
			}
			return Values(values)
		},
	}, {
		Name: "ARGREP", Doc: "ARGREP [KEY] [PATTERN]\n\tGets matching elements.", Flags: []string{"readonly", "fast"}, MinArgs: 2, MaxArgs: 2,
		Handler: func(ctx *Context) resp.Value {
			values, err := arrays.ArGrep(ctx.String(0), ctx.String(1))
			if err != nil {
				return Error(err.Error())
			}
			return Values(values)
		},
	}}

	for _, spec := range specs {
		RegisterCommandSpec(spec)
	}
}
