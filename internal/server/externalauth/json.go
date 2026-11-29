// 职责: Decode bounded protocol objects with exact keys and unambiguous values.
// 关联文件:
//   internal/server/externalauth/provider.go
//   internal/server/api/external_auth.go

package externalauth

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"strconv"
	"unicode/utf8"
)

var ErrInvalidJSON = errors.New("invalid external authentication JSON")

func JSONContentType(values []string) bool {
	if len(values) != 1 {
		return false
	}
	t, _, err := mime.ParseMediaType(values[0])
	return err == nil && t == "application/json"
}

func ReadObject(r io.Reader) (map[string]json.RawMessage, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxBody+1))
	if err != nil || len(raw) > MaxBody || !utf8.Valid(raw) || !validEscapedUnicode(raw) {
		return nil, ErrInvalidJSON
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	return readObject(dec)
}

func readObject(dec *json.Decoder) (map[string]json.RawMessage, error) {
	token, err := dec.Token()
	if err != nil || token != json.Delim('{') {
		return nil, ErrInvalidJSON
	}
	fields := make(map[string]json.RawMessage)
	for dec.More() {
		key, err := dec.Token()
		name, ok := key.(string)
		if err != nil || !ok || fields[name] != nil {
			return nil, ErrInvalidJSON
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, ErrInvalidJSON
		}
		fields[name] = value
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') {
		return nil, ErrInvalidJSON
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, ErrInvalidJSON
	}
	return fields, nil
}

// encoding/json replaces unpaired UTF-16 surrogate escapes with U+FFFD. Reject
// them before decoding so malformed identities cannot alias a real subject.
func validEscapedUnicode(raw []byte) bool {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if i >= len(raw) || raw[i] != 'u' {
			continue
		}
		if i+4 >= len(raw) {
			return false
		}
		v, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		if err != nil || v >= 0xdc00 && v <= 0xdfff {
			return false
		}
		i += 4
		if v >= 0xd800 && v <= 0xdbff {
			if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return false
			}
			lo, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if err != nil || lo < 0xdc00 || lo > 0xdfff {
				return false
			}
			i += 6
		}
	}
	return true
}

func Field(fields map[string]json.RawMessage, key string, dst any, required bool) bool {
	raw, present := fields[key]
	if !present {
		return !required
	}
	return !bytes.Equal(raw, []byte("null")) && json.Unmarshal(raw, dst) == nil
}
