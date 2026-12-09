// Package patch decodes PATCH bodies. Every field has three states: absent (leave unchanged),
// explicit null (clear), or a value (set). Unknown keys are rejected.
package patch

import (
	"bytes"
	"encoding/json"
	"io"
	"sort"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

type Opt[T any] struct {
	Set bool // the client sent the key
	Val *T   // nil with Set=true means explicit null
}

// Object decodes a JSON object and rejects keys outside allowed.
func Object(r io.Reader, allowed ...string) (map[string]json.RawMessage, error) {
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r).Decode(&raw); err != nil || raw == nil {
		return nil, problem.Validation(problem.Field("body", "Send a JSON object."))
	}
	ok := make(map[string]bool, len(allowed))
	for _, k := range allowed {
		ok[k] = true
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var fields []api.FieldError
	for _, k := range keys {
		if !ok[k] {
			fields = append(fields, problem.Field("body."+k, "This field is not allowed here."))
		}
	}
	if len(fields) > 0 {
		return nil, problem.Validation(fields...)
	}
	return raw, nil
}

// Field decodes one key of a raw object into Opt[T].
func Field[T any](raw map[string]json.RawMessage, key string) (Opt[T], error) {
	v, present := raw[key]
	if !present {
		return Opt[T]{}, nil
	}
	if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		return Opt[T]{Set: true}, nil
	}
	var t T
	if err := json.Unmarshal(v, &t); err != nil {
		return Opt[T]{}, problem.Validation(problem.Field("body."+key, "This field has the wrong type."))
	}
	return Opt[T]{Set: true, Val: &t}, nil
}
