package strings

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/divy-sh/animus/common"
	"github.com/divy-sh/animus/store"
)

// public functions
func Append(key, value string) int64 {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		store.Set(key, value)
		return int64(len(value))
	}
	val += value
	store.Set(key, val)
	return int64(len(val))
}

func Decr(key string) error {
	return DecrBy(key, "1")
}

func DecrBy(key, value string) error {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	decrVal, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return errors.New("ERR invalid decrement value")
	}
	val, ok := store.Get[string, string](key)
	if !ok {
		store.Set(key, fmt.Sprint(-decrVal))
		return nil
	}
	intVal, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return errors.New("ERR value is not an integer or out of range")
	}
	result, overflow := checkedSubInt64(intVal, decrVal)
	if overflow {
		return errors.New("ERR increment or decrement would overflow")
	}
	store.Set(key, fmt.Sprint(result))
	return nil
}

func DelEx(key, expression, value string) error {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	stringVal, ok := store.Get[string, string](key)
	if !ok {
		return errors.New(common.ERR_STRING_NOT_FOUND)
	}

	switch strings.ToUpper(expression) {
	case "":
		store.Delete(key)
	case "IFEQ":
		if stringVal == value {
			store.Delete(key)
		} else {
			return errors.New("ERR condition not met")
		}
	case "IFNE":
		if stringVal != value {
			store.Delete(key)
		} else {
			return errors.New("ERR condition not met")
		}
	case "IFDEQ":
		if Digest(stringVal) == value {
			store.Delete(key)
		} else {
			return errors.New("ERR condition not met")
		}
	case "IFDNE":
		if Digest(stringVal) != value {
			store.Delete(key)
		} else {
			return errors.New("ERR condition not met")
		}
	default:
		return errors.New("ERR invalid expression")
	}
	return nil
}

// Digest returns the hex-encoded SHA-256 hash digest of value.
// It is used to compare string values without needing to compare
// the full string content, e.g. for DelEx's IFDEQ/IFDNE conditions.
func Digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func Get(key string) (string, error) {
	store.RLockKeys(key)
	defer store.RUnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}
	return val, nil
}

func GetDel(key string) (string, error) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}
	store.Delete(key)
	return val, nil
}

func GetEx(key string, options ...string) (string, error) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}
	if len(options) == 0 {
		return val, nil
	}
	if len(options) != 1 {
		return "", errors.New("ERR syntax error")
	}

	upper := strings.ToUpper(options[0])
	if upper == "PERSIST" {
		store.Set(key, val)
		return val, nil
	}
	if n, err := strconv.ParseInt(options[0], 10, 64); err == nil {
		store.SetWithTTL(key, val, n)
		return val, nil
	}
	return "", errors.New("ERR invalid expire time")
}

// SetExOptions applies one of Redis GETEX's expiration forms.
func SetExOptions(key string, options []string) (string, error) {
	if len(options) == 1 {
		return GetEx(key, options[0])
	}
	if len(options) != 2 {
		return "", errors.New("ERR syntax error")
	}
	kind := strings.ToUpper(options[0])
	n, err := strconv.ParseInt(options[1], 10, 64)
	if err != nil || n <= 0 {
		return "", errors.New("ERR invalid expire time")
	}
	store.LockKeys(key)
	defer store.UnlockKeys(key)
	val, ok := store.Get[string, string](key)
	if !ok {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}
	switch kind {
	case "EX":
		store.SetWithTTL(key, val, n)
	case "PX":
		store.SetWithTTLAsUnixTimeStamp(key, val, time.Now().Unix()+n/1000)
	case "EXAT":
		store.SetWithTTLAsUnixTimeStamp(key, val, n)
	case "PXAT":
		store.SetWithTTLAsUnixTimeStamp(key, val, n/1000)
	default:
		return "", errors.New("ERR syntax error")
	}
	return val, nil
}

func GetRange(key, start, end string) (string, error) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}
	startInd, err := strconv.ParseInt(start, 10, 64)
	if err != nil {
		return "", errors.New("ERR invalid start index")
	}
	endInd, err := strconv.ParseInt(end, 10, 64)
	if err != nil {
		return "", errors.New("ERR invalid end index")
	}
	length := int64(len(val))
	if startInd < 0 {
		startInd = length + startInd
	}
	if endInd < 0 {
		endInd = length + endInd
	}
	if startInd < 0 {
		startInd = 0
	}
	if endInd >= length {
		endInd = length - 1
	}
	if startInd > endInd || length == 0 {
		return "", nil
	}
	return val[startInd : endInd+1], nil
}

