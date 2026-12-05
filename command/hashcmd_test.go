package command

import (
	"testing"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/resp"
)

func TestHsetAndHGet(t *testing.T) {
	input := []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "key",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "value",
		},
	}
	result := Execute("HSET", input)
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected success but got type: %s, value: %s", result.Typ, result.Str)
	}
	result = Execute("HGET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "key",
		},
	})
	if result.Typ != common.BULK_TYPE || result.Bulk != "value" {
		t.Errorf("Expected success but got type: %s, value: %s", result.Typ, result.Str)
	}
}

func TestHGetWithoutHset(t *testing.T) {
	result := Execute("HGET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "not_set",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "not_set",
		},
	})
	expected := common.ERR_HASH_NOT_FOUND
	if result.Typ != "error" || result.Str != expected {
		t.Errorf("Expected %s, got %v", expected, result)
	}
}

func TestHsetInvalidCommandSize(t *testing.T) {
	input := []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "key",
		},
	}
	result := Execute("HSET", input)
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'Hset' command but got %v", result)
	}
}

func TestHGetInvalidCommandSize(t *testing.T) {
	result := Execute("HGET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash",
		},
	})
	if result.Typ != "error" || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'HGet' command but got %v", result)
	}
}

func Test_HExists(t *testing.T) {
	Execute("HSET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "TestHExists",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "TestHExists",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "value",
		},
	})
	result := Execute("HEXISTS", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "TestHExists",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "TestHExists",
		},
	})
	if result.Typ != common.INTEGER_TYPE || result.Num != 1 {
		t.Errorf("Expected hash to exist, got %v", result)
	}
}

func Test_HExists_Nope(t *testing.T) {
	result := Execute("HEXISTS", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "Test_HExists_Nope",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "Test_HExists_Nope",
		},
	})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_HASH_NOT_FOUND {
		t.Errorf("Expected hash to not exist, got %v", result)
	}
}

func TestHExistsInvalidCommandSize(t *testing.T) {
	result := Execute("HEXISTS", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash",
		},
	})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'HGet' command but got %v", result)
	}
}

func Test_Hashes_HExpire_InvalidArgumentCount1(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected error: %s, got: %v", common.ERR_WRONG_ARGUMENT_COUNT, result)
	}
}

func Test_Hashes_HExpire_InvalidArgumentCount2(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected error: %s, got: %v", common.ERR_WRONG_ARGUMENT_COUNT, result)
	}
}

func Test_Hashes_HExpireNoFlagKeyWithNoExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "0"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithNoExpiry"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_STRING_NOT_FOUND, result)
	}
}

func Test_Hashes_HExpireNoFlagKeyWithExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "0"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("GET", []resp.Value{{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagKeyWithExpiry"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_STRING_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_STRING_NOT_FOUND, result)
	}
}

func Test_Hashes_HExpireNoFlagInvalidKey(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNoFlagInvalidKey"},
		{Typ: common.BULK_TYPE, Bulk: "10"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_SOURCE_KEY_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_SOURCE_KEY_NOT_FOUND, result)
	}
}

func Test_Hashes_HExpireNXKeyWithNoExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "NX"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
}

func Test_Hashes_HExpireNXKeyWithExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "NX"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_EXPIRY_TYPE {
		t.Errorf("Expected error: %s, got %v", common.ERR_EXPIRY_TYPE, result)
	}
}

func Test_Hashes_HExpireNXInvalidKey(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXInvalidKey"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "NX"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_SOURCE_KEY_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_SOURCE_KEY_NOT_FOUND, result)
	}
}

func Test_Hashes_HExpireXXKeyWithNoExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "XX"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_EXPIRY_TYPE {
		t.Errorf("Expected error: %s, got %v", common.ERR_EXPIRY_TYPE, result)
	}
}

func Test_Hashes_HExpireXXKeyWithExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireXXKeyWithExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "XX"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
}

func Test_Hashes_HExpireXXInvalidKey(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireNXInvalidKey"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "XX"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_SOURCE_KEY_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_SOURCE_KEY_NOT_FOUND, result)
	}
}

func Test_Hashes_HExpireGTKeyWithNoExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "GT"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
}

func Test_Hashes_HExpireGTKeyWithExpiryNewTimeSmaller(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "GT"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_EXPIRY_TYPE {
		t.Errorf("Expected error: %s, got %v", common.ERR_EXPIRY_TYPE, result)
	}
}

func Test_Hashes_HExpireGTKeyWithExpiryNewTimeGreater(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "200"},
		{Typ: common.BULK_TYPE, Bulk: "GT"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
}

func Test_Hashes_HExpireGTInvalidKey(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireGTInvalidKey"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "GT"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_SOURCE_KEY_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_SOURCE_KEY_NOT_FOUND, result)
	}
}

