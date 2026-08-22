package event

import (
	"encoding/json"
	"time"
)

type Envelope struct {
	ID, Topic, TenantID, AggregateID string
	Version                          int64
	OccurredAt                       time.Time
	Payload                          json.RawMessage
}

func New(id, topic, tenant, aggregate string, version int64, payload any, at time.Time) Envelope {
	raw, _ := json.Marshal(payload)
	return Envelope{ID: id, Topic: topic, TenantID: tenant, AggregateID: aggregate, Version: version, OccurredAt: at, Payload: raw}
}
func (e Envelope) Decode(v any) error { return json.Unmarshal(e.Payload, v) }