func GetSet(key, value string) (string, error) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}
	store.Set(key, value)
	return val, nil
}

func Incr(key string) error {
	return IncrBy(key, "1")
}

func IncrBy(key, value string) error {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	incrVal, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return errors.New("ERR invalid increment value")
	}
	val, ok := store.Get[string, string](key)
	if !ok {
		store.Set(key, value)
		return nil
	}
	intVal, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return errors.New("ERR value is not an integer or out of range")
	}
	result, overflow := checkedAddInt64(intVal, incrVal)
	if overflow {
		return errors.New("ERR increment or decrement would overflow")
	}
	store.Set(key, fmt.Sprint(result))
	return nil
}

func IncrByFloat(key, value string) error {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	incrVal, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsInf(incrVal, 0) || math.IsNaN(incrVal) {
		return errors.New("ERR invalid increment value")
	}
	val, ok := store.Get[string, string](key)
	if !ok {
		store.Set(key, value)
		return nil
	}
	floatVal, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return errors.New("ERR value is not a float or out of range")
	}
	result := floatVal + incrVal
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return errors.New("ERR increment would produce NaN or Infinity")
	}
	store.Set(key, fmt.Sprintf("%.17g", result))
	return nil
}

func Set(key, value string) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	store.Set(key, value)
}

// SetOptions implements SET's NX/XX and TTL options.
// The returned bool reports whether the key was modified.
func SetOptions(key, value string, options []string) (bool, error) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	current, exists := store.Get[string, string](key)
	_ = current

	nx, xx, keepTTL := false, false, false
	var ttlSeconds int64
	var ttlUnix int64
	hasTTL := false

	for i := 0; i < len(options); i++ {
		option := strings.ToUpper(options[i])
		switch option {
		case "NX":
			nx = true
		case "XX":
			xx = true
		case "KEEPTTL":
			keepTTL = true
		case "EX", "PX", "EXAT", "PXAT":
			if i+1 >= len(options) {
				return false, errors.New("ERR syntax error")
			}
			n, err := strconv.ParseInt(options[i+1], 10, 64)
			if err != nil || n <= 0 {
				return false, errors.New("ERR invalid expire time")
			}
			i++
			hasTTL = true
			switch option {
			case "EX":
				ttlSeconds = n
			case "PX":
				ttlSeconds = n / 1000
				if ttlSeconds == 0 {
					ttlSeconds = 1
				}
			case "EXAT":
				ttlUnix = n
			case "PXAT":
				ttlUnix = n / 1000
			}
		case "GET":
			// GET is handled by the command handler to preserve the old value.
		default:
			return false, errors.New("ERR syntax error")
		}
	}
	if nx && xx {
		return false, errors.New("ERR syntax error")
	}
	if nx && exists {
		return false, nil
	}
	if xx && !exists {
		return false, nil
	}

	if keepTTL {
		_, ttl, _ := store.GetWithTTL[string, string](key)
		if ttl >= 0 {
			store.SetWithTTLAsUnixTimeStamp(key, value, ttl)
		} else {
			store.Set(key, value)
		}
	} else if ttlUnix > 0 {
		store.SetWithTTLAsUnixTimeStamp(key, value, ttlUnix)
	} else if hasTTL {
		if len(options) > 0 {
			store.SetWithTTL(key, value, ttlSeconds)
		}
	} else {
		store.Set(key, value)
	}
	return true, nil
}

func PSetEx(key, value string, milliseconds int64) error {
	if milliseconds <= 0 {
		return errors.New("ERR invalid expire time")
	}
	store.LockKeys(key)
	defer store.UnlockKeys(key)
	store.SetWithTTL(key, value, milliseconds/1000)
	if milliseconds/1000 == 0 {
		store.SetWithTTLAsUnixTimeStamp(key, value, time.Now().Unix())
	}
	return nil
}

func SetNx(key, value string) (bool, error) {
	store.LockKeys(key)
	defer store.UnlockKeys(key)
	if _, ok := store.Get[string, string](key); ok {
		return false, nil
	}
	store.Set(key, value)
	return true, nil
}

