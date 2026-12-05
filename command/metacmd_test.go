package command

import (
	"testing"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
)

func TestHandler_Help_NoArgs(t *testing.T) {
	response := Execute("Help", []resp.Value{})
	if response.Typ != common.BULK_TYPE {
		t.Errorf("expected %s type for Help, got %v", common.BULK_TYPE, response.Typ)
	}
}

func TestHandler_Help(t *testing.T) {
	for key, val := range Handlers {
		response := Execute("Help", []resp.Value{{Typ: common.BULK_TYPE, Bulk: key}})
		if response.Typ != common.BULK_TYPE || response.Bulk != key+" - "+val.Doc {
			t.Errorf("expected response %s for command %s, got %v", val.Doc, key, response)
		}
	}
}

func TestHandler_Help_InvalidCommand(t *testing.T) {
	response := Execute("Help", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "invalid_command"}})
	if response.Typ != common.ERROR_TYPE || response.Str != "Unknown command: INVALID_COMMAND" {
		t.Errorf("expected error %s, got %v", "Unknown command: INVALID_COMMAND", response)
	}
}

func TestPingNoArg(t *testing.T) {
	result := Execute("Ping", []resp.Value{})
	if result.Typ != common.STRING_TYPE || result.Str != "PONG" {
		t.Errorf("expected PONG, got %v", result)
	}
}

func TestPingWithArg(t *testing.T) {
	result := Execute("Ping", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "test",
		},
	})
	if result.Typ != common.STRING_TYPE || result.Str != "test" {
		t.Errorf("expected %s, got %v", "test", result)
	}
}
