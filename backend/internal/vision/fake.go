package vision

import (
	"context"
	"embed"
	"fmt"
)

// Invented data, so development and tests need no API key, network or real screenshot.
//
//go:embed fixtures/*.json
var fixtures embed.FS

type fake struct{ scenario string }

func newFake(scenario string) (Extractor, error) {
	switch scenario {
	case "":
		return fake{"success"}, nil
	case "success", "partial", "misread", "cropped", "malformed", "timeout", "refused":
		return fake{scenario}, nil
	}
	return nil, fmt.Errorf("unknown fake vision scenario %q", scenario)
}

func (f fake) Extract(ctx context.Context, req Request) (Response, error) {
	res := Response{Provider: "fake", Model: f.scenario, PromptVersion: "1"}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	switch f.scenario {
	case "timeout":
		return res, fmt.Errorf("%w: the fake provider timed out", ErrTemporary)
	case "refused":
		return res, fmt.Errorf("the fake provider refused the request")
	}
	raw, err := fixtures.ReadFile(fmt.Sprintf("fixtures/%s-%s.json", req.Kind, f.scenario))
	if err != nil {
		return res, fmt.Errorf("no fixture: %w", err)
	}
	res.Raw, res.Payload = raw, raw
	return res, nil
}