func MSetNx(kvPairs *map[string]string) bool {
	keys := make([]string, 0, len(*kvPairs))
	for key := range *kvPairs {
		keys = append(keys, key)
	}
	store.LockKeys(keys...)
	defer store.UnlockKeys(keys...)
	for key := range *kvPairs {
		if _, ok := store.Get[string, string](key); ok {
			return false
		}
	}
	for key, value := range *kvPairs {
		store.Set(key, value)
	}
	return true
}

func SetEx(key, value, seconds string) error {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	secs, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return errors.New(common.ERR_INVALID_TIME_SECONDS)
	}
	store.SetWithTTL(key, value, secs)
	return nil
}

func SetRange(key, offsetStr, value string) error {
	store.LockKeys(key)
	defer store.UnlockKeys(key)

	offset, err := strconv.ParseInt(offsetStr, 10, 64)
	if err != nil || offset < 0 {
		return errors.New(common.ERR_OUT_OF_RANGE)
	}
	currentVal, ok := store.Get[string, string](key)
	if !ok {
		currentVal = ""
	}
	if int64(len(currentVal)) < offset {
		currentVal = currentVal + strings.Repeat("\x00", int(offset)-len(currentVal))
	}
	newVal := currentVal[:offset] + value
	if int64(len(currentVal)) > offset+int64(len(value)) {
		newVal += currentVal[offset+int64(len(value)):]
	}
	store.Set(key, newVal)
	return nil
}

func Lcs(key1 string, key2 string, commands []string) (string, error) {
	store.RLockKeys(key1, key2)
	val1, ok1 := store.Get[string, string](key1)
	val2, ok2 := store.Get[string, string](key2)
	store.RUnlockKeys(key1, key2)

	if !ok1 || !ok2 {
		return "", errors.New(common.ERR_STRING_NOT_FOUND)
	}

	lcs, lcsLen := findLcs(val1, val2)
	if len(commands) == 1 && strings.ToUpper(commands[0]) == "LEN" {
		return fmt.Sprint(lcsLen), nil
	}
	return lcs, nil
}

func MGet(keys *[]string) *[]string {
	store.RLockKeys(*keys...)
	defer store.RUnlockKeys(*keys...)

	values := make([]string, len(*keys))
	for i, key := range *keys {
		val, ok := store.Get[string, string](key)
		if !ok {
			values[i] = ""
		} else {
			values[i] = val
		}
	}
	return &values
}

func MSet(kvPairs *map[string]string) {
	keys := make([]string, 0, len(*kvPairs))
	for k := range *kvPairs {
		keys = append(keys, k)
	}
	store.LockKeys(keys...)
	defer store.UnlockKeys(keys...)

	for key, val := range *kvPairs {
		store.Set(key, val)
	}
}

/* PRIVATE FUNCTIONS */

func findLcs(str1, str2 string) (string, int) {
	m, n := len(str1), len(str2)
	if m < n {
		str1, str2 = str2, str1
		m, n = n, m
	}

	prev := make([]int, n+1)
	curr := make([]int, n+1)

	for i := range m {
		for j := range n {
			if str1[i] == str2[j] {
				curr[j+1] = prev[j] + 1
			} else {
				curr[j+1] = max(curr[j], prev[j+1])
			}
		}
		prev, curr = curr, prev
	}

	lcsLen := prev[n]
	lcs := make([]byte, lcsLen)
	i, j, k := m, n, lcsLen

	for i > 0 && j > 0 {
		if str1[i-1] == str2[j-1] {
			k--
			lcs[k] = str1[i-1]
			i--
			j--
		} else if prev[j] > prev[j-1] {
			i--
		} else {
			j--
		}
	}
	return string(lcs), lcsLen
}

func checkedAddInt64(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, true
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, true
	}
	return a + b, false
}

func checkedSubInt64(a, b int64) (int64, bool) {
	if b > 0 && a < math.MinInt64+b {
		return 0, true
	}
	if b < 0 && a > math.MaxInt64+b {
		return 0, true
	}
	return a - b, false
}

func StrLen(key string) (int64, error) {
	store.RLockKeys(key)
	defer store.RUnlockKeys(key)

	val, ok := store.Get[string, string](key)
	if !ok {
		return 0, errors.New(common.ERR_STRING_NOT_FOUND)
	}
	return int64(len(val)), nil
}
