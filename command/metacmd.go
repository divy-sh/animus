package command

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
)

var serverConfig = map[string]string{
	"maxmemory":  "0",
	"timeout":    "0",
	"save":       "",
	"appendonly": "no",
}

func init() {
	specs := []CommandSpec{
		{Name: "PING", Flags: []string{"readonly", "fast"}, MinArgs: 0, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			if c.Len() == 0 {
				return resp.Value{Typ: common.STRING_TYPE, Str: "PONG"}
			}
			return resp.Value{Typ: common.STRING_TYPE, Str: c.String(0)}
		}},
		{Name: "COMMAND", Flags: []string{"readonly", "fast"}, MinArgs: 0, MaxArgs: 0, Handler: func(c *Context) resp.Value {
			results := make([]resp.Value, 0, len(Handlers))
			for name, command := range Handlers {
				flags := make([]resp.Value, len(command.Flags))
				for i, flag := range command.Flags {
					flags[i] = Bulk(flag)
				}
				results = append(results, resp.Value{Typ: common.ARRAY_TYPE, Array: []resp.Value{
					Bulk(strings.ToLower(name)),
					Bulk(strconv.Itoa(command.Arity)),
					{Typ: common.ARRAY_TYPE, Array: flags},
					Bulk(strconv.Itoa(command.FirstKey)),
					Bulk(strconv.Itoa(command.LastKey)),
					Bulk(strconv.Itoa(command.Step)),
				}})
			}
			return resp.Value{Typ: common.ARRAY_TYPE, Array: results}
		}},
		{Name: "CONFIG", MinArgs: 2, MaxArgs: 3, Handler: func(c *Context) resp.Value {
			switch strings.ToUpper(c.String(0)) {
			case "GET":
				if c.Len() != 2 {
					return Error(common.ERR_WRONG_ARGUMENT_COUNT)
				}
				param := strings.ToLower(c.String(1))
				if param == "*" {
					values := make([]resp.Value, 0, len(serverConfig)*2)
					for key, value := range serverConfig {
						values = append(values, Bulk(key), Bulk(value))
					}
					return resp.Value{Typ: common.ARRAY_TYPE, Array: values}
				}
				value, ok := serverConfig[param]
				if !ok {
					return Error("ERR unknown configuration parameter")
				}
				return resp.Value{Typ: common.ARRAY_TYPE, Array: []resp.Value{Bulk(param), Bulk(value)}}
			case "SET":
				if c.Len() != 3 {
					return Error(common.ERR_WRONG_ARGUMENT_COUNT)
				}
				param := strings.ToLower(c.String(1))
				if _, ok := serverConfig[param]; !ok {
					return Error("ERR unknown configuration parameter")
				}
				serverConfig[param] = c.String(2)
				return OK()
			default:
				return Error("ERR unknown subcommand, must be GET or SET")
			}
		}},
		{Name: "INFO", Flags: []string{"readonly", "fast"}, MinArgs: 0, MaxArgs: 0, Handler: func(c *Context) resp.Value {
			return Bulk("# Server\nredis_version:0.0.1-animus\nredis_mode:standalone\nos:darwin-arm64\n")
		}},
		{Name: "HELP", Flags: []string{"readonly", "fast"}, MinArgs: 0, MaxArgs: 1, Handler: func(c *Context) resp.Value {
			if c.Len() == 0 {
				docs := make([]string, 0, len(Handlers))
				for name, command := range Handlers {
					docs = append(docs, fmt.Sprintf("%s - %s", name, command.Doc))
				}
				return Bulk(strings.Join(docs, "\n"))
			}
			name := strings.ToUpper(c.String(0))
			if command, ok := Handlers[name]; ok {
				return Bulk(fmt.Sprintf("%s - %s", name, command.Doc))
			}
			return Error("Unknown command: " + name)
		}},
	}
	for _, spec := range specs {
		spec.Doc = spec.Name
		RegisterCommandSpec(spec)
	}
}
