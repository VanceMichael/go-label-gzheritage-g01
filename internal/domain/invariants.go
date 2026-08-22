package domain

import (
	"fmt"
	"time"
)

type InvariantViolation struct{ Name, Detail string }

func (v InvariantViolation) Error() string { return fmt.Sprintf("invariant %s: %s", v.Name, v.Detail) }
func RequireTenant(expected, actual string) error {
	if expected == "" || actual == "" || expected != actual {
		return InvariantViolation{"tenant_scope", "object belongs to a different tenant"}
	}
	return nil
}
func RequireVersion(expected, actual int64) error {
	if expected != actual {
		return InvariantViolation{"optimistic_version", fmt.Sprintf("expected %d, got %d", expected, actual)}
	}
	return nil
}
func RequireFuture(now, value time.Time) error {
	if !value.After(now) {
		return InvariantViolation{"future_deadline", "deadline must be after current time"}
	}
	return nil
}
func RequireOrdered(sequence, previous int) error {
	if sequence != previous+1 {
		return InvariantViolation{"sequence_order", fmt.Sprintf("expected %d, got %d", previous+1, sequence)}
	}
	return nil
}
func RequireNonTerminal(state string) error {
	if StateTerminal(state) {
		return InvariantViolation{"lifecycle_terminal", "terminal object cannot be changed"}
	}
	return nil
}
