package outfmt

import (
	"encoding/json"
	"errors"
	"io"
)

type Mode int

const (
	Human Mode = iota
	JSON
	Plain
)

func FromFlags(jsonOut, plainOut bool) (Mode, error) {
	if jsonOut && plainOut {
		return Human, errors.New("--json and --plain are mutually exclusive")
	}
	if jsonOut {
		return JSON, nil
	}
	if plainOut {
		return Plain, nil
	}
	return Human, nil
}

func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
