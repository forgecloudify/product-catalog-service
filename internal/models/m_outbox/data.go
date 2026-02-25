package m_outbox

import (
	"encoding/json"
	"time"

	"cloud.google.com/go/spanner"
)

// Data mirrors a row in the outbox_events Spanner table.
type Data struct {
	EventID     string
	EventType   string
	AggregateID string
	// Payload holds a pre-serialised JSON string.
	Payload     string
	Status      string // PENDING | PROCESSED
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

// Model provides Spanner mutation factory methods for outbox_events.
type Model struct{}

// NewModel returns a Model.
func NewModel() *Model { return &Model{} }

// InsertMut returns a Spanner INSERT mutation for d.
// The JSON payload string is wrapped as json.RawMessage so the Spanner client
// stores it as a JSON value without additional escaping.
// ProcessedAt is omitted on insert.
func (m *Model) InsertMut(d *Data) *spanner.Mutation {
	return spanner.InsertMap(Table, map[string]interface{}{
		EventID:     d.EventID,
		EventType:   d.EventType,
		AggregateID: d.AggregateID,
		Payload:     spanner.NullJSON{Value: json.RawMessage(d.Payload), Valid: true},
		Status:      d.Status,
		CreatedAt:   d.CreatedAt,
	})
}
