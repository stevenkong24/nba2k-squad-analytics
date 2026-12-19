package builds

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

func TestApply(t *testing.T) {
	t.Parallel()
	defs := []db.AttributeDefinition{{Key: "steal", MinValue: 25, MaxValue: 99}, {Key: "block", MinValue: 25, MaxValue: 99}}
	height, steal := int16(79), int16(93)
	for in, want := range map[string]string{
		`{}`:                 "", // nothing sent, nothing changes
		`{"height_in":null}`: "",
		`{"height_in":47,"wingspan_in":109,"weight_lb":79,"overall":100}`: "height_in,weight_lb,wingspan_in,overall",
		`{"height_in":48,"wingspan_in":108,"weight_lb":450,"overall":0}`:  "",
		`{"nickname":"  "}`:                                     "nickname",
		`{"position":"pg"}`:                                     "position",
		`{"attributes":null}`:                                   "",
		`{"attributes":{"steal":25,"block":99}}`:                "",
		`{"attributes":{"steal":24,"block":100}}`:               "attributes.steal,attributes.block",
		`{"attributes":{"zeal":null,"charm":50,"steal":70000}}`: "attributes.steal,attributes.charm,attributes.zeal",
	} {
		var d Details
		if err := json.Unmarshal([]byte(in), &d); err != nil {
			t.Fatal(err)
		}
		b := Build{Nickname: "Sniper", Position: "SG", HeightIn: &height, Attributes: map[string]*int16{"steal": &steal, "block": nil}}
		var got []string
		for _, f := range b.apply(d, defs) {
			got = append(got, f.Field)
		}
		if strings.Join(got, ",") != want {
			t.Errorf("%s: want errors on %q, got %q", in, want, got)
		}
		if in == `{}` && (b.HeightIn == nil || *b.HeightIn != 79 || b.Attributes["steal"] == nil) {
			t.Errorf("an empty edit changed %+v", b)
		}
		if in == `{"height_in":null}` && b.HeightIn != nil {
			t.Error("null did not make the height unknown")
		}
		if in == `{"attributes":null}` && (len(b.Attributes) != 2 || b.Attributes["steal"] != nil) {
			t.Errorf("null attributes left %v", b.Attributes)
		}
	}
}
