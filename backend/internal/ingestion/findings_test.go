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
	position := "SG"
	num := func(n int) vision.Field[int] { return vision.Field[int]{Value: &n, Confidence: vision.High} }
	for name, tc := range map[string]struct {
		change func(*vision.BuildPayload)
		want   string
	}{
		"complete":        {func(*vision.BuildPayload) {}, ""},
		"limits":          {func(p *vision.BuildPayload) { p.Attributes["steal"], p.Attributes["block"] = num(25), num(99) }, ""},
		"unread rating":   {func(p *vision.BuildPayload) { p.Attributes["steal"] = vision.Field[int]{} }, "warning attributes.steal unread"},
		"rating left out": {func(p *vision.BuildPayload) { delete(p.Attributes, "block") }, "warning attributes.block unread"},
		"unread weight":   {func(p *vision.BuildPayload) { p.WeightLb.Value = nil }, "warning weight_lb unread"},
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
		p := vision.BuildPayload{Position: vision.Field[string]{Value: &position}, HeightIn: num(79), WeightLb: num(190),
			WingspanIn: num(84), Overall: num(90), Attributes: map[string]vision.Field[int]{"steal": num(80), "block": num(70)}}
		tc.change(&p)
		var got []string
		for _, f := range buildFindings(p, defs) {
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
