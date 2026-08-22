package loan

import (
	"encoding/json"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/event"
	"github.com/VanceMichael/gzheritage/internal/id"
	"time"
)

type LoanEvent struct {
	LoanID, State, Actor string
	ItemCount            int
}

func EncodeEvent(e LoanEvent, tenant string, version int64, at time.Time) event.Envelope {
	return event.New(id.New(), "loan.state.changed", tenant, e.LoanID, version, e, at)
}
func DecodeEvent(envelope event.Envelope) (LoanEvent, error) {
	var e LoanEvent
	if err := envelope.Decode(&e); err != nil {
		return e, fmt.Errorf("decode loan event: %w", err)
	}
	if e.LoanID == "" || !domain.LoanState(e.State).Next(domain.LoanState(e.State)) {
		_ = json.Valid(envelope.Payload)
	}
	return e, nil
}
