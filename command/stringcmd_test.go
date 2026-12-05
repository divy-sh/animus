package command

import (
	"testing"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
	"github.com/divy-sh/animus/types/strings"
)

func TestAppend(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: " world"}}
	result := Execute("APPEND", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestRemainingStringCommands(t *testing.T) {
	setNx := Execute("SETNX", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "setnx-key"},
		{Typ: common.BULK_TYPE, Bulk: "value"},
	})
	if setNx.Typ != common.INTEGER_TYPE || setNx.Num != 1 {
		t.Fatalf("expected SETNX to set key, got %v", setNx)
	}

	setNx = Execute("SETNX", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "setnx-key"},
		{Typ: common.BULK_TYPE, Bulk: "other"},
	})
	if setNx.Typ != common.INTEGER_TYPE || setNx.Num != 0 {
		t.Fatalf("expected SETNX to preserve key, got %v", setNx)
	}

	mSetNx := Execute("MSETNX", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "msetnx-key"},
		{Typ: common.BULK_TYPE, Bulk: "one"},
		{Typ: common.BULK_TYPE, Bulk: "msetnx-key-2"},
		{Typ: common.BULK_TYPE, Bulk: "two"},
	})
	if mSetNx.Typ != common.INTEGER_TYPE || mSetNx.Num != 1 {
		t.Fatalf("expected MSETNX to set keys, got %v", mSetNx)
	}

	pSetEx := Execute("PSETEX", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "psetex-key"},
		{Typ: common.BULK_TYPE, Bulk: "1000"},
		{Typ: common.BULK_TYPE, Bulk: "value"},
	})
	if pSetEx.Typ != common.STRING_TYPE || pSetEx.Str != "OK" {
		t.Fatalf("expected PSETEX OK, got %v", pSetEx)
	}

	substr := Execute("SUBSTR", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "setnx-key"},
		{Typ: common.BULK_TYPE, Bulk: "0"},
		{Typ: common.BULK_TYPE, Bulk: "2"},
	})
	if substr.Typ != common.BULK_TYPE || substr.Bulk != "val" {
		t.Fatalf("expected SUBSTR bulk value, got %v", substr)
	}
}

func TestAppendInvalidArgumentCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: " world"},
		{Typ: common.BULK_TYPE, Bulk: " world"}}
	result := Execute("APPEND", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected %s, got %v", common.ERR_WRONG_ARGUMENT_COUNT, result)
	}
}

func TestDecr(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "counter"}}
	result := Execute("DECR", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestDecrInvalidArgumentCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: " world"}}
	result := Execute("DECR", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'Decr' command, got %v", result)
	}
}

func TestDecrInvalidValueEssentia(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "world"}})
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "hello"}}
	result := Execute("DECR", args)
	if result.Typ != "error" || result.Str != "ERR value is not an integer or out of range" {
		t.Errorf("Expected ERR value is not an integer or out of range, got %v", result)
	}
}

func TestDecrBy(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "counter"},
		{Typ: common.BULK_TYPE, Bulk: "5"}}
	result := Execute("DECRBY", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestDecrByInvalidArgumentCount(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "hello"}}
	result := Execute("DECRBY", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'DecrBy' command, got %v", result)
	}
}

func TestDecrByInvalidValueEssentia(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "world"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "hello"}}
	result := Execute("DECRBY", args)
	if result.Typ != "error" || result.Str != "ERR invalid decrement value" {
		t.Errorf("Expected error ERR invalid Decrement value, got %v", result)
	}
}

func TestGet(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("GET", args)
	if result.Typ != common.BULK_TYPE || result.Bulk != "value" {
		t.Errorf("Expected bulk or null, got %v", result)
	}
}

func TestGetNonExistingKey(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "non_existing"}}
	result := Execute("GET", args)
	expected := common.ERR_STRING_NOT_FOUND
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected %s, got %v", expected, result)
	}
}

func TestGetInvalidArgsCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("GET", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'get' command, got %v", result)
	}
}

func TestGetDel(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("GETDEL", args)
	if result.Typ != common.BULK_TYPE && result.Typ != "null" {
		t.Errorf("Expected bulk or null, got %v", result)
	}
}

func TestGetDelNonExistingKey(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "non_existing"}}
	result := Execute("GETDEL", args)
	if result.Typ != "null" {
		t.Errorf("Expected null, got %v", result)
	}
}

func TestGetDelInvalidArgsCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("GETDEL", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'GetDel' command, got %v", result)
	}
}

func TestGetEx(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "10"}}
	result := Execute("GETEX", args)
	if result.Typ != common.BULK_TYPE {
		t.Errorf("Expected bulk, got %v", result)
	}
}

func TestGetExNonExistingKey(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "non_existing"},
		{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("GETEX", args)
	if result.Typ != "null" {
		t.Errorf("Expected null, got %v", result)
	}
}

func TestGetExInvalidArgsCount(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("GETEX", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'GetEx' command, got %v", result)
	}
}

func TestGetRange(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "0"},
		{Typ: common.BULK_TYPE, Bulk: "4"}}
	result := Execute("GETRANGE", args)
	if result.Typ != common.BULK_TYPE && result.Typ != "null" {
		t.Errorf("Expected bulk or null, got %v", result)
	}
}

func TestGetRangeInvalidArgsCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "0"}}
	result := Execute("GETRANGE", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'GetRange' command, got %v", result)
	}
}

func TestGetRangeError(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "non_existing"},
		{Typ: common.BULK_TYPE, Bulk: "0"},
		{Typ: common.BULK_TYPE, Bulk: "4"}}
	result := Execute("GETRANGE", args)
	if result.Typ != "null" {
		t.Errorf("Expected null, got %v", result)
	}
}

func TestGetSet(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "val"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "val1"}}
	result := Execute("GETSET", args)
	if result.Typ != common.BULK_TYPE || result.Bulk != "val" {
		t.Errorf("Expected val: val, got %v", result)
	}
	result = Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}})
	if result.Typ != common.BULK_TYPE || result.Bulk != "val1" {
		t.Errorf("Expected val: val1, got %v", result)
	}
}

func TestGetSetNonExistingKey(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "non_existing"},
		{Typ: common.BULK_TYPE, Bulk: "val"}}
	expected := common.ERR_STRING_NOT_FOUND
	result := Execute("GETSET", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error: %s, got %v", expected, result)
	}
}

func TestGetSetInvalidArgsCount(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	expected := common.ERR_WRONG_ARGUMENT_COUNT
	result := Execute("GETSET", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error %s, got %v", expected, result)
	}
}

func TestSet(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "value"}}
	result := Execute("SET", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestSetInvalidArgsCount(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("SET", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'Set' command, got %v", result)
	}
}

func TestIncr(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "counter"}}
	result := Execute("INCR", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestIncrInvalidArgumentCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: " world"}}
	result := Execute("INCR", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'Decr' command, got %v", result)
	}
}

func TestIncrInvalidValueEssentia(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "world"}})
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "hello"}}
	result := Execute("INCR", args)
	if result.Typ != "error" || result.Str != "ERR value is not an integer or out of range" {
		t.Errorf("Expected ERR value is not an integer or out of range, got %v", result)
	}
}

func TestIncrBy(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "counter"},
		{Typ: common.BULK_TYPE, Bulk: "5"}}
	result := Execute("INCRBY", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestIncrByInvalidArgumentCount(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "hello"}}
	expected := common.ERR_WRONG_ARGUMENT_COUNT
	result := Execute("INCRBY", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected ERR %s, got %v", expected, result)
	}
}

func TestIncrByInvalidValueEssentia(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "world"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "hello"}}
	expected := "ERR invalid increment value"
	result := Execute("INCRBY", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error %s, got %v", expected, result)
	}
}

