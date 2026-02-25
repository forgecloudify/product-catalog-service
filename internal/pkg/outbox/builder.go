// Package outbox provides helpers for building outbox event rows from domain
// events. Centralising the logic here eliminates the identical buildOutboxData
// function that would otherwise be duplicated in every use-case package.
package outbox

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/models/m_outbox"
)

// BuildData converts a domain event into an outbox row ready for insertion.
func BuildData(event domain.DomainEvent, now time.Time) *m_outbox.Data {
	payload, _ := json.Marshal(map[string]string{
		"aggregate_id": event.AggregateID(),
		"event_type":   event.EventType(),
	})
	return &m_outbox.Data{
		EventID:     uuid.New().String(),
		EventType:   event.EventType(),
		AggregateID: event.AggregateID(),
		Payload:     string(payload),
		Status:      m_outbox.StatusPending,
		CreatedAt:   now,
	}
}
