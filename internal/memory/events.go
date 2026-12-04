package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	ID         int64           `json:"id"`
	ProjectKey string          `json:"project_key"`
	ItemID     int64           `json:"item_id"`
	EventType  string          `json:"event_type"`
	Actor      string          `json:"actor"`
	Summary    string          `json:"summary,omitempty"`
	Payload    json.RawMessage `json:"payload"`
	CreatedAt  time.Time       `json:"created_at"`
}

type CreateEventInput struct {
	ProjectKey string
	ItemID     int64
	EventType  string
	Actor      string
	Summary    string
	Payload    json.RawMessage
}

func (s *Store) CreateEvent(ctx context.Context, input CreateEventInput) (*Event, error) {
	payload := input.Payload
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	actor := input.Actor
	if actor == "" {
		actor = "memoryctl"
	}

	row := s.pool.QueryRow(ctx, `
		INSERT INTO ops_memory.memory_events (
			project_key, item_id, event_type, actor, summary, payload
		)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)
		RETURNING id, project_key, item_id, event_type, actor,
			COALESCE(summary, ''), payload, created_at
	`, input.ProjectKey, input.ItemID, input.EventType, actor, input.Summary, []byte(payload))

	var event Event
	var payloadBytes []byte
	if err := row.Scan(
		&event.ID,
		&event.ProjectKey,
		&event.ItemID,
		&event.EventType,
		&event.Actor,
		&event.Summary,
		&payloadBytes,
		&event.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	event.Payload = json.RawMessage(payloadBytes)
	if len(event.Payload) == 0 {
		event.Payload = json.RawMessage(`{}`)
	}

	return &event, nil
}
