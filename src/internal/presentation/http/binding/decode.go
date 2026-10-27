package binding

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

const maxBodyBytes = 8 << 10

var (
	ErrInvalidJSON      = errors.New("invalid json")
	ErrUnknownField     = errors.New("unknown field")
	ErrTrailingData     = errors.New("trailing data after json value")
	ErrInvalidFieldType = errors.New("invalid field type")
	ErrBodyTooLarge     = errors.New("request body too large")
)

// StrictDecode reads one JSON value, rejects unknown fields, and caps the body at 8 KiB.
func StrictDecode[T any](r io.Reader, out *T) error {
	body, err := io.ReadAll(io.LimitReader(r, maxBodyBytes+1))
	if err != nil {
		return ErrInvalidJSON
	}
	if len(body) > maxBodyBytes {
		return ErrBodyTooLarge
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return classify(err)
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		return ErrTrailingData
	}
	return nil
}

func classify(err error) error {
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		return ErrInvalidJSON
	}
	var typ *json.UnmarshalTypeError
	if errors.As(err, &typ) {
		return ErrInvalidFieldType
	}
	if strings.Contains(err.Error(), "json: unknown field") {
		return ErrUnknownField
	}
	return ErrInvalidJSON
}
