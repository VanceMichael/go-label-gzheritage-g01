package timepolicy

import (
	"fmt"
	"time"
)

type Policy struct {
	Location *time.Location
	Now      func() time.Time
}

func New(name string, now func() time.Time) (Policy, error) {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return Policy{}, err
	}
	if now == nil {
		now = time.Now
	}
	return Policy{Location: loc, Now: now}, nil
}
func (p Policy) AtBoundary(t time.Time) bool {
	local := t.In(p.Location)
	return local.Hour() == 0 && local.Minute() == 0 && local.Second() == 0
}
func (p Policy) Due(t time.Time) bool { return !p.Now().In(p.Location).Before(t.In(p.Location)) }
func (p Policy) Window(start, end time.Time) error {
	if !end.After(start) {
		return fmt.Errorf("time window must end after start")
	}
	return nil
}
func Normalize(t time.Time, loc *time.Location) time.Time { return t.In(loc).UTC() }
