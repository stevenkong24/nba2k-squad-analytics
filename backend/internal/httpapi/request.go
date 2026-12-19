package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const (
	maxJSONBytes = 1 << 20
	defaultLimit = 25
	maxLimit     = 100
)

// decode reads exactly one JSON value and rejects fields that T does not have.
func decode[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var v T
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBytes))
	dec.DisallowUnknownFields()
	err := dec.Decode(&v)
	if err == nil {
		if _, err = dec.Token(); err == io.EOF {
			return v, nil
		} else if err == nil {
			err = errors.New("more than one JSON value")
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return v, fault.New(fault.TooLarge, "The request body is too large")
	}
	malformed := fault.New(fault.Malformed, "The request body is not valid JSON for this endpoint")
	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) {
		malformed.Fields = []fault.Field{{Field: wrongType.Field, Code: "wrong_type", Message: "Expected " + wrongType.Type.String()}}
	} else if name, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		// encoding/json has no typed error for this case.
		malformed.Fields = []fault.Field{{Field: strings.Trim(name, `"`), Code: "unknown_field", Message: "This field is not accepted"}}
	}
	return v, malformed
}

// page is the shared list query. Sort is empty when the caller did not ask for an order.
type page struct {
	Limit, Offset int32
	Sort          string
	Descending    bool
}

func parsePage(q url.Values, sortable ...string) (page, error) {
	p := page{Limit: defaultLimit}
	var bad []fault.Field
	number := func(name string, dst *int32, lowest, highest int64) {
		if !q.Has(name) {
			return
		}
		n, err := strconv.ParseInt(q.Get(name), 10, 32)
		if err != nil || n < lowest || n > highest {
			bad = append(bad, fault.Field{Field: name, Code: "out_of_range", Message: fmt.Sprintf("Must be a whole number from %d to %d", lowest, highest)})
			return
		}
		*dst = int32(n)
	}
	number("limit", &p.Limit, 1, maxLimit)
	number("offset", &p.Offset, 0, 1<<31-1)
	if q.Has("sort") {
		p.Sort, p.Descending = strings.CutPrefix(q.Get("sort"), "-")
		if !slices.Contains(sortable, p.Sort) {
			bad = append(bad, fault.Field{Field: "sort", Code: "unknown_sort", Message: "Sortable fields: " + strings.Join(sortable, ", ")})
		}
	}
	if bad != nil {
		return page{}, fault.Invalid(bad...)
	}
	return p, nil
}

// list is the envelope of every list response.
type list[T any] struct {
	Items  []T   `json:"items"`
	Total  int64 `json:"total"`
	Limit  int32 `json:"limit"`
	Offset int32 `json:"offset"`
}

func newList[T any](items []T, total int64, p page) list[T] {
	if items == nil {
		items = []T{}
	}
	return list[T]{items, total, p.Limit, p.Offset}
}

// pathID reads an ID from the path. A badly formed ID cannot exist, so it is simply not found.
func pathID(r *http.Request, name string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue(name)); err != nil {
		return id, fault.New(fault.NotFound, "No such record")
	}
	return id, nil
}

func includeArchived(r *http.Request) (bool, error) {
	v := r.URL.Query().Get("include_archived")
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fault.Invalid(fault.Field{Field: "include_archived", Code: "not_boolean", Message: "Must be true or false"})
	}
	return b, nil
}
