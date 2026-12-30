package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// MaxAnswerRows is the number of distinct three-digit IDs available
// in each finding, draft, and code reference schema.
const MaxAnswerRows = 1000

// ReadAnswer reads one bounded answer from a file or stdin. Each command
// checks its own rubric versions and record schema. An omitted rubric and a
// bare array are valid. An explicit rubric must have a value.
func ReadAnswer(r io.Reader, field, label string) ([]json.RawMessage, string, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxAnswerBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > MaxAnswerBytes {
		return nil, "", fmt.Errorf("answer exceeds %d bytes: refusing to ingest", MaxAnswerBytes)
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, "", fmt.Errorf("empty answer: expected a JSON object or array of %s", label)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var rows []json.RawMessage
	if data[0] == '[' {
		rows, err := readAnswerArray(dec, data)
		if err != nil {
			return nil, "", fmt.Errorf("parse %s array: %w", label, err)
		}
		if len(bytes.TrimSpace(data[dec.InputOffset():])) != 0 {
			return nil, "", fmt.Errorf("parse %s array: unexpected trailing data", label)
		}
		return rows, "", nil
	}
	if data[0] != '{' {
		return nil, "", fmt.Errorf("expected a JSON object or array of %s", label)
	}

	// Read keys in order. Unmarshaling directly into a struct silently
	// discards an earlier array or rubric when the answer repeats a key.
	if _, err := dec.Token(); err != nil {
		return nil, "", fmt.Errorf("parse answer: %w", err)
	}
	var rubric string
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, "", fmt.Errorf("parse answer: %w", err)
		}
		key, ok := token.(string)
		if !ok {
			return nil, "", fmt.Errorf("parse answer: expected a field name")
		}
		switch {
		case strings.EqualFold(key, "rubric"):
			if rubric != "" {
				return nil, "", fmt.Errorf("parse answer: duplicate rubric")
			}
			if err := dec.Decode(&rubric); err != nil || rubric == "" {
				return nil, "", fmt.Errorf("parse answer: rubric must be a non-empty string")
			}
		case strings.EqualFold(key, field):
			if rows != nil {
				return nil, "", fmt.Errorf("parse answer: duplicate %q array", field)
			}
			rows, err = readAnswerArray(dec, data)
			if err != nil {
				return nil, "", fmt.Errorf("parse %s array: %w", label, err)
			}
			if rows == nil {
				return nil, "", fmt.Errorf("answer object has no %q array", field)
			}
		default:
			// Allow extra envelope metadata, as before.
			var extra answerSize
			if err := dec.Decode(&extra); err != nil {
				return nil, "", fmt.Errorf("parse answer: %w", err)
			}
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil, "", fmt.Errorf("parse answer: %w", err)
	}
	if len(bytes.TrimSpace(data[dec.InputOffset():])) != 0 {
		return nil, "", fmt.Errorf("parse answer: expected a single JSON object, found trailing data")
	}
	if rows == nil {
		return nil, "", fmt.Errorf("answer object has no %q array", field)
	}
	return rows, rubric, nil
}

// Decode one record at a time so the decoder only buffers the largest
// record, rather than a further copy of the entire array.
func readAnswerArray(dec *json.Decoder, data []byte) ([]json.RawMessage, error) {
	open, err := dec.Token()
	if err != nil || open == nil {
		return nil, err
	}
	if open != json.Delim('[') {
		return nil, fmt.Errorf("expected a JSON array")
	}
	rows := make([]json.RawMessage, 0)
	var size answerSize
	for dec.More() {
		if len(rows) == MaxAnswerRows {
			return nil, fmt.Errorf("too many records, exceeding the limit of %d", MaxAnswerRows)
		}
		if err := dec.Decode(&size); err != nil {
			return nil, err
		}
		// The decoder may reuse its buffer. Slice the owned input instead.
		// A full slice keeps an append from overwriting a neighboring row.
		end := int(dec.InputOffset())
		rows = append(rows, data[end-int(size):end:end])
	}
	_, err = dec.Token()
	return rows, err
}

// The decoder supplies one validated value without surrounding whitespace.
type answerSize int

func (s *answerSize) UnmarshalJSON(data []byte) error {
	*s = answerSize(len(data))
	return nil
}

// A zero-size element keeps counting independent of list length. Reject
// containers here, before the subsequent duplicate-key pass. Null, like
// an empty string, is rejected by the field's semantic validation.
type countedString struct{}

func (*countedString) UnmarshalJSON(data []byte) error {
	if data[0] != '"' && data[0] != 'n' {
		return fmt.Errorf("expected a string in the list")
	}
	return nil
}

// AnswerStrings limits a list inside a model answer. A rejected list
// retains its count so other fields in the same record can still be checked.
type AnswerStrings struct {
	Limit     int
	Values    []string
	OverLimit int
}

func (s *AnswerStrings) UnmarshalJSON(data []byte) error {
	s.Values, s.OverLimit = nil, 0
	// Commas inside strings can only overestimate the count. For a
	// potentially large list, count actual elements using a zero-size type.
	if commas := bytes.Count(data, []byte(",")); commas >= s.Limit {
		var items []countedString
		if err := json.Unmarshal(data, &items); err != nil {
			return err
		}
		if len(items) > s.Limit {
			s.OverLimit = len(items)
			return nil
		}
	} else if commas > 0 && data[0] == '[' {
		// Reserve at most Limit slots for ordinary multi-item lists.
		s.Values = make([]string, 0, commas+1)
	}
	return json.Unmarshal(data, &s.Values)
}

// DecodeAnswerRecord reads one element from ReadAnswer. Decode into the
// closed schema first to bound the nesting and set of possible fields.
// Check repeated keys separately because encoding/json keeps the last
// value even with DisallowUnknownFields enabled.
func DecodeAnswerRecord(raw json.RawMessage, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return checkAnswerKeys(json.NewDecoder(bytes.NewReader(raw)))
}

func checkAnswerKeys(dec *json.Decoder) error {
	token, err := dec.Token()
	open, container := token.(json.Delim)
	if err != nil || !container {
		return err
	}
	keys := make([]string, 0, 10)
	var value answerValue
	for dec.More() {
		if open == '{' {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name := key.(string) // keys in a decoded object are strings
			for _, prior := range keys {
				if strings.EqualFold(prior, name) {
					return fmt.Errorf("duplicate field %q", name)
				}
			}
			keys = append(keys, name)
		}
		if err := dec.Decode(&value); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

// A scalar or a list of steps/evidence IDs cannot have duplicate keys.
// Let encoding/json skip those values without allocating a token for each
// string. Inspect nested objects, including objects inside arrays.
type answerValue struct{}

func (*answerValue) UnmarshalJSON(raw []byte) error {
	if raw[0] == '{' || (raw[0] == '[' && bytes.IndexByte(raw, '{') >= 0) {
		return checkAnswerKeys(json.NewDecoder(bytes.NewReader(raw)))
	}
	return nil
}