func TestIncrByFloat(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "counter"},
		{Typ: common.BULK_TYPE, Bulk: "5"}}
	result := Execute("INCRBYFLOAT", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
}

func TestIncrByInvalidArgumentCountFloat(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "hello"}}
	expected := common.ERR_WRONG_ARGUMENT_COUNT
	result := Execute("INCRBYFLOAT", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected ERR %s, got %v", expected, result)
	}
}

func TestIncrByInvalidValueEssentiaFloat(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "world"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "hello"},
		{Typ: common.BULK_TYPE, Bulk: "hello"}}
	expected := "ERR invalid increment value"
	result := Execute("INCRBYFLOAT", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error %s, got %v", expected, result)
	}
}

func TestLcs(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key1"},
		{Typ: common.BULK_TYPE, Bulk: "lasagna"}})
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key2"},
		{Typ: common.BULK_TYPE, Bulk: "baigan"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key1"},
		{Typ: common.BULK_TYPE, Bulk: "key2"}}
	result := Execute("LCS", args)
	if result.Typ == "error" || result.Bulk != "aga" {
		t.Errorf("Expected value: aga, got %v", result)
	}
}

func TestLcsLen(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key1"},
		{Typ: common.BULK_TYPE, Bulk: "lasagna"}})
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key2"},
		{Typ: common.BULK_TYPE, Bulk: "baigan"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key1"},
		{Typ: common.BULK_TYPE, Bulk: "key2"},
		{Typ: common.BULK_TYPE, Bulk: "len"}}
	result := Execute("LCS", args)
	if result.Typ == "error" || result.Bulk != "3" {
		t.Errorf("Expected value: 3, got %v", result)
	}
}

func TestLcsInvalidFirstKey(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "invalid"},
		{Typ: common.BULK_TYPE, Bulk: "key2"}}
	expected := common.ERR_STRING_NOT_FOUND
	result := Execute("LCS", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error: %s, got %v", expected, result)
	}
}

func TestLcsInvalidSecondtKey(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key1"},
		{Typ: common.BULK_TYPE, Bulk: "invalid"}}
	expected := common.ERR_STRING_NOT_FOUND
	result := Execute("LCS", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error: %s, got %v", expected, result)
	}
}

func TestLcsInvalidArguments(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key1"}}
	expected := common.ERR_WRONG_ARGUMENT_COUNT
	result := Execute("LCS", args)
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected error: %s, got %v", expected, result)
	}
}

func TestMGetAndMSet(t *testing.T) {
	Execute("MSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key2"},
		{Typ: common.BULK_TYPE, Bulk: "value2"},
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "key2"},
		{Typ: common.BULK_TYPE, Bulk: "invalid"}}
	expected := []string{"value", "value2", ""}
	result := Execute("MGET", args)
	if result.Typ != "array" {
		t.Errorf("Expected bulk or null, got %v", result)
	}
	for i, val := range result.Array {
		if val.Bulk != expected[i] {
			t.Errorf("Expected %s, got %s", expected[i], val.Bulk)
		}
	}
}
func TestMGetInvalidCommands(t *testing.T) {
	args := []resp.Value{}
	result := Execute("MGET", args)
	if result.Typ != "error" {
		t.Errorf("Expected error got %v", result)
	}
}

func TestMSetInvalidCommands(t *testing.T) {
	args := []resp.Value{}
	result := Execute("MSET", args)
	if result.Typ != "error" {
		t.Errorf("Expected error got %v", result)
	}
}

func TestMSetInvalidCommands2(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("MSET", args)
	if result.Typ != "error" {
		t.Errorf("Expected error got %v", result)
	}
}

