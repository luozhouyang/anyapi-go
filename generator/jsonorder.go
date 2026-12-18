package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// orderedMap keeps JSON object key order. The upstream OpenAPI specification is authored
// with stable property ordering and generated Go struct fields should follow it.
type orderedMap struct {
	Keys   []string
	Values map[string]any
}

func (m *orderedMap) Get(key string) (any, bool) {
	if m == nil {
		return nil, false
	}
	v, ok := m.Values[key]
	return v, ok
}

func (m *orderedMap) Map(key string) *orderedMap {
	v, ok := m.Get(key)
	if !ok {
		return nil
	}
	out, _ := v.(*orderedMap)
	return out
}

func (m *orderedMap) String(key string) (string, bool) {
	v, ok := m.Get(key)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func parseJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	value, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if tok, err := dec.Token(); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("unexpected trailing JSON token %v", tok)
	}
	return value, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			m := &orderedMap{Values: make(map[string]any)}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("object key is not a string: %v", keyTok)
				}
				value, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				if _, exists := m.Values[key]; !exists {
					m.Keys = append(m.Keys, key)
				}
				m.Values[key] = value
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if end != json.Delim('}') {
				return nil, fmt.Errorf("expected end of object, got %v", end)
			}
			return m, nil
		case '[':
			values := make([]any, 0)
			for dec.More() {
				value, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				values = append(values, value)
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if end != json.Delim(']') {
				return nil, fmt.Errorf("expected end of array, got %v", end)
			}
			return values, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter %v", t)
		}
	case json.Number, float64, string, bool, nil:
		return tok, nil
	default:
		return nil, fmt.Errorf("unexpected JSON token %v", tok)
	}
}

// plain converts ordered maps into ordinary maps/slices for JSON marshaling or inspection.
func plain(value any) any {
	switch v := value.(type) {
	case *orderedMap:
		out := make(map[string]any, len(v.Keys))
		for _, key := range v.Keys {
			out[key] = plain(v.Values[key])
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = plain(item)
		}
		return out
	default:
		return v
	}
}

func asMap(value any) *orderedMap {
	m, _ := value.(*orderedMap)
	return m
}

func asSlice(value any) []any {
	s, _ := value.([]any)
	return s
}

func asFloat(value any) (float64, bool) {
	switch n := value.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
