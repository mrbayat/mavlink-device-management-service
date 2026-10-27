package binding

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

const (
	maxBodyBytes     = 8 << 10
	MaxCertBodyBytes = 64 << 10
)

var (
	ErrInvalidJSON      = errors.New("invalid json")
	ErrUnknownField     = errors.New("unknown field")
	ErrTrailingData     = errors.New("trailing data after json value")
	ErrInvalidFieldType = errors.New("invalid field type")
	ErrBodyTooLarge     = errors.New("request body too large")
)

// StrictDecode reads one JSON value, rejects unknown fields, and caps the body at 8 KiB.
func StrictDecode[T any](r io.Reader, out *T) error {
	return StrictDecodeMax(r, out, maxBodyBytes)
}

// StrictDecodeMax is StrictDecode with a caller-chosen byte cap.
func StrictDecodeMax[T any](r io.Reader, out *T, max int) error {
	body, err := readBody(r, max)
	if err != nil {
		return err
	}
	return decodeJSON(body, out)
}

// StrictDecodeEmptyOrObject accepts an empty body or one JSON object.
func StrictDecodeEmptyOrObject[T any](r io.Reader, out *T, max int) error {
	body, err := readBody(r, max)
	if err != nil {
		return err
	}
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 {
		return nil
	}
	if trim[0] != '{' {
		return ErrInvalidJSON
	}
	return decodeJSON(body, out)
}

func readBody(r io.Reader, max int) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil {
		return nil, ErrInvalidJSON
	}
	if len(body) > max {
		return nil, ErrBodyTooLarge
	}
	return body, nil
}

func decodeJSON[T any](body []byte, out *T) error {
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
