// Package m_outbox provides Spanner table/column name constants and mutation
// helpers for the outbox_events table used by the transactional outbox pattern.
package m_outbox

// Table and column name constants.
const (
	Table = "outbox_events"

	EventID     = "event_id"
	EventType   = "event_type"
	AggregateID = "aggregate_id"
	Payload     = "payload"
	Status      = "status"
	CreatedAt   = "created_at"
	ProcessedAt = "processed_at"
)

// Status values for outbox events.
const (
	StatusPending   = "PENDING"
	StatusProcessed = "PROCESSED"
)
