// Package vision turns screenshots into untrusted structured data. It knows nothing about players or games.
package vision

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Kind is what a set of screenshots shows.
type Kind string

// The supported kinds of screenshot.
const (
	Build Kind = "build"
	Game  Kind = "game"
)

// Image is one original screenshot.
type Image struct {
	MIMEType string
	Data     []byte
}

// Request asks for everything visible in the images, which all belong to one build or one game.
type Request struct {
	Kind          Kind
	Images        []Image
	AttributeKeys []string // the edition's attributes; used for builds
}

// Response is one finished extraction. Nothing in it has been verified.
type Response struct {
	Raw           json.RawMessage // exactly what the provider returned
	Payload       json.RawMessage // normalised; read it with Decode
	Provider      string
	Model         string
	PromptVersion string
}

// Extractor reads screenshots. Implementations must return when ctx ends. With an error, the response still names the
// provider and carries any raw output.
type Extractor interface {
	Extract(ctx context.Context, req Request) (Response, error)
}

// ErrTemporary marks a failure that may succeed on another attempt. Wrap it; any other error is permanent.
var ErrTemporary = errors.New("temporary vision failure")

// IsTemporary reports whether a failed extraction is worth another attempt.
func IsTemporary(err error) bool {
	return errors.Is(err, ErrTemporary) || errors.Is(err, context.DeadlineExceeded)
}

// New returns the extractor that the configuration names.
func New(provider string) (Extractor, error) {
	if name, scenario, _ := strings.Cut(provider, ":"); name == "fake" {
		return newFake(scenario)
	}
	if provider == "local" {
		return newLocal()
	}
	return nil, fmt.Errorf("unknown vision provider %q", provider)
}

// Confidence is the provider's own hint for the reviewer. It is not a probability.
type Confidence string

// The confidence levels.
const (
	High   Confidence = "high"
	Medium Confidence = "medium"
	Low    Confidence = "low"
)

// Field is one extracted value. A nil Value means it was not visible or not readable, which is never zero.
type Field[T any] struct {
	Value      *T         `json:"value"`
	Confidence Confidence `json:"confidence"`
}

// UnmarshalJSON requires both keys, so a provider cannot leave out a value without saying so.
func (f *Field[T]) UnmarshalJSON(b []byte) error {
	var raw struct {
		Value      json.RawMessage `json:"value"`
		Confidence Confidence      `json:"confidence"`
	}
	if err := strict(b, &raw); err != nil {
		return err
	}
	if raw.Value == nil {
		return errors.New("value is missing")
	}
	switch raw.Confidence {
	case High, Medium, Low:
	default:
		return fmt.Errorf("unknown confidence %q", raw.Confidence)
	}
	f.Confidence = raw.Confidence
	return json.Unmarshal(raw.Value, &f.Value)
}

// Decode reads a payload into T. Output that does not fit is temporary, because a model may do better next time.
func Decode[T any](payload []byte) (T, error) {
	var v T
	if err := strict(payload, &v); err != nil {
		return v, fmt.Errorf("%w: malformed payload: %w", ErrTemporary, err)
	}
	return v, nil
}

func strict(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("unexpected data after the JSON value")
	}
	return nil
}