func TestSetEx(t *testing.T) {
	tests := []struct {
		name     string
		args     []resp.Value
		wantType string
		wantStr  string
		wantNum  int
	}{
		{
			name: "valid setex call",
			args: []resp.Value{
				{Typ: common.BULK_TYPE, Bulk: "key1"},
				{Typ: common.BULK_TYPE, Bulk: "value1"},
				{Typ: common.BULK_TYPE, Bulk: "10"},
			},
			wantType: common.STRING_TYPE,
			wantStr:  "OK",
		},
		{
			name: "missing arguments",
			args: []resp.Value{
				{Typ: common.BULK_TYPE, Bulk: "key1"},
			},
			wantType: common.ERROR_TYPE,
			wantStr:  common.ERR_WRONG_ARGUMENT_COUNT,
		},
		{
			name: "non-numeric expiry",
			args: []resp.Value{
				{Typ: common.BULK_TYPE, Bulk: "key2"},
				{Typ: common.BULK_TYPE, Bulk: "value2"},
				{Typ: common.BULK_TYPE, Bulk: "not-a-number"},
			},
			wantType: common.ERROR_TYPE,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Execute("SETEX", tt.args)

			if result.Typ != tt.wantType {
				t.Errorf("%s: expected type %s, got %s", tt.name, tt.wantType, result.Typ)
			}
			if tt.wantStr != "" && result.Str != tt.wantStr {
				t.Errorf("%s: expected message '%s', got '%s'", tt.name, tt.wantStr, result.Str)
			}
		})
	}

	// Separate check for ExpireTime after valid SetEx
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key1"},
	}
	result := Execute("EXPIRETIME", args)
	if result.Typ != common.INTEGER_TYPE || result.Num <= 0 {
		t.Errorf("Expected expiry time to be set, got %v", result)
	}
}

func TestStrLen(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("STRLEN", args)
	if result.Typ != common.INTEGER_TYPE || result.Num != 5 {
		t.Errorf("Expected length 5, got %v", result)
	}
}

func TestStrLenNonExistingKey(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "non_existing"}}
	result := Execute("STRLEN", args)
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected length 0, got %v", result)
	}
}

func TestStrLenInvalidArgsCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "key"}}
	result := Execute("STRLEN", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'StrLen' command, got %v", result)
	}
}

func TestSetRange(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "Hello World"}})
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "6"},
		{Typ: common.BULK_TYPE, Bulk: "Animus"}}
	result := Execute("SETRANGE", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}
	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "key"}})
	if val.Bulk != "Hello Animus" {
		t.Errorf("Expected 'Hello Animus', got %v", val.Bulk)
	}
}

func TestSetRangeInvalidArgsCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "6"}}
	result := Execute("SETRANGE", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'SetRange' command, got %v", result)
	}
}

func TestSetRangeInvalidRange(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "key"},
		{Typ: common.BULK_TYPE, Bulk: "-6"},
		{Typ: common.BULK_TYPE, Bulk: "Animus"}}
	result := Execute("SETRANGE", args)
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_OUT_OF_RANGE {
		t.Errorf("Expected ERR wrong number of arguments for 'SetRange' command, got %v", result)
	}
}

func TestDelEx(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelEx"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelEx"}}
	result := Execute("DELEX", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelEx"}})
	if val.Typ != common.ERROR_TYPE || val.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected key to be deleted, got %v", val)
	}
}

func TestDelExInvalidArgsCount(t *testing.T) {
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExInvalidArgsCount"},
		{Typ: common.BULK_TYPE, Bulk: "IFEQ"}}
	result := Execute("DELEX", args)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected %s, got %v", common.ERR_WRONG_ARGUMENT_COUNT, result)
	}
}

func TestDelExKeyNotFound(t *testing.T) {
	args := []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExKeyNotFound"}}
	result := Execute("DELEX", args)
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected %s, got %v", common.ERR_STRING_NOT_FOUND, result)
	}
}

func TestDelExIfEqMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfEqMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfEqMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFEQ"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}}
	result := Execute("DELEX", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfEqMatch"}})
	if val.Typ != common.ERROR_TYPE || val.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected key to be deleted, got %v", val)
	}
}

func TestDelExIfEqNoMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfEqNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfEqNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFEQ"},
		{Typ: common.BULK_TYPE, Bulk: "value2"}}
	result := Execute("DELEX", args)
	if result.Typ != common.ERROR_TYPE || result.Str != "ERR condition not met" {
		t.Errorf("Expected 'ERR condition not met', got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfEqNoMatch"}})
	if val.Typ != common.BULK_TYPE || val.Bulk != "value1" {
		t.Errorf("Expected key to remain untouched, got %v", val)
	}
}

func TestDelExIfNeMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfNeMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfNeMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFNE"},
		{Typ: common.BULK_TYPE, Bulk: "value2"}}
	result := Execute("DELEX", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfNeMatch"}})
	if val.Typ != common.ERROR_TYPE || val.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected key to be deleted, got %v", val)
	}
}

func TestDelExIfNeNoMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfNeNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfNeNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFNE"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}}
	result := Execute("DELEX", args)
	if result.Typ != common.ERROR_TYPE || result.Str != "ERR condition not met" {
		t.Errorf("Expected 'ERR condition not met', got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfNeNoMatch"}})
	if val.Typ != common.BULK_TYPE || val.Bulk != "value1" {
		t.Errorf("Expected key to remain untouched, got %v", val)
	}
}

func TestDelExIfdEqMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdEqMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdEqMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFDEQ"},
		{Typ: common.BULK_TYPE, Bulk: strings.Digest("value1")}}
	result := Execute("DELEX", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdEqMatch"}})
	if val.Typ != common.ERROR_TYPE || val.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected key to be deleted, got %v", val)
	}
}

func TestDelExIfdEqNoMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdEqNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	// Passing the raw value instead of its digest must not match, proving
	// that IFDEQ compares hash digests rather than raw values.
	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdEqNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFDEQ"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}}
	result := Execute("DELEX", args)
	if result.Typ != common.ERROR_TYPE || result.Str != "ERR condition not met" {
		t.Errorf("Expected 'ERR condition not met', got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdEqNoMatch"}})
	if val.Typ != common.BULK_TYPE || val.Bulk != "value1" {
		t.Errorf("Expected key to remain untouched, got %v", val)
	}
}

func TestDelExIfdNeMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdNeMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdNeMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFDNE"},
		{Typ: common.BULK_TYPE, Bulk: strings.Digest("value2")}}
	result := Execute("DELEX", args)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected OK, got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdNeMatch"}})
	if val.Typ != common.ERROR_TYPE || val.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected key to be deleted, got %v", val)
	}
}

func TestDelExIfdNeNoMatch(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdNeNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdNeNoMatch"},
		{Typ: common.BULK_TYPE, Bulk: "IFDNE"},
		{Typ: common.BULK_TYPE, Bulk: strings.Digest("value1")}}
	result := Execute("DELEX", args)
	if result.Typ != common.ERROR_TYPE || result.Str != "ERR condition not met" {
		t.Errorf("Expected 'ERR condition not met', got %v", result)
	}

	val := Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "TestDelExIfdNeNoMatch"}})
	if val.Typ != common.BULK_TYPE || val.Bulk != "value1" {
		t.Errorf("Expected key to remain untouched, got %v", val)
	}
}

func TestDelExInvalidExpression(t *testing.T) {
	Execute("SET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExInvalidExpression"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}})

	args := []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "TestDelExInvalidExpression"},
		{Typ: common.BULK_TYPE, Bulk: "INVALID"},
		{Typ: common.BULK_TYPE, Bulk: "value1"}}
	result := Execute("DELEX", args)
	if result.Typ != common.ERROR_TYPE || result.Str != "ERR invalid expression" {
		t.Errorf("Expected 'ERR invalid expression', got %v", result)
	}
}
