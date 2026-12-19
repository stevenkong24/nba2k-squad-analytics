// Package fault defines the errors that domain packages return on purpose and callers may show to a user.
package fault

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Kind is the error type in an API response. docs/api-contracts.md lists them.
type Kind string

const (
	Malformed        Kind = "malformed_request"
	CrossOrigin      Kind = "cross_origin"
	NotFound         Kind = "not_found"
	RevisionConflict Kind = "revision_conflict"
	GamertagTaken    Kind = "gamertag_taken"
	NicknameTaken    Kind = "nickname_taken"
	DuplicateGame    Kind = "duplicate_game"
	InvalidState     Kind = "invalid_state"
	TooLarge         Kind = "too_large"
	UnsupportedImage Kind = "unsupported_image"
	Validation       Kind = "validation_failed"
	Unacknowledged   Kind = "unacknowledged_warnings"
)

// Field describes a problem with one input value, such as "participants[2].stats.fgm".
type Field struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error is an expected failure. Its message must be safe to show to a user.
type Error struct {
	Kind    Kind
	Message string
	Fields  []Field
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s %v", e.Kind, e.Message, e.Fields) }

// New returns an expected failure with a message for the user.
func New(kind Kind, message string) *Error { return &Error{Kind: kind, Message: message} }

// Invalid returns a validation failure for the given fields.
func Invalid(fields ...Field) *Error {
	return &Error{Kind: Validation, Message: "The request is not valid", Fields: fields}
}

// CheckText adds to bad when a required text value is blank, too long or cannot be stored.
func CheckText(bad []Field, field, value string, longest int) []Field {
	switch {
	case value == "":
		return append(bad, Field{Field: field, Code: "required", Message: "Required"})
	case utf8.RuneCountInString(value) > longest:
		return append(bad, Field{Field: field, Code: "too_long", Message: fmt.Sprintf("At most %d characters", longest)})
	case strings.ContainsRune(value, 0): // PostgreSQL text cannot hold it
		return append(bad, Field{Field: field, Code: "invalid_character", Message: "Contains an invalid character"})
	}
	return bad
}
