package ingestion

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// Severity says whether a finding prevents confirmation.
type Severity string

// The severities. A person may accept a warning.
const (
	Blocking Severity = "blocking"
	Warning  Severity = "warning"
)

// Finding is a problem with one extracted value.
type Finding struct {
	fault.Field
	Severity Severity `json:"severity"`
}

// buildFindings checks an extracted build by the rules for saving one, and points out what was not read.
func buildFindings(p vision.BuildPayload, defs []db.AttributeDefinition) []Finding {
	out := []Finding{}
	ratings := map[string]*int32{}
	for key, f := range p.Attributes {
		ratings[key] = toInt32(f.Value)
	}
	for _, f := range builds.CheckExtracted(builds.Details{
		Position:   builds.Optional[string]{Set: true, Value: p.Position.Value},
		HeightIn:   builds.Optional[int32]{Set: true, Value: toInt32(p.HeightIn.Value)},
		WeightLb:   builds.Optional[int32]{Set: true, Value: toInt32(p.WeightLb.Value)},
		WingspanIn: builds.Optional[int32]{Set: true, Value: toInt32(p.WingspanIn.Value)},
		Overall:    builds.Optional[int32]{Set: true, Value: toInt32(p.Overall.Value)},
		Attributes: builds.Optional[map[string]*int32]{Set: true, Value: &ratings},
	}, defs) {
		out = append(out, Finding{f, Blocking})
	}

	for _, c := range p.Conflicts {
		message := fmt.Sprintf("The screenshots disagree: %s", strings.Join(c.Values, ", "))
		out = append(out, Finding{fault.Field{Field: c.Field, Code: "conflict", Message: message}, Warning})
	}
	unread := func(field string, value *int) {
		explained := slices.ContainsFunc(out, func(f Finding) bool { return f.Field.Field == field })
		if value == nil && !explained {
			out = append(out, Finding{fault.Field{Field: field, Code: "unread", Message: "Could not be read"}, Warning})
		}
	}
	unread("height_in", p.HeightIn.Value)
	unread("weight_lb", p.WeightLb.Value)
	unread("wingspan_in", p.WingspanIn.Value)
	unread("overall", p.Overall.Value)
	for _, d := range defs {
		unread("attributes."+d.Key, p.Attributes[d.Key].Value)
	}
	return out
}

// toInt32 keeps a number that is far out of range out of range, instead of letting it wrap around.
func toInt32(n *int) *int32 {
	if n == nil {
		return nil
	}
	v := int32(min(max(*n, math.MinInt32), math.MaxInt32))
	return &v
}
