package vision

import (
	"context"
	"testing"
)

type gamePayload struct {
	OurScore      Field[int] `json:"our_score"`
	OpponentScore Field[int] `json:"opponent_score"`
}

func extract(t *testing.T, provider string, kind Kind) (Response, error) {
	t.Helper()
	e, err := New(provider)
	if err != nil {
		t.Fatal(err)
	}
	return e.Extract(t.Context(), Request{Kind: kind, Images: []Image{{MIMEType: "image/png"}}})
}

func TestFakeSuccessAndPartial(t *testing.T) {
	res, err := extract(t, "fake", Build)
	if err != nil || res.Provider != "fake" || len(res.Raw) == 0 {
		t.Fatalf("got %+v, %v", res, err)
	}
	build, err := Decode[BuildPayload](res.Payload)
	if err != nil || *build.Position.Value != "PG" || *build.Overall.Value != 90 {
		t.Errorf("got %+v, %v", build, err)
	}

	res, err = extract(t, "fake:partial", Game)
	if err != nil {
		t.Fatal(err)
	}
	game, err := Decode[GamePayload](res.Payload)
	if err != nil || len(game.Teams) != 2 || *game.Teams[0].Total.Pts.Value != 68 || game.Teams[1].Total.Pts.Value != nil {
		t.Errorf("got %+v, %v", game, err)
	}
	for _, provider := range []string{"fake", "fake:partial"} {
		for _, kind := range []Kind{Build, Game} {
			if res, err := extract(t, provider, kind); err != nil || Check(kind, res.Payload) != nil {
				t.Errorf("%s %s: %v, %v", provider, kind, err, Check(kind, res.Payload))
			}
		}
	}
}

func TestFakeFailsOnce(t *testing.T) {
	e, err := New("fake")
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Kind: Build, Images: []Image{{Data: []byte("image fail once")}}}
	if _, err := e.Extract(t.Context(), req); err == nil || IsTemporary(err) {
		t.Errorf("first: got %v", err)
	}
	if _, err := e.Extract(t.Context(), req); err != nil {
		t.Errorf("second: got %v", err)
	}
}

func TestFakeFailures(t *testing.T) {
	for _, kind := range []Kind{Build, Game} {
		res, err := extract(t, "fake:malformed", kind)
		if err != nil {
			t.Fatal(err)
		}
		if err := Check(kind, res.Payload); !IsTemporary(err) {
			t.Errorf("malformed %s output: got %v", kind, err)
		}
	}
	if _, err := extract(t, "fake:timeout", Game); !IsTemporary(err) {
		t.Errorf("timeout: got %v", err)
	}
	if _, err := extract(t, "fake:refused", Game); err == nil || IsTemporary(err) {
		t.Errorf("refusal should be permanent: got %v", err)
	}
	if !IsTemporary(context.DeadlineExceeded) || IsTemporary(context.Canceled) {
		t.Error("a deadline is temporary and a cancellation is not")
	}
}

func TestUnknownConfigurationIsRefused(t *testing.T) {
	for _, provider := range []string{"", "fak", "fake:sucess"} {
		if _, err := New(provider); err == nil {
			t.Errorf("%q was accepted", provider)
		}
	}
}

func TestDecodeRejectsMalformedPayloads(t *testing.T) {
	const ok = `"opponent_score":{"value":1,"confidence":"low"}`
	if _, err := Decode[gamePayload]([]byte(`{"our_score":{"value":0,"confidence":"high"},` + ok + `}`)); err != nil {
		t.Errorf("a visible zero is valid: %v", err)
	}
	for name, payload := range map[string]string{
		"empty":              ``,
		"not JSON":           `our score is 68`,
		"cut off":            `{"our_score":{"value":68`,
		"text after JSON":    `{` + ok + `} done`,
		"unknown field":      `{"mvp":{"value":1,"confidence":"low"},` + ok + `}`,
		"bare value":         `{"our_score":68,` + ok + `}`,
		"text for a number":  `{"our_score":{"value":"68","confidence":"high"},` + ok + `}`,
		"fraction":           `{"our_score":{"value":6.8,"confidence":"high"},` + ok + `}`,
		"missing value":      `{"our_score":{"confidence":"high"},` + ok + `}`,
		"missing confidence": `{"our_score":{"value":68},` + ok + `}`,
		"unknown confidence": `{"our_score":{"value":68,"confidence":"sure"},` + ok + `}`,
		"extra key in field": `{"our_score":{"value":68,"confidence":"high","note":""},` + ok + `}`,
	} {
		if _, err := Decode[gamePayload]([]byte(payload)); !IsTemporary(err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
