// Package discord writes a session's recap and posts it to a Discord channel.
package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
)

// Service posts recaps. The link is a secret: whoever has it can post, so it must not reach an error or a log.
type Service struct {
	reports *reports.Service
	link    string // empty when not set up
	client  *http.Client
}

// Recap is the message for one session.
type Recap struct {
	Text  string `json:"text"`
	Ready bool   `json:"ready"` // whether a webhook is set up
}

// NewService returns a service that posts to a webhook. Without a link it only writes the text.
func NewService(r *reports.Service, link string) (*Service, error) {
	if link != "" {
		u, err := url.Parse(link)
		if err != nil || u.Scheme != "https" || u.Host != "discord.com" || u.User != nil || !strings.HasPrefix(u.Path, "/api/webhooks/") {
			return nil, errors.New("must be a link that starts with https://discord.com/api/webhooks/")
		}
		q := u.Query()
		q.Set("wait", "true") // Discord then answers only after it has stored the message
		u.RawQuery = q.Encode()
		link = u.String()
	}
	return &Service{r, link, &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// Recap writes the message for the session that a game belongs to.
func (s *Service) Recap(ctx context.Context, squadID pgtype.UUID, gameID, tz string) (Recap, error) {
	zone, err := reports.ZoneOf(tz)
	if err != nil {
		return Recap{}, err
	}
	report, err := s.reports.Session(ctx, squadID, gameID, reports.Scope{})
	if err != nil {
		return Recap{}, err
	}
	var detail analytics.SessionDetail
	if err := json.Unmarshal(report.Data, &detail); err != nil {
		return Recap{}, fmt.Errorf("read session report: %w", err)
	}
	return Recap{Text(detail, report.Names, zone), s.link != ""}, nil
}

// Post sends the message, unless it is no longer the one that the person saw.
func (s *Service) Post(ctx context.Context, squadID pgtype.UUID, gameID, tz, seen string) error {
	now, err := s.Recap(ctx, squadID, gameID, tz)
	if err != nil {
		return err
	}
	if !now.Ready {
		return fault.New(fault.InvalidState, "No Discord webhook is set up")
	}
	if now.Text != seen {
		return fault.New(fault.RevisionConflict, "The recap has changed. Check the new one before you post it")
	}
	return s.send(ctx, now.Text)
}

func (s *Service) send(ctx context.Context, text string) error {
	body, err := json.Marshal(map[string]any{
		"content":          "```\n" + text + "\n```",
		"allowed_mentions": map[string]any{"parse": []string{}}, // a name must not ping anybody
	})
	if err != nil {
		return fmt.Errorf("encode message: %w", err)
	}
	unsure := fault.New(fault.DiscordFailed, "Discord did not confirm the message, so it may have arrived. Look in the channel before you post again")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.link, bytes.NewReader(body))
	if err != nil {
		return errors.New("make Discord request") // err holds the link
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return unsure // err holds the link
	}
	defer res.Body.Close()                                      //nolint:errcheck // nothing to do about it
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16)) // lets the connection be used again
	switch code := res.StatusCode; {
	case code >= 200 && code < 300:
		return nil
	case code >= 500:
		return unsure
	case code == http.StatusUnauthorized || code == http.StatusForbidden || code == http.StatusNotFound:
		return fault.New(fault.DiscordFailed, "Discord does not accept the webhook link. Make a new one and set DISCORD_WEBHOOK_URL again")
	case code == http.StatusTooManyRequests:
		return fault.New(fault.DiscordFailed, "Discord received too many messages. Wait a minute and post again")
	default:
		return fault.New(fault.DiscordFailed, fmt.Sprintf("Discord refused the message (status %d)", code))
	}
}
