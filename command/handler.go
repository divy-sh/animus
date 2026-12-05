package command

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
)

// Context contains the arguments for one command invocation.
// It keeps argument parsing in one place and makes command implementations
// independent of repeated len(args) and resp.Value checks.
type Context struct {
	Args []resp.Value
}

func (c *Context) Len() int {
	return len(c.Args)
}

func (c *Context) String(index int) string {
	return c.Args[index].Bulk
}

func (c *Context) Integer(index int) (int64, error) {
	value := c.Args[index]
	if value.Typ == "integer" {
		return value.Num, nil
	}
	return strconv.ParseInt(value.Bulk, 10, 64)
}

func (c *Context) Float(index int) (float64, error) {
	return strconv.ParseFloat(c.Args[index].Bulk, 64)
}

func (c *Context) Strings(from int) []string {
	values := make([]string, 0, len(c.Args)-from)
	for _, arg := range c.Args[from:] {
		values = append(values, arg.Bulk)
	}
	return values
}

// CommandSpec describes a command once, including its arguments and handler.
// MinArgs and MaxArgs describe the RESP command arguments (excluding command name).
type CommandSpec struct {
	Name     string
	Doc      string
	Flags    []string
	MinArgs  int
	MaxArgs  int
	FirstKey int
	LastKey  int
	Step     int
	Handler  func(*Context) resp.Value
}

// Command represents a command with an associated function and documentation.
type Command struct {
	Func     func([]resp.Value) resp.Value
	Doc      string
	Arity    int
	Flags    []string
	FirstKey int
	LastKey  int
	Step     int
}

// Handlers maps command names to their implementations.
var Handlers = map[string]Command{}

// RegisterCommandSpec registers a declarative command and centralizes argument
// validation and Context construction.
func RegisterCommandSpec(spec CommandSpec) {
	maxArgs := spec.MaxArgs
	if maxArgs == 0 {
		maxArgs = spec.MinArgs
	}

	arity := maxArgs + 1
	if spec.MaxArgs < 0 || spec.MaxArgs > spec.MinArgs {
		arity = -(spec.MinArgs + 1)
	}

	Handlers[spec.Name] = Command{
		Doc:      spec.Doc,
		Flags:    spec.Flags,
		Arity:    arity,
		FirstKey: spec.FirstKey,
		LastKey:  spec.LastKey,
		Step:     spec.Step,
		Func: func(args []resp.Value) resp.Value {
			count := len(args)
			if count < spec.MinArgs || (spec.MaxArgs >= 0 && count > spec.MaxArgs) {
				return Error(common.ERR_WRONG_ARGUMENT_COUNT)
			}
			return spec.Handler(&Context{Args: args})
		},
	}
}

// Execute dispatches a command through the central registry.
func Execute(name string, args []resp.Value) resp.Value {
	handler, ok := Handlers[strings.ToUpper(name)]
	if !ok {
		return Error("Invalid command")
	}
	return handler.Func(args)
}

func OK() resp.Value {
	return resp.Value{Typ: common.STRING_TYPE, Str: "OK"}
}

func Bulk(value string) resp.Value {
	return resp.Value{Typ: common.BULK_TYPE, Bulk: value}
}

func Integer(value int64) resp.Value {
	return resp.Value{Typ: common.INTEGER_TYPE, Num: value}
}

func Error(message string) resp.Value {
	return resp.Value{Typ: common.ERROR_TYPE, Str: message}
}

func Null() resp.Value {
	return resp.Value{Typ: common.NULL_TYPE}
}

func Array(values []string) resp.Value {
	result := make([]resp.Value, len(values))
	for i, value := range values {
		result[i] = Bulk(value)
	}
	return resp.Value{Typ: common.ARRAY_TYPE, Array: result}
}

func Values(values []any) resp.Value {
	result := make([]resp.Value, len(values))
	for i, value := range values {
		result[i] = Bulk(fmt.Sprint(value))
	}
	return resp.Value{Typ: common.ARRAY_TYPE, Array: result}
}
