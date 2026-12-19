package ingestion

import (
	"math"
	"strings"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// buildFindings checks a draft by the rules for saving a build, and points out what is missing or was shown differently.
func buildFindings(d BuildDraft, conflicts []vision.Conflict, defs []db.AttributeDefinition) []fault.Finding {
	out := []fault.Finding{}
	if !d.PlayerID.Valid {
		out = append(out, fault.Block("player_id", "required", "Choose a player"))
	}
	for _, f := range builds.Check(d.details(), defs) {
		out = append(out, fault.Finding{Field: f, Severity: fault.Blocking})
	}

	type number struct {
		field string
		value *int32
	}
	numbers := []number{{"height_in", d.HeightIn}, {"weight_lb", d.WeightLb}, {"wingspan_in", d.WingspanIn}, {"overall", d.Overall}}
	for _, def := range defs {
		numbers = append(numbers, number{"attributes." + def.Key, d.Attributes[def.Key]})
	}
	// A person settles a conflict by filling in the value that it left empty.
	settled := map[string]bool{"gamertag": d.PlayerID.Valid, "name": d.Nickname != nil, "position": d.Position != nil}
	for _, n := range numbers {
		settled[n.field] = n.value != nil
	}
	explained := map[string]bool{}
	for _, c := range conflicts {
		if !settled[c.Field] {
			explained[c.Field] = true
			out = append(out, fault.Warn(c.Field, "conflict", "The screenshots disagree: "+strings.Join(c.Values, ", ")))
		}
	}
	for _, n := range numbers {
		if n.value == nil && !explained[n.field] {
			out = append(out, fault.Warn(n.field, "missing", "No value, so it will be saved as unknown"))
		}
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
