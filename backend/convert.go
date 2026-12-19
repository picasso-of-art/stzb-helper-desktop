package main

// JSON helpers for the downloaded game data, where the upstream payload mixes
// strings, numbers and arrays (e.g. distance: 3, cost: "2.5", effect: [...]).

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// anyToString renders a decoded JSON value as the text stored in the database.
// Arrays are joined with ";" (matching the values already in game_reference,
// e.g. "不可回复兵力;动摇;恐慌").
func anyToString(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case json.Number:
		return x.String()
	case []interface{}:
		parts := make([]string, 0, len(x))
		for _, item := range x {
			if s := strings.TrimSpace(anyToString(item)); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ";")
	case map[string]interface{}:
		return marshalCompact(x)
	default:
		return fmt.Sprint(x)
	}
}

// anyToInt renders a decoded JSON value as an int (0 when not numeric).
func anyToInt(v interface{}) int {
	switch x := v.(type) {
	case nil:
		return 0
	case float64:
		return int(x)
	case int:
		return x
	case int64:
		return int(x)
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return int(n)
		}
		if f, err := x.Float64(); err == nil {
			return int(f)
		}
		return 0
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0
		}
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return int(f)
		}
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// marshalCompact serialises a value without HTML escaping. It is used for the
// raw JSON kept alongside parsed payloads.
func marshalCompact(v interface{}) string {
	var sb strings.Builder
	enc := json.NewEncoder(&sb)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return ""
	}
	return strings.TrimRight(sb.String(), "\n")
}

