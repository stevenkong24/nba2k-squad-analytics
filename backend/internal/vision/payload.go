package vision

import "fmt"

// BuildPayload is what an Attribute Upgrades screen shows. Attributes are keyed as in the request.
type BuildPayload struct {
	Gamertag   Field[string]         `json:"gamertag"`
	Name       Field[string]         `json:"name"`
	Position   Field[string]         `json:"position"`
	HeightIn   Field[int]            `json:"height_in"`
	WeightLb   Field[int]            `json:"weight_lb"`
	WingspanIn Field[int]            `json:"wingspan_in"`
	Overall    Field[int]            `json:"overall"`
	Attributes map[string]Field[int] `json:"attributes"`
	Notes      []string              `json:"notes,omitempty"` // why something could not be read
}

// GamePayload is what Game Stats screens show, with teams from top to bottom.
type GamePayload struct {
	Teams []Team   `json:"teams"`
	Notes []string `json:"notes,omitempty"`
}

// The values of Team.Side.
const (
	Ours     = "ours"
	Opponent = "opponent"
)

// Team is one table of a box score. Players are in the order shown.
type Team struct {
	Side    Field[string] `json:"side"`
	Players []Row         `json:"players"`
	Total   Row           `json:"total"`
}

// Row is one line of a box score.
type Row struct {
	Gamertag Field[string] `json:"gamertag"` // always unread in a total
	Grade    Field[string] `json:"grade"`
	Pts      Field[int]    `json:"pts"`
	Reb      Field[int]    `json:"reb"`
	Ast      Field[int]    `json:"ast"`
	Stl      Field[int]    `json:"stl"`
	Blk      Field[int]    `json:"blk"`
	Pf       Field[int]    `json:"pf"`
	Tov      Field[int]    `json:"tov"`
	Fgm      Field[int]    `json:"fgm"`
	Fga      Field[int]    `json:"fga"`
	Tpm      Field[int]    `json:"tpm"`
	Tpa      Field[int]    `json:"tpa"`
	Ftm      Field[int]    `json:"ftm"`
	Fta      Field[int]    `json:"fta"`
}

// Check reports whether a payload fits its kind.
func Check(kind Kind, payload []byte) error {
	var err error
	switch kind {
	case Build:
		_, err = Decode[BuildPayload](payload)
	case Game:
		_, err = Decode[GamePayload](payload)
	default:
		err = fmt.Errorf("unknown kind %q", kind)
	}
	return err
}