func Test_Hashes_HExpireLTKeyWithNoExpiry(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithNoExpiry"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "LT"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_EXPIRY_TYPE {
		t.Errorf("Expected error: %s, got %v", common.ERR_EXPIRY_TYPE, result)
	}
}

func Test_Hashes_HExpireLTKeyWithExpiryNewTimeSmaller(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeSmaller"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "LT"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
}

func Test_Hashes_HExpireLTKeyWithExpiryNewTimeGreater(t *testing.T) {
	Execute("HSET", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "value"}})
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "100"}})
	if result.Typ == common.ERROR_TYPE {
		t.Errorf("Expected no error, got: %s", result.Str)
	}
	result = Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTKeyWithExpiryNewTimeGreater"},
		{Typ: common.BULK_TYPE, Bulk: "200"},
		{Typ: common.BULK_TYPE, Bulk: "LT"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_EXPIRY_TYPE {
		t.Errorf("Expected error: %s, got %v", common.ERR_EXPIRY_TYPE, result)
	}
}

func Test_Hashes_HExpireLTInvalidKey(t *testing.T) {
	result := Execute("HEXPIRE", []resp.Value{
		{Typ: common.BULK_TYPE, Bulk: "Test_Hashes_HExpireLTInvalidKey"},
		{Typ: common.BULK_TYPE, Bulk: "10"},
		{Typ: common.BULK_TYPE, Bulk: "LT"}})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_SOURCE_KEY_NOT_FOUND {
		t.Errorf("Expected error: %s, got: %v", common.ERR_SOURCE_KEY_NOT_FOUND, result)
	}
}

func Test_HDel(t *testing.T) {
	Execute("HSET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash_to_delete",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "key_to_delete",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "value",
		},
	})
	result := Execute("HDEL", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash_to_delete",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "key_to_delete",
		},
	})
	if result.Typ != common.STRING_TYPE || result.Str != "OK" {
		t.Errorf("Expected success but got type: %s, value: %s", result.Typ, result.Str)
	}
	getResult := Execute("HGET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash_to_delete",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "key_to_delete",
		},
	})
	if getResult.Typ != common.ERROR_TYPE || getResult.Str != common.ERR_HASH_NOT_FOUND {
		t.Errorf("Expected hash not found error but got type: %s, value: %s", getResult.Typ, getResult.Str)
	}
}

func Test_HDel_NonExistentHash(t *testing.T) {
	result := Execute("HDEL", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "non_existent_hash",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "some_key",
		},
	})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_HASH_NOT_FOUND {
		t.Errorf("Expected hash not found error but got type: %s, value: %s", result.Typ, result.Str)
	}
}

func Test_HDel_InvalidCommandSize(t *testing.T) {
	result := Execute("HDEL", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash_only",
		},
	})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'HDel' command but got %v", result)
	}
}

func TestHGetAll(t *testing.T) {
	Execute("HSET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "myhash",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "field1",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "value1",
		},
	})
	Execute("HSET", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "myhash",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "field2",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "value2",
		},
	})

	result := Execute("HGETALL", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "myhash",
		},
	})
	if result.Typ != common.ARRAY_TYPE {
		t.Errorf("Expected ARRAY TYPE but got %s", result.Typ)
	}
	expectedFields := map[string]string{
		"field1": "value1",
		"field2": "value2",
	}
	if len(result.Array) != len(expectedFields)*2 {
		t.Errorf("Expected %d elements but got %d", len(expectedFields)*2, len(result.Array))
	}
	for i := 0; i < len(result.Array); i += 2 {
		field := result.Array[i].Bulk
		value := result.Array[i+1].Bulk
		if expectedValue, ok := expectedFields[field]; !ok || expectedValue != value {
			t.Errorf("Expected field %s to have value %s but got %s", field, expectedValue, value)
		}
	}
}

func TestHGetAll_NonExistentHash(t *testing.T) {
	result := Execute("HGETALL", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "non_existent_hash",
		},
	})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_HASH_NOT_FOUND {
		t.Errorf("Expected hash not found error but got type: %s, value: %s", result.Typ, result.Str)
	}
}

func TestHGetAll_InvalidCommandSize(t *testing.T) {
	result := Execute("HGETALL", []resp.Value{
		{
			Typ:  common.BULK_TYPE,
			Bulk: "hash1",
		},
		{
			Typ:  common.BULK_TYPE,
			Bulk: "extra_arg",
		},
	})
	if result.Typ != common.ERROR_TYPE || result.Str != common.ERR_WRONG_ARGUMENT_COUNT {
		t.Errorf("Expected ERR wrong number of arguments for 'HGetAll' command but got %v", result)
	}
}
