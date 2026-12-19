package ingestion

import (
	"math"
	"strings"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

func TestBuildFindings(t *testing.T) {
	t.Parallel()
	defs := []db.AttributeDefinition{{Key: "steal", MinValue: 25, MaxValue: 99}, {Key: "block", MinValue: 25, MaxValue: 99}}
	position, nickname := "SG", "Sniper"
	num := func(n int) vision.Field[int] { return vision.Field[int]{Value: &n, Confidence: vision.High} }
	for name, tc := range map[string]struct {
		change func(*vision.BuildPayload)
		want   string
	}{
		"complete":        {func(*vision.BuildPayload) {}, ""},
		"limits":          {func(p *vision.BuildPayload) { p.Attributes["steal"], p.Attributes["block"] = num(25), num(99) }, ""},
		"no nickname":     {func(p *vision.BuildPayload) { p.Name.Value = nil }, "blocking nickname required"},
		"unread rating":   {func(p *vision.BuildPayload) { p.Attributes["steal"] = vision.Field[int]{} }, "warning attributes.steal missing"},
		"rating left out": {func(p *vision.BuildPayload) { delete(p.Attributes, "block") }, "warning attributes.block missing"},
		"unread weight":   {func(p *vision.BuildPayload) { p.WeightLb.Value = nil }, "warning weight_lb missing"},
		"unread position": {func(p *vision.BuildPayload) { p.Position.Value = nil }, "blocking position unknown_position"},
		"rating too high": {func(p *vision.BuildPayload) { p.Attributes["steal"] = num(100) }, "blocking attributes.steal out_of_range"},
		"height too low":  {func(p *vision.BuildPayload) { p.HeightIn = num(7) }, "blocking height_in out_of_range"},
		"wraps around":    {func(p *vision.BuildPayload) { p.Overall = num(math.MaxUint32 + 51) }, "blocking overall out_of_range"},
		"unknown label":   {func(p *vision.BuildPayload) { p.Attributes["charm"] = num(50) }, "blocking attributes.charm unknown_attribute"},
		"conflict": {func(p *vision.BuildPayload) {
			p.Attributes["steal"] = vision.Field[int]{}
			p.Conflicts = []vision.Conflict{{Field: "attributes.steal", Values: []string{"83", "85"}}}
		}, "warning attributes.steal conflict"},
	} {
		p := vision.BuildPayload{Name: vision.Field[string]{Value: &nickname},
			Position: vision.Field[string]{Value: &position}, HeightIn: num(79), WeightLb: num(190),
			WingspanIn: num(84), Overall: num(90), Attributes: map[string]vision.Field[int]{"steal": num(80), "block": num(70)}}
		tc.change(&p)
		var got []string
		draft := draftOf(p)
		draft.PlayerID.Valid = true
		for _, f := range buildFindings(draft, p.Conflicts, defs) {
			got = append(got, string(f.Severity)+" "+f.Field.Field+" "+f.Code)
			if f.Message == "" {
				t.Errorf("%s: no message", name)
			}
		}
		if strings.Join(got, ",") != tc.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestFillingInAValueSettlesAConflict(t *testing.T) {
	t.Parallel()
	defs := []db.AttributeDefinition{{Key: "steal", MinValue: 25, MaxValue: 99}}
	conflicts := []vision.Conflict{{Field: "gamertag"}, {Field: "name"}, {Field: "attributes.steal"}}
	count := func(d BuildDraft) (n int) {
		for _, f := range buildFindings(d, conflicts, defs) {
			if f.Code == "conflict" {
				n++
			}
		}
		return n
	}
	if n := count(BuildDraft{}); n != 3 {
		t.Errorf("an empty draft has %d conflicts", n)
	}
	steal, nickname := int32(83), "Sniper"
	filled := BuildDraft{Nickname: &nickname, Attributes: map[string]*int32{"steal": &steal}}
	filled.PlayerID.Valid = true
	if n := count(filled); n != 0 {
		t.Errorf("a filled draft has %d conflicts", n)
	}
}
